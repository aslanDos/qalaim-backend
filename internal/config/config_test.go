package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mapLookup(env map[string]string) lookupEnvFunc {
	return func(key string) (string, bool) {
		val, ok := env[key]
		return val, ok
	}
}

func TestLoadFromLookup_DefaultsForAPI(t *testing.T) {
	t.Parallel()

	cfg, err := loadFromLookup(ModeAPI, mapLookup(map[string]string{
		"DATABASE_URL":    "postgres://qalaim:qalaim@localhost:5432/qalaim?sslmode=disable",
		"AUTH_JWT_SECRET": "dev-only-jwt-secret-change-me-32chars",
	}))
	require.NoError(t, err)

	assert.Equal(t, "qalaim-backend", cfg.App.Name)
	assert.Equal(t, "development", cfg.App.Environment)
	assert.True(t, cfg.App.IsDevelopment())
	assert.False(t, cfg.App.IsProduction())
	assert.Equal(t, 15*time.Second, cfg.App.ShutdownTimeout)

	assert.Equal(t, "0.0.0.0:8080", cfg.HTTP.Address())
	assert.Equal(t, 15*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, 5*time.Second, cfg.HTTP.ReadHeaderTimeout)
	assert.Equal(t, 15*time.Second, cfg.HTTP.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.HTTP.IdleTimeout)
	assert.Equal(t, int64(1<<20), cfg.HTTP.MaxBodyBytes)
	assert.True(t, cfg.HTTP.SwaggerEnabled)

	assert.Equal(t, int32(20), cfg.Database.MaxConns)
	assert.Equal(t, int32(2), cfg.Database.MinConns)
	assert.Equal(t, time.Hour, cfg.Database.MaxConnLifetime)
	assert.Equal(t, 30*time.Minute, cfg.Database.MaxConnIdleTime)
	assert.Equal(t, 3*time.Second, cfg.Database.HealthTimeout)

	assert.Equal(t, "debug", cfg.Logger.Level)
	assert.Equal(t, "text", cfg.Logger.Format)
}

func TestLoadFromLookup_ProductionDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := loadFromLookup(ModeAPI, mapLookup(map[string]string{
		"APP_ENV":         "production",
		"DATABASE_URL":    "postgres://user:pass@db.internal:5432/qalaim?sslmode=require",
		"AUTH_JWT_SECRET": "production-jwt-secret-with-at-least-32-chars",
	}))
	require.NoError(t, err)

	assert.True(t, cfg.App.IsProduction())
	assert.Equal(t, "info", cfg.Logger.Level)
	assert.Equal(t, "json", cfg.Logger.Format)
	assert.False(t, cfg.HTTP.SwaggerEnabled)
	assert.Empty(t, cfg.HTTP.CORSAllowedOrigins)
}

func TestLoadFromLookup_CustomOverrides(t *testing.T) {
	t.Parallel()

	_, err := loadFromLookup(ModeWorker, mapLookup(map[string]string{
		"APP_NAME":                  "qalaim-worker",
		"APP_ENV":                   "staging",
		"DATABASE_URL":              "postgres://u:p@localhost:5432/db",
		"HTTP_PORT":                 "not-checked-in-worker-mode-unless-invalid-type",
		"LOG_LEVEL":                 "WARN",
		"LOG_FORMAT":                "JSON",
		"WORKER_ENABLED":            "false",
		"WORKER_MAX_JOBS":           "25",
		"WORKER_SHUTDOWN_TIMEOUT":   "30s",
		"HTTP_CORS_ALLOWED_ORIGINS": "https://a.example.com, https://b.example.com",
	}))
	// HTTP_PORT above is invalid integer so parsing fails even in worker mode.
	require.Error(t, err)

	cfg, err := loadFromLookup(ModeWorker, mapLookup(map[string]string{
		"APP_NAME":                "qalaim-worker",
		"APP_ENV":                 "staging",
		"DATABASE_URL":            "postgres://u:p@localhost:5432/db",
		"HTTP_PORT":               "0", // invalid for API, ignored for Worker validation
		"LOG_LEVEL":               "WARN",
		"LOG_FORMAT":              "JSON",
		"WORKER_ENABLED":          "false",
		"WORKER_MAX_JOBS":         "25",
		"WORKER_SHUTDOWN_TIMEOUT": "30s",
	}))
	require.NoError(t, err)

	assert.Equal(t, "qalaim-worker", cfg.App.Name)
	assert.Equal(t, "warn", cfg.Logger.Level)
	assert.Equal(t, "json", cfg.Logger.Format)
	assert.False(t, cfg.Worker.Enabled)
	assert.Equal(t, 25, cfg.Worker.MaxJobs)
	assert.Equal(t, 30*time.Second, cfg.Worker.ShutdownTimeout)
}

func TestLoadFromLookup_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode Mode
		env  map[string]string
		want string
	}{
		{
			name: "missing database url",
			mode: ModeAPI,
			env:  map[string]string{},
			want: "DATABASE_URL is required",
		},
		{
			name: "invalid database url",
			mode: ModeMigrate,
			env: map[string]string{
				"DATABASE_URL": "not-a-url",
			},
			want: "DATABASE_URL must be a valid PostgreSQL connection URL",
		},
		{
			name: "invalid environment",
			mode: ModeAPI,
			env: map[string]string{
				"APP_ENV":         "qa",
				"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
				"AUTH_JWT_SECRET": "secret",
			},
			want: "APP_ENV must be one of",
		},
		{
			name: "invalid http port in api mode",
			mode: ModeAPI,
			env: map[string]string{
				"HTTP_PORT":       "70000",
				"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
				"AUTH_JWT_SECRET": "secret",
			},
			want: "HTTP_PORT must be between 1 and 65535",
		},
		{
			name: "min conns exceeds max conns",
			mode: ModeAPI,
			env: map[string]string{
				"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
				"DB_MAX_CONNS":    "5",
				"DB_MIN_CONNS":    "10",
				"AUTH_JWT_SECRET": "secret",
			},
			want: "DB_MIN_CONNS must not exceed DB_MAX_CONNS",
		},
		{
			name: "missing jwt secret in api mode",
			mode: ModeAPI,
			env: map[string]string{
				"DATABASE_URL": "postgres://u:p@localhost:5432/db",
			},
			want: "AUTH_JWT_SECRET is required",
		},
		{
			name: "short jwt secret in production",
			mode: ModeAPI,
			env: map[string]string{
				"APP_ENV":         "production",
				"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
				"AUTH_JWT_SECRET": "too-short",
			},
			want: "AUTH_JWT_SECRET must be at least 32 characters in production",
		},
		{
			name: "invalid worker max jobs",
			mode: ModeWorker,
			env: map[string]string{
				"DATABASE_URL":    "postgres://u:p@localhost:5432/db",
				"WORKER_MAX_JOBS": "0",
			},
			want: "WORKER_MAX_JOBS must be at least 1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := loadFromLookup(tc.mode, mapLookup(tc.env))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
