package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"qalaim-backend/internal/config"
)

// New constructs a configured *slog.Logger with base service and environment attributes.
func New(cfg config.LoggerConfig, app config.AppConfig) *slog.Logger {
	return NewWithWriter(os.Stdout, cfg, app)
}

// NewWithWriter constructs a *slog.Logger writing to the provided io.Writer.
func NewWithWriter(w io.Writer, cfg config.LoggerConfig, app config.AppConfig) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	}

	var handler slog.Handler
	if strings.EqualFold(cfg.Format, "json") || app.IsProduction() {
		handler = slog.NewJSONHandler(w, opts)
	} else {
		handler = slog.NewTextHandler(w, opts)
	}

	return slog.New(handler).With(
		slog.String("service", app.Name),
		slog.String("environment", app.Environment),
	)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
