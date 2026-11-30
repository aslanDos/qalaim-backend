package app

import (
	"context"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/platform/database"
	"qalaim-backend/internal/platform/jobs"
	"qalaim-backend/internal/platform/logger"
)

// RunWorker composes and runs the River background job worker until a termination signal is received.
func RunWorker(ctx context.Context) error {
	cfg, err := config.Load(config.ModeWorker)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Logger, cfg.App)

	if !cfg.Worker.Enabled {
		log.Info("worker is disabled via WORKER_ENABLED=false; exiting")
		return nil
	}

	log.Info("starting worker service")

	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(sigCtx, cfg.Database)
	if err != nil {
		log.Error("failed to initialize database pool", slog.String("error", err.Error()))
		return err
	}
	defer pool.Close()

	client, err := jobs.NewClient(pool, cfg.Worker, log, nil)
	if err != nil {
		log.Error("failed to initialize river client", slog.String("error", err.Error()))
		return err
	}

	if err := jobs.StartAndWait(sigCtx, client, cfg.Worker, log, false); err != nil {
		log.Error("worker exited with error", slog.String("error", err.Error()))
		return err
	}

	log.Info("worker service stopped")
	return nil
}
