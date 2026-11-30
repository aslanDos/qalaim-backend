package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/logger"
)

// RunAPI composes and runs the HTTP API server until a termination signal is received.
func RunAPI(ctx context.Context) error {
	cfg, err := config.Load(config.ModeAPI)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Logger, cfg.App)
	log.Info("starting api service")

	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(sigCtx, cfg.Database)
	if err != nil {
		log.Error("failed to initialize database pool", slog.String("error", err.Error()))
		return err
	}
	defer pool.Close()

	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)

	router, err := httpserver.NewRouter(cfg, log, healthHandler)
	if err != nil {
		log.Error("failed to build http router", slog.String("error", err.Error()))
		return err
	}

	srv := httpserver.NewServer(cfg.HTTP, router, log)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(sigCtx)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Error("http server exited with error", slog.String("error", err.Error()))
			return err
		}
		return nil
	case <-sigCtx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	var shutdownErr error
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("http server shutdown error", slog.String("error", err.Error()))
		shutdownErr = err
	}

	if err := <-errCh; err != nil {
		shutdownErr = errors.Join(shutdownErr, err)
	}

	log.Info("api service stopped")
	return shutdownErr
}
