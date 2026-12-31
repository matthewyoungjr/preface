package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/matthewyoungjr/preface/internal/book"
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

// A copy for version 0.2.0 loses only what that version does not know.
func TestLanguagesGoDownAndUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	block := book.Block{Kind: book.Code, HTML: "<pre>x</pre>", Text: "x", GivenLanguage: "golang", FoundLanguage: "golang", Language: "Go"}
	content := book.Book{Title: "T", Subjects: []string{"One", "Two"}, Sections: []book.Section{{Blocks: []book.Block{block}}}}
	if err := s.AddBook(t.Context(), NewBook{ID: "b", SHA256: "b", SourceFormat: "epub", LanguageRules: 1, Content: content}); err != nil {
		t.Fatal(err)
	}
	place := book.Position{SectionID: SectionID("b", 0), Quote: "x"}
	choices := LanguageChoices{Labels: map[string]string{"Go": "Rust"}, Listings: []ListingChoice{{Position: place, Language: ""}}}
	if err := s.SaveChoices(t.Context(), "b", choices, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LanguageChoices(t.Context(), "b"); err != nil || got.Labels["Go"] != "Rust" || got.Listings[0].Position != place {
		t.Errorf("choices %+v, %v", got, err)
	}
	if code, err := s.CodeOf(t.Context(), "b"); err != nil || code.Rules != 1 || len(code.Subjects) != 2 || code.Listings[0].GivenLanguage != "golang" {
		t.Errorf("code %+v, %v", code, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	migrator := openMigrator(t, path)
	if err := errors.Join(migrator.Migrate(15), migrator.Migrate(16)); err != nil {
		t.Fatal(err)
	}
	s, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	code, err := s.CodeOf(t.Context(), "b")
	if err != nil || code.Rules != 0 || code.Listings[0].Language != "Go" || code.Listings[0].HTML != block.HTML {
		t.Errorf("code %+v, %v", code, err)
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
