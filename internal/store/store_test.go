package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	// The space and the question mark check that the path is escaped.
	path := filepath.Join(t.TempDir(), "a folder?.db")
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestEveryConnectionGetsThePragmas(t *testing.T) {
	s := openTestStore(t)
	for range 3 {
		// Each connection stays open, so the pool must make a new one.
		conn, err := s.db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		checkPragma(t, conn, "foreign_keys", "1")
		checkPragma(t, conn, "journal_mode", "wal")
	}
}

func checkPragma(t *testing.T, conn *sql.Conn, name, want string) {
	t.Helper()
	var got string
	if err := conn.QueryRowContext(context.Background(), "PRAGMA "+name).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

func TestOpenTwiceKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	first, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO books (id, sha256, title, source_format, source_path, converter, added_at)
		VALUES ('b', 'hash', 'Walden', 'epub', 'p', 1, 'now')`
	if _, err := first.db.Exec(insert); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var title string
	if err := second.db.QueryRow("SELECT title FROM books").Scan(&title); err != nil || title != "Walden" {
		t.Errorf("title = %q, error = %v", title, err)
	}
}

func TestMigrationsGoDownAndUp(t *testing.T) {
	migrator := openMigrator(t, filepath.Join(t.TempDir(), "library.db"))
	for _, step := range []func() error{migrator.Up, migrator.Down, migrator.Up} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
}

func openMigrator(t *testing.T, path string) *migrate.Migrate {
	t.Helper()
	db, err := sql.Open("sqlite", dataSource(path))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	target, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		t.Fatal(err)
	}
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := migrate.NewWithInstance("iofs", source, "sqlite", target)
	if err != nil {
		t.Fatal(err)
	}
	return migrator
}
