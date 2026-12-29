package library

import (
	"errors"
	"os"
	"testing"

	"github.com/matthewyoungjr/preface/internal/store"
)

func TestRemoveBook(t *testing.T) {
	l := newLibrary(t)
	results, err := l.ImportBooks(t.Context(), []string{smallBook}, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	id := results[0].BookID
	cover, err := l.CoverFile(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cover); err != nil {
		t.Errorf("cover file: %v", err)
	}

	for _, unknown := range []string{"", ".", "..", "../..", "unknown"} {
		if err := l.RemoveBook(t.Context(), unknown, false); !errors.Is(err, store.ErrNoBook) {
			t.Errorf("remove %q: got %v", unknown, err)
		}
	}
	if len(bookFiles(t, l)) == 0 {
		t.Fatal("an unknown id removed files")
	}

	if err := l.RemoveBook(t.Context(), id, false); err != nil {
		t.Fatal(err)
	}
	if left := bookFiles(t, l); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	if books, err := l.ListBooks(t.Context()); err != nil || len(books) != 0 {
		t.Errorf("books = %v, error = %v", books, err)
	}
	if _, err := os.Stat(smallBook); err != nil {
		t.Errorf("the user's own file is gone: %v", err)
	}
}
