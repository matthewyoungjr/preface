// Package store keeps books in SQLite.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *sql.DB
}

// Open opens the database file, creates it if needed, and runs the migrations.
// Before a migration changes a library, a copy of it goes next to the file.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := migrateUp(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dataSource(path))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("connect to database: %w", err), db.Close())
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	return nil
}

// inTx stores all that change does, or nothing.
func (s *Store) inTx(ctx context.Context, change func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	// After a commit, this does nothing.
	defer tx.Rollback()

	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// queryAll returns one value for each row. The result is never nil, so the frontend gets an empty list.
func queryAll[T any](ctx context.Context, db *sql.DB, scan func(rows *sql.Rows, value *T) error, query string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := []T{}
	for rows.Next() {
		var value T
		if err := scan(rows, &value); err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

// scanText reads a row with one text column.
func scanText(rows *sql.Rows, value *string) error { return rows.Scan(value) }

func timestamp(at time.Time) string { return at.UTC().Format(time.RFC3339) }

// dataSource puts the pragmas in the address, so every pooled connection gets them.
func dataSource(path string) string {
	options := url.Values{
		"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)"},
		"_txlock": {"immediate"},
	}
	address := url.URL{Scheme: "file", Path: path, RawQuery: options.Encode()}
	return address.String()
}

func migrateUp(path string) error {
	return withMigrator(path, func(db *sql.DB, migrator *migrate.Migrate, migrations source.Driver) error {
		if err := backUp(db, path, migrator, migrations); err != nil {
			return err
		}
		if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return fmt.Errorf("migrate database: %w", err)
		}
		return nil
	})
}

// withMigrator uses its own connection, because closing the migrator closes the database.
func withMigrator(path string, use func(*sql.DB, *migrate.Migrate, source.Driver) error) (err error) {
	db, err := sql.Open("sqlite", dataSource(path))
	if err != nil {
		return fmt.Errorf("open database to migrate: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	target, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	files, err := iofs.New(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	migrator, err := migrate.NewWithInstance("iofs", files, "sqlite", target)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	return use(db, migrator, files)
}
