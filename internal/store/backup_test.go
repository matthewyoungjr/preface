package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const oldLibrary = `
	INSERT INTO books (id, sha256, title, source_format, source_path, converter, added_at)
		VALUES ('read', 'h1', 'Walden', 'epub', 'p', 1, 'now'), ('new', 'h2', 'Emma', 'epub', 'p', 1, 'now');
	INSERT INTO sections (id, book_id, ordinal, char_count) VALUES ('s', 'read', 0, 10);
	INSERT INTO positions (book_id, section_id, block_ordinal, char_offset, quote, updated_at) VALUES ('read', 's', 0, 4, 'q', 'now');
	INSERT INTO highlights (id, book_id, book_title, section_id, start_block, start_offset, end_block, end_offset, quote, color, note, created_at, updated_at)
		VALUES ('h', 'read', 'Walden', 's', 0, 0, 0, 4, 'pond', 'blue', 'my note', 'now', 'now');`

// contentOf returns what a reader would miss after a bad update.
func contentOf(t *testing.T, db *sql.DB) string {
	t.Helper()
	var content string
	err := db.QueryRow(`SELECT (SELECT group_concat(id || title) FROM (SELECT * FROM books ORDER BY id))
		|| (SELECT group_concat(quote || color || note) FROM highlights)
		|| (SELECT group_concat(book_id || char_offset) FROM positions)`).Scan(&content)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestOpenBacksUpAnOldLibrary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	if err := openMigrator(t, path).Migrate(10); err != nil {
		t.Fatal(err)
	}
	old, err := sql.Open("sqlite", dataSource(path))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(oldLibrary); err != nil {
		t.Fatal(err)
	}
	want := contentOf(t, old)
	old.Close()

	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	books, err := s.ListBooks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	status := map[string]Status{}
	for _, b := range books {
		status[b.ID] = b.Status
	}
	if status["read"] != Reading || status["new"] != Unread {
		t.Errorf("status after the migration: %v", status)
	}

	backup, err := sql.Open("sqlite", backupPath(path, 10))
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	if got := contentOf(t, backup); got != want || contentOf(t, s.db) != want {
		t.Errorf("backup holds %q, want %q", got, want)
	}
	var version int
	if err := backup.QueryRow("SELECT version FROM schema_migrations").Scan(&version); err != nil || version != 10 {
		t.Errorf("backup has version %d, error = %v", version, err)
	}
}

func TestOpenMakesNoNeedlessBackup(t *testing.T) {
	folder := t.TempDir()
	for range 2 {
		s, err := Open(t.Context(), filepath.Join(folder, "library.db"))
		if err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 1 {
		t.Errorf("files = %v, error = %v", files, err)
	}
}

func TestOpenChangesNothingWithoutABackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	migrator := openMigrator(t, path)
	if err := migrator.Migrate(10); err != nil {
		t.Fatal(err)
	}
	// A folder with the name of the backup makes the copy fail.
	if err := os.MkdirAll(filepath.Join(backupPath(path, 10), "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(t.Context(), path); err == nil {
		s.Close()
		t.Fatal("want an error")
	}
	if version, isBroken, err := migrator.Version(); version != 10 || isBroken || err != nil {
		t.Errorf("version = %d, broken = %v, error = %v", version, isBroken, err)
	}
}

func TestOnlyTheTwoNewestBackupsStay(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "library.db")
	if err := openMigrator(t, path).Migrate(11); err != nil {
		t.Fatal(err)
	}
	others := []string{
		"library-backup-x.db", "library-backup-010.db", "library-backup-3.db.txt", "my library-backup-4.db", "library-backup-5 copy.db", "library-backup-.db", "notes.txt",
	}
	for _, name := range append([]string{"library-backup-8.db", "library-backup-9.db", "library-backup-10.db"}, others...) {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(folder, "library-backup-2.db"), 0o700); err != nil {
		t.Fatal(err)
	}

	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	want := append([]string{"library.db", "library-backup-2.db", "library-backup-10.db", "library-backup-11.db"}, others...)
	slices.Sort(want)
	var got []string
	files, err := os.ReadDir(folder)
	for _, file := range files {
		// The migrator of the test still has the database open.
		if !strings.HasSuffix(file.Name(), "-wal") && !strings.HasSuffix(file.Name(), "-shm") {
			got = append(got, file.Name())
		}
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("files = %q, want %q, error = %v", got, want, err)
	}
}

func TestAFailedBackupRemovesNothing(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "library.db")
	if err := openMigrator(t, path).Migrate(11); err != nil {
		t.Fatal(err)
	}
	// A folder with the name of the new backup makes the copy fail.
	if err := os.MkdirAll(filepath.Join(backupPath(path, 11), "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, version := range []uint{8, 9, 10} {
		if err := os.WriteFile(backupPath(path, version), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if s, err := Open(t.Context(), path); err == nil {
		s.Close()
		t.Fatal("want an error")
	}
	for _, version := range []uint{8, 9, 10} {
		if _, err := os.Stat(backupPath(path, version)); err != nil {
			t.Error(err)
		}
	}
}

func TestCheckCopyFindsABadCopy(t *testing.T) {
	folder := t.TempDir()
	full, empty := filepath.Join(folder, "full.db"), filepath.Join(folder, "empty.db")
	s, err := Open(t.Context(), full)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := copyDatabase(s.db, empty); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBook(t.Context(), newBook()); err != nil {
		t.Fatal(err)
	}
	if checkCopy(s.db, empty) == nil {
		t.Error("a copy without the book must fail")
	}
	broken := filepath.Join(folder, "broken.db")
	if err := os.WriteFile(broken, []byte("not a database, but long enough to look at"), 0o600); err != nil {
		t.Fatal(err)
	}
	if checkCopy(s.db, broken) == nil {
		t.Error("a broken copy must fail")
	}
}
