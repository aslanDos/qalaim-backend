package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/config"
)

func TestNewWithWriter_JSONFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := NewWithWriter(&buf, config.LoggerConfig{
		Level:  "info",
		Format: "json",
	}, config.AppConfig{
		Name:        "qalaim-backend",
		Environment: "development",
	})

	log.Debug("ignored debug")
	log.Info("hello", slog.String("request_id", "req-123"))

	var payload map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &payload))
	assert.Equal(t, "hello", payload["msg"])
	assert.Equal(t, "qalaim-backend", payload["service"])
	assert.Equal(t, "development", payload["environment"])
	assert.Equal(t, "req-123", payload["request_id"])
}

func TestNewWithWriter_ProductionForcesJSON(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := NewWithWriter(&buf, config.LoggerConfig{
		Level:  "warn",
		Format: "text",
	}, config.AppConfig{
		Name:        "qalaim-backend",
		Environment: "production",
	})

	log.Warn("disk low")

	var payload map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &payload))
	assert.Equal(t, "disk low", payload["msg"])
	assert.Equal(t, "production", payload["environment"])
}

func TestNewWithWriter_TextFormatInDevelopment(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := NewWithWriter(&buf, config.LoggerConfig{
		Level:  "debug",
		Format: "text",
	}, config.AppConfig{
		Name:        "qalaim-backend",
		Environment: "development",
	})

	log.Debug("trace detail")
	out := buf.String()
	assert.Contains(t, out, "level=DEBUG")
	assert.Contains(t, out, "service=qalaim-backend")
	assert.Contains(t, out, "msg=\"trace detail\"")
}
