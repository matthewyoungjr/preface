package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/store"
)

// addOldLibrary makes the folder of the old app, with a real database and one book file. The database stays open.
func addOldLibrary(t *testing.T, support string) (dir string, books *store.Store) {
	t.Helper()
	dir = filepath.Join(support, oldName)
	writeFile(t, filepath.Join(dir, "books", "a", "original.epub"), "book")
	if err := os.Mkdir(filepath.Join(dir, "importing"), 0o700); err != nil {
		t.Fatal(err)
	}
	books, err := store.Open(t.Context(), filepath.Join(dir, libraryFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { books.Close() })
	if err := books.AddCollection(t.Context(), store.Collection{ID: "c", Name: "Sea"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	return dir, books
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func hashesOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	hashes, err := hashFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	return hashes
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestCopyLibrary(t *testing.T) {
	for _, isClosed := range []bool{true, false} {
		support := t.TempDir()
		old, books := addOldLibrary(t, support)
		if isClosed {
			if err := books.Close(); err != nil {
				t.Fatal(err)
			}
		} else if _, err := os.Stat(filepath.Join(old, libraryFile+"-wal")); err != nil {
			t.Fatal("the test needs a -wal file:", err)
		}
		before := hashesOf(t, old)
		dir := filepath.Join(support, appName)

		if mustCopy, err := needsCopy(old, dir); !mustCopy || err != nil {
			t.Fatalf("needs copy = %v, %v", mustCopy, err)
		}
		if err := copyLibrary(old, dir); err != nil {
			t.Fatal(err)
		}
		if mustCopy, err := needsCopy(old, dir); mustCopy || err != nil {
			t.Errorf("needs a second copy = %v, %v", mustCopy, err)
		}
		if after := hashesOf(t, old); !maps.Equal(after, before) {
			t.Error("the old folder changed")
		}
		if got := names(t, support); !slices.Equal(got, []string{appName, oldName}) {
			t.Errorf("folders: %q", got)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "books", "a", "original.epub")); string(got) != "book" {
			t.Errorf("book file: %q, %v", got, err)
		}
		copied, err := store.Open(t.Context(), filepath.Join(dir, libraryFile))
		if err != nil {
			t.Fatal(err)
		}
		defer copied.Close()
		if collections, err := copied.Collections(t.Context()); len(collections) != 1 || collections[0].Name != "Sea" {
			t.Errorf("collections: %v, %v", collections, err)
		}
	}
}

func TestFailedCopyLeavesNothing(t *testing.T) {
	tests := []struct {
		name   string
		damage func(t *testing.T, old, dir string)
		want   string
	}{
		{"file without access", func(t *testing.T, old, _ string) {
			if err := os.Chmod(filepath.Join(old, "books", "a", "original.epub"), 0); err != nil {
				t.Fatal(err)
			}
		}, "permission denied"},
		{"damaged database", func(t *testing.T, old, _ string) {
			writeFile(t, filepath.Join(old, libraryFile), strings.Repeat("damaged", 1000))
		}, "check the copied database"},
		{"full disk", func(t *testing.T, old, _ string) {
			large := filepath.Join(old, "books", "large.pdf")
			writeFile(t, large, "")
			// The file has this size, but takes no space.
			if err := os.Truncate(large, 1e15); err != nil {
				t.Fatal(err)
			}
		}, "not enough free disk space: the copy needs 1000000001 MB, and "},
		{"other files in the way", func(t *testing.T, _, dir string) {
			writeFile(t, filepath.Join(dir, "notes.txt"), "mine")
		}, "make place for the copy"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			support := t.TempDir()
			old, books := addOldLibrary(t, support)
			if err := books.Close(); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(support, appName)
			test.damage(t, old, dir)
			before := names(t, support)

			err := copyLibrary(old, dir)
			if err == nil || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), "Your Quire library has not changed") {
				t.Errorf("error = %v", err)
			}
			if after := names(t, support); !slices.Equal(after, before) {
				t.Errorf("folders: %q, want %q", after, before)
			}
		})
	}
}

func TestCompareFiles(t *testing.T) {
	tests := map[string]func(t *testing.T, copied string){
		"changed": func(t *testing.T, copied string) { writeFile(t, filepath.Join(copied, "a.db-wal"), "tvo") },
		"missing": func(t *testing.T, copied string) {
			if err := os.Remove(filepath.Join(copied, "a.db-wal")); err != nil {
				t.Fatal(err)
			}
		},
		"added": func(t *testing.T, copied string) { writeFile(t, filepath.Join(copied, "b"), "") },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			old, copied := t.TempDir(), t.TempDir()
			for _, dir := range []string{old, copied} {
				writeFile(t, filepath.Join(dir, "a.db"), "one")
				writeFile(t, filepath.Join(dir, "a.db-wal"), "two")
			}
			if err := compareFiles(old, copied); err != nil {
				t.Fatal(err)
			}
			change(t, copied)
			if err := compareFiles(old, copied); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestStartWithoutOldLibrary(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	support := filepath.Join(home, "Library", "Application Support")
	// A folder without a database is not a library.
	if err := os.MkdirAll(filepath.Join(support, oldName), 0o700); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		dir, err := findDataDir()
		if err != nil || dir != filepath.Join(support, appName) {
			t.Fatalf("got %q, %v", dir, err)
		}
		if got := names(t, dir); len(got) != 0 {
			t.Errorf("files: %q", got)
		}
	}
}
