package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSpaceUsed(t *testing.T) {
	l := &Library{dataDir: t.TempDir()}
	bookDir := filepath.Join(l.dataDir, "books", "b")
	if err := os.MkdirAll(bookDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for path, size := range map[string]int{filepath.Join(l.dataDir, "library.db"): 100, filepath.Join(bookDir, "original.epub"): 23} {
		if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/etc/hosts", filepath.Join(bookDir, "link")); err != nil {
		t.Fatal(err)
	}
	if used, err := l.SpaceUsed(); err != nil || used != 123 {
		t.Errorf("got %d, %v, want 123", used, err)
	}
}
