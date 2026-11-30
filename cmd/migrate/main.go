package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/platform/database"
	"qalaim-backend/internal/platform/jobs"
	"qalaim-backend/internal/platform/logger"
)

const defaultMigrationsDir = "migrations"

func main() {
	migrationsDir := flag.String("dir", defaultMigrationsDir, "path to application SQL migrations directory")
	flag.Parse()

	args := flag.Args()
	if len(args) != 1 {
		printUsage()
		os.Exit(2)
	}

	if err := run(context.Background(), args[0], *migrationsDir); err != nil {
		fmt.Fprintf(os.Stderr, "migrate error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, command, migrationsDir string) error {
	cfg, err := config.Load(config.ModeMigrate)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Logger, cfg.App)

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch command {
	case "up":
		m := database.NewMigrator(pool, migrationsDir, log)
		defer func() { _ = m.Close() }()
		return m.Up(ctx)
	case "down":
		m := database.NewMigrator(pool, migrationsDir, log)
		defer func() { _ = m.Close() }()
		return m.Down(ctx)
	case "status":
		m := database.NewMigrator(pool, migrationsDir, log)
		defer func() { _ = m.Close() }()
		return m.Status(ctx)
	case "river-up":
		return jobs.MigrateUp(ctx, pool, log)
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", command)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: migrate [-dir migrations] <up|down|status|river-up>")
}
