//go:build integration

package integration_test

import (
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
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/jobs"
)

func TestPostgres_Connectivity_Migrations_River_And_Readiness(t *testing.T) {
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
	}

	pool, err := database.NewPool(ctx, cfg.Database)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Verify Goose migrator handles empty migrations directory gracefully.
	migrator := database.NewMigrator(pool, "../../migrations", log)
	t.Cleanup(func() { _ = migrator.Close() })
	require.NoError(t, migrator.Up(ctx))
	require.NoError(t, migrator.Status(ctx))
	require.NoError(t, migrator.Down(ctx))

	// Verify official River schema migrations.
	require.NoError(t, jobs.MigrateUp(ctx, pool, log))

	// Verify River client initializes and shuts down cleanly without business jobs.
	riverClient, err := jobs.NewClient(pool, cfg.Worker, log, nil)
	require.NoError(t, err)
	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	require.NoError(t, jobs.StartAndWait(waitCtx, riverClient, cfg.Worker, log, false))

	// Verify HTTP readiness endpoint returns 200 against real PostgreSQL.
	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)
	router, err := httpserver.NewRouter(cfg, log, healthHandler)
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ready", body["status"])
}
