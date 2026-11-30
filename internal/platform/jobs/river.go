package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"qalaim-backend/internal/config"
)

// NewClient creates a configured River client backed by PostgreSQL.
// When workers is nil (before business modules register job workers), the
// client is initialized without active queue execution.
func NewClient(pool *pgxpool.Pool, cfg config.WorkerConfig, log *slog.Logger, workers *river.Workers) (*river.Client[pgx.Tx], error) {
	riverCfg := &river.Config{
		Logger: log,
	}

	if workers != nil {
		riverCfg.Workers = workers
		riverCfg.Queues = map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: cfg.MaxJobs},
		}
	}

	client, err := river.NewClient(riverpgxv5.New(pool), riverCfg)
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	return client, nil
}

// StartAndWait runs the River worker until ctx is cancelled, then performs
// a graceful shutdown bounded by cfg.ShutdownTimeout.
func StartAndWait(ctx context.Context, client *river.Client[pgx.Tx], cfg config.WorkerConfig, log *slog.Logger, hasWorkers bool) error {
	if !hasWorkers {
		log.Info("river worker started with no registered job workers; waiting for shutdown")
		<-ctx.Done()
		log.Info("river worker shutting down")
		return nil
	}

	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start river client: %w", err)
	}

	log.Info("river worker started", slog.Int("max_jobs", cfg.MaxJobs))

	<-ctx.Done()

	log.Info("river worker shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := client.Stop(stopCtx); err != nil {
		return fmt.Errorf("stop river client: %w", err)
	}
	return nil
}
