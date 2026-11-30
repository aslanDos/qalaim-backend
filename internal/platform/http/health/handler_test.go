package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/config"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/http/problem"
)

type stubChecker struct {
	err error
}

func (s stubChecker) Ping(_ context.Context) error {
	return s.err
}

type testStrictServer struct {
	*health.Handler
}

func (testStrictServer) Register(context.Context, generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	return nil, nil
}
func (testStrictServer) Login(context.Context, generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	return nil, nil
}
func (testStrictServer) RefreshToken(context.Context, generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	return nil, nil
}
func (testStrictServer) Logout(context.Context, generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	return nil, nil
}
func (testStrictServer) ChangePassword(context.Context, generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	return nil, nil
}
func (testStrictServer) GetCurrentUser(context.Context, generated.GetCurrentUserRequestObject) (generated.GetCurrentUserResponseObject, error) {
	return nil, nil
}

func testRouter(t *testing.T, checker health.ReadinessChecker, swaggerEnabled bool) http.Handler {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		App: config.AppConfig{
			Name:        "qalaim-backend",
			Environment: "test",
		},
		HTTP: config.HTTPConfig{
			MaxBodyBytes:   1 << 20,
			SwaggerEnabled: swaggerEnabled,
		},
	}
	h := health.NewHandler(checker, 500*time.Millisecond, log)
	router, err := httpserver.NewRouter(cfg, log, testStrictServer{Handler: h}, nil)
	require.NoError(t, err)
	return router
}

func TestHealthLive_AlwaysReturnsOKEvenWhenDBDown(t *testing.T) {
	t.Parallel()

	router := testRouter(t, stubChecker{err: errors.New("db down")}, false)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")

	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ok", body["status"])
}

func TestHealthReady_ReturnsReadyWhenDBUp(t *testing.T) {
	t.Parallel()

	router := testRouter(t, stubChecker{err: nil}, false)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ready", body["status"])
}

func TestHealthReady_Returns503ProblemDetailsWhenDBDown(t *testing.T) {
	t.Parallel()

	router := testRouter(t, stubChecker{err: errors.New("dial tcp 127.0.0.1:5432: connection refused")}, false)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Equal(t, problem.ContentType, rec.Header().Get("Content-Type"))

	var p problem.Problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
	assert.Equal(t, http.StatusServiceUnavailable, p.Status)
	assert.Equal(t, problem.CodeServiceUnavailable, p.Code)
	assert.NotContains(t, p.Detail, "127.0.0.1:5432")
	assert.NotEmpty(t, p.RequestID)
}

func TestSwaggerUI_Visibility(t *testing.T) {
	t.Parallel()

	devRouter := testRouter(t, stubChecker{}, true)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil)
	rec := httptest.NewRecorder()
	devRouter.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	prodRouter := testRouter(t, stubChecker{}, false)
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil)
	rec2 := httptest.NewRecorder()
	prodRouter.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusNotFound, rec2.Code)
	assert.Equal(t, problem.ContentType, rec2.Header().Get("Content-Type"))
}
