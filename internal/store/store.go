// Package store opens the SQLite database and applies schema migrations.
//
// It knows nothing about the domain: each domain package exports its own
// ordered migration steps and the caller hands them to Migrate.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open creates the parent directory if needed and opens the database.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("store: create data directory: %w", err)
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open: %w", err)
	}
	// A single connection serialises writers; plenty for one agent.
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	return db, nil
}

// Module is one domain's migration history. Steps[i] brings the schema
// from version i to i+1; each step is a list of SQL statements run in one
// transaction. Steps must only ever be appended, never edited.
type Module struct {
	Name  string
	Steps [][]string
}

// Migrate applies any pending steps for each module.
func Migrate(ctx context.Context, db *sql.DB, modules ...Module) error {
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			module  TEXT PRIMARY KEY NOT NULL,
			version INTEGER NOT NULL
		) STRICT`); err != nil {
		return fmt.Errorf("store: create schema_migrations: %w", err)
	}
	for _, m := range modules {
		if err := migrateModule(ctx, db, m); err != nil {
			return err
		}
	}
	return nil
}

func migrateModule(ctx context.Context, db *sql.DB, m Module) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int
	err = tx.QueryRowContext(ctx,
		`SELECT version FROM schema_migrations WHERE module = ?`, m.Name,
	).Scan(&version)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("store: read %s version: %w", m.Name, err)
	}
	if version > len(m.Steps) {
		return fmt.Errorf("store: %s schema is version %d but this binary only knows %d; refusing to run an older binary on a newer database",
			m.Name, version, len(m.Steps))
	}
	if version == len(m.Steps) {
		return nil
	}

	for i := version; i < len(m.Steps); i++ {
		for _, stmt := range m.Steps[i] {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("store: %s migration %d: %w", m.Name, i+1, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO schema_migrations (module, version) VALUES (?, ?)
		ON CONFLICT(module) DO UPDATE SET version = excluded.version`,
		m.Name, len(m.Steps),
	); err != nil {
		return fmt.Errorf("store: record %s version: %w", m.Name, err)
	}
	return tx.Commit()
}
