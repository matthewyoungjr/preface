package store

import (
	"path/filepath"
	"testing"
)

func TestCopyTo(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.db.Exec(oldLibrary); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "copy.db")
	if err := s.CopyTo(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	migrator := openMigrator(t, path)
	if version, isBroken, err := migrator.Version(); version != lastSchema || isBroken || err != nil {
		t.Errorf("version = %d, broken = %v, error = %v", version, isBroken, err)
	}
	copied, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if got, want := contentOf(t, copied.db), contentOf(t, s.db); got != want {
		t.Errorf("content = %q, want %q", got, want)
	}
}
