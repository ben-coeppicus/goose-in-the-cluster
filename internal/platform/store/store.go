// Package store owns the operator's SQLite persistence: it opens the database
// with the right pragmas, runs embedded migrations (golang-migrate), and
// exposes the sqlc-generated queries plus a transaction helper.
//
// The operator DB is session-lifetime (FR-75): durable career lives client-side
// and is exported back to the local profile (FR-35/84). Nothing here is shared
// across sessions.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	migratesqlite "github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite" // pure-Go driver, CGO_ENABLED=0 friendly

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Store bundles the raw handle (for transactions and health) with the
// generated query set.
type Store struct {
	DB *sql.DB
	Q  *storegen.Queries
}

// Open opens (creating if needed) the SQLite database at path, applies the
// connection pragmas, and runs all pending migrations. Use ":memory:" for an
// ephemeral in-memory database (tests).
func Open(ctx context.Context, path string) (*Store, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite is a single-writer engine; serializing access avoids SQLITE_BUSY
	// entirely. The workload (one session, low QPS) does not need a pool.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{DB: db, Q: storegen.New(db)}, nil
}

// dsn builds the modernc DSN with per-connection pragmas. WAL allows concurrent
// readers with the single writer; busy_timeout and foreign_keys are essential.
func dsn(path string) string {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(1)")
	if path == ":memory:" {
		// Shared cache keeps the in-memory DB alive across the single conn.
		return "file::memory:?cache=shared&" + q.Encode()
	}
	return "file:" + path + "?" + q.Encode()
}

// Migrate runs all pending up-migrations against db using the embedded files.
func Migrate(db *sql.DB) error {
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}
	driver, err := migratesqlite.WithInstance(db, &migratesqlite.Config{})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite", driver)
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

// Close closes the underlying database.
func (s *Store) Close() error { return s.DB.Close() }

// Tx runs fn inside a transaction, committing on success and rolling back on
// error or panic. The queries passed to fn are bound to the transaction.
func (s *Store) Tx(ctx context.Context, fn func(q *storegen.Queries) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op after commit
	if err := fn(s.Q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
