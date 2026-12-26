package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/matthewyoungjr/quire/internal/store"
)

// addLibrary makes a data folder with a real database and one book file.
func addLibrary(t *testing.T, parent, name string) *store.Store {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.MkdirAll(filepath.Join(dir, "books", "a"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "books", "a", "original.epub"), []byte("book"), 0o600); err != nil {
		t.Fatal(err)
	}
	books, err := store.Open(t.Context(), filepath.Join(dir, libraryFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { books.Close() })
	return books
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

func TestDataDirIsNew(t *testing.T) {
	parent := t.TempDir()
	for range 2 {
		dir, err := openDataDir(t.Context(), parent)
		if err != nil || dir != filepath.Join(parent, "Quire") {
			t.Fatalf("got %q, %v", dir, err)
		}
	}
	if got := names(t, parent); !slices.Equal(got, []string{"Quire"}) {
		t.Errorf("folders: %q", got)
	}
}

func TestOldDataDirMoves(t *testing.T) {
	for _, old := range oldNames {
		t.Run(old, func(t *testing.T) {
			parent := t.TempDir()
			if err := addLibrary(t, parent, old).Close(); err != nil {
				t.Fatal(err)
			}
			// The second start must not move or copy anything.
			for range 2 {
				if _, err := openDataDir(t.Context(), parent); err != nil {
					t.Fatal(err)
				}
			}
			folders := names(t, parent)
			if len(folders) != 2 || folders[0] != "Quire" || !strings.HasPrefix(folders[1], "Quire backup ") {
				t.Fatalf("folders: %q", folders)
			}
			for _, folder := range folders {
				if data, err := os.ReadFile(filepath.Join(parent, folder, "books", "a", "original.epub")); string(data) != "book" {
					t.Errorf("%s: %q, %v", folder, data, err)
				}
				books, err := store.Open(t.Context(), filepath.Join(parent, folder, libraryFile))
				if err != nil {
					t.Fatalf("%s: %v", folder, err)
				}
				books.Close()
			}
		})
	}
}

func TestDataDirStaysWhenUnsure(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, parent string)
		want    string
	}{
		{"two old folders", func(t *testing.T, parent string) {
			addLibrary(t, parent, "Book Reader")
			addLibrary(t, parent, "Lagune")
		}, "Book Reader, Lagune"},
		{"new and old folder", func(t *testing.T, parent string) {
			addLibrary(t, parent, "Quire")
			addLibrary(t, parent, "Book Reader")
		}, "Quire, Book Reader"},
		{"old app is open", func(t *testing.T, parent string) { addLibrary(t, parent, "Book Reader") }, "still open"},
		{"old folder without a library", func(t *testing.T, parent string) {
			if err := os.Mkdir(filepath.Join(parent, "Book Reader"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, "no such file"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parent := t.TempDir()
			test.prepare(t, parent)
			before := names(t, parent)
			if _, err := openDataDir(t.Context(), parent); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %v", err)
			}
			if after := names(t, parent); !slices.Equal(before, after) {
				t.Errorf("folders: %q", after)
			}
		})
	}
}
