//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/modules/auth"
	authhttp "qalaim-backend/internal/modules/auth/delivery/http"
	"qalaim-backend/internal/modules/users"
	usershttp "qalaim-backend/internal/modules/users/delivery/http"
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/http/problem"
	"qalaim-backend/internal/platform/jobs"
)

type integrationServer struct {
	health *health.Handler
	auth   *authhttp.Handler
	users  *usershttp.Handler
}

func (s *integrationServer) GetHealthLive(ctx context.Context, req generated.GetHealthLiveRequestObject) (generated.GetHealthLiveResponseObject, error) {
	return s.health.GetHealthLive(ctx, req)
}
func (s *integrationServer) GetHealthReady(ctx context.Context, req generated.GetHealthReadyRequestObject) (generated.GetHealthReadyResponseObject, error) {
	return s.health.GetHealthReady(ctx, req)
}
func (s *integrationServer) Register(ctx context.Context, req generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	return s.auth.Register(ctx, req)
}
func (s *integrationServer) Login(ctx context.Context, req generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	return s.auth.Login(ctx, req)
}
func (s *integrationServer) RefreshToken(ctx context.Context, req generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	return s.auth.RefreshToken(ctx, req)
}
func (s *integrationServer) Logout(ctx context.Context, req generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	return s.auth.Logout(ctx, req)
}
func (s *integrationServer) ChangePassword(ctx context.Context, req generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	return s.auth.ChangePassword(ctx, req)
}
func (s *integrationServer) GetCurrentUser(ctx context.Context, req generated.GetCurrentUserRequestObject) (generated.GetCurrentUserResponseObject, error) {
	return s.users.GetCurrentUser(ctx, req)
}

func TestPostgres_Migrations_River_Auth_And_Users(t *testing.T) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("qalaim_test"),
		postgres.WithUsername("qalaim"),
		postgres.WithPassword("qalaim"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(context.Background()))
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		App: config.AppConfig{
			Name:        "qalaim-backend",
			Environment: "test",
		},
		HTTP: config.HTTPConfig{
			MaxBodyBytes: 1 << 20,
		},
		Database: config.DatabaseConfig{
			URL:             connStr,
			MaxConns:        5,
			MinConns:        1,
			MaxConnLifetime: time.Hour,
			MaxConnIdleTime: 10 * time.Minute,
			HealthTimeout:   3 * time.Second,
		},
		Worker: config.WorkerConfig{
			Enabled:         true,
			MaxJobs:         2,
			ShutdownTimeout: 5 * time.Second,
		},
		Auth: config.AuthConfig{
			JWTSecret:       "integration-test-jwt-secret-32chars!",
			JWTIssuer:       "qalaim-backend",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 24 * time.Hour,
			BcryptCost:      4,
		},
	}

	pool, err := database.NewPool(ctx, cfg.Database)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Apply Goose application migrations (users + auth tables).
	migrator := database.NewMigrator(pool, "../../migrations", log)
	t.Cleanup(func() { _ = migrator.Close() })
	require.NoError(t, migrator.Up(ctx))
	require.NoError(t, migrator.Status(ctx))

	// Apply official River schema migrations and verify client lifecycle.
	require.NoError(t, jobs.MigrateUp(ctx, pool, log))
	riverClient, err := jobs.NewClient(pool, cfg.Worker, log, nil)
	require.NoError(t, err)
	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	require.NoError(t, jobs.StartAndWait(waitCtx, riverClient, cfg.Worker, log, false))

	// Wire modules and HTTP router.
	usersMod := users.NewModule(pool)
	authMod := auth.NewModule(pool, cfg.Auth, usersMod)
	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)
	router, err := httpserver.NewRouter(cfg, log, &integrationServer{
		health: healthHandler,
		auth:   authMod.HTTPHandler,
		users:  usersMod.HTTPHandler,
	}, authMod.TokenParser)
	require.NoError(t, err)

	// 1. Readiness returns 200.
	rec := doJSON(t, router, http.MethodGet, "/health/ready", nil, "")
	assert.Equal(t, http.StatusOK, rec.Code)

	// 2. Protected /api/v1/users/me rejects unauthenticated request with 401 Problem Details.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/users/me", nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, problem.ContentType, rec.Header().Get("Content-Type"))

	// 3. Register new user -> 201.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "Alice@Example.com",
		"password": "strong-password-123",
	}, "")
	require.Equal(t, http.StatusCreated, rec.Code)

	var regResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &regResp))
	assert.NotEmpty(t, regResp.AccessToken)
	assert.NotEmpty(t, regResp.RefreshToken)
	assert.Equal(t, "Bearer", regResp.TokenType)
	assert.Equal(t, "alice@example.com", string(regResp.User.Email))

	// 4. Duplicate registration -> 409 Conflict.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	assert.Equal(t, http.StatusConflict, rec.Code)

	// 5. GET /api/v1/users/me with Bearer token -> 200.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/users/me", nil, regResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	var me generated.UserProfile
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &me))
	assert.Equal(t, regResp.User.Id, me.Id)
	assert.Equal(t, "alice@example.com", string(me.Email))

	// 6. Refresh token rotation -> 200, then reuse of old token -> 401 + family revoked.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": regResp.RefreshToken,
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var refreshResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &refreshResp))
	assert.NotEqual(t, regResp.RefreshToken, refreshResp.RefreshToken)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": regResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// 7. Login -> 200.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var loginResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loginResp))

	// 8. Change password -> 204, old password fails, new password succeeds.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]string{
		"current_password": "strong-password-123",
		"new_password":     "newer-password-456",
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "newer-password-456",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var newLoginResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &newLoginResp))

	// 9. Logout -> 204, refresh token rejected.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/logout", map[string]string{
		"refresh_token": newLoginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": newLoginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
