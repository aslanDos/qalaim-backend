package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Migrator executes explicit Goose SQL migrations against PostgreSQL.
type Migrator struct {
	db  *sql.DB
	dir string
	log *slog.Logger
}

// NewMigrator constructs a Migrator backed by the given pgxpool.Pool.
func NewMigrator(pool *pgxpool.Pool, dir string, log *slog.Logger) *Migrator {
	return &Migrator{
		db:  stdlib.OpenDBFromPool(pool),
		dir: dir,
		log: log,
	}
}

// Close releases the underlying *sql.DB wrapper without closing the pgxpool.
func (m *Migrator) Close() error {
	return m.db.Close()
}

// Up applies all pending application SQL migrations.
func (m *Migrator) Up(ctx context.Context) error {
	hasMigrations, err := m.hasSQLFiles()
	if err != nil {
		return err
	}
	if !hasMigrations {
		m.log.Info("no application migrations found; skipping migrate up", slog.String("dir", m.dir))
		return nil
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	if err := goose.UpContext(ctx, m.db, m.dir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

// Down rolls back the most recent application SQL migration.
func (m *Migrator) Down(ctx context.Context) error {
	hasMigrations, err := m.hasSQLFiles()
	if err != nil {
		return err
	}
	if !hasMigrations {
		m.log.Info("no application migrations found; skipping migrate down", slog.String("dir", m.dir))
		return nil
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	if err := goose.DownContext(ctx, m.db, m.dir); err != nil {
		return fmt.Errorf("goose down: %w", err)
	}
	return nil
}

// Status prints the current application migration status.
func (m *Migrator) Status(ctx context.Context) error {
	hasMigrations, err := m.hasSQLFiles()
	if err != nil {
		return err
	}
	if !hasMigrations {
		m.log.Info("no application migrations found", slog.String("dir", m.dir))
		return nil
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	if err := goose.StatusContext(ctx, m.db, m.dir); err != nil {
		return fmt.Errorf("goose status: %w", err)
	}
	return nil
}

func (m *Migrator) hasSQLFiles() (bool, error) {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("read migrations directory %q: %w", m.dir, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".sql") {
			return true, nil
		}
	}
	return false, nil
}
