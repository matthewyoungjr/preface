package store

import (
	"testing"
	"time"

	"bookreader/internal/book"
)

func newBook() NewBook {
	return NewBook{
		ID: "b", SHA256: "hash", SourceFormat: "epub", SourcePath: "books/b/original.epub", Converter: 1, AddedAt: time.Now(),
		Content: book.Book{
			Title: "Walden",
			Sections: []book.Section{
				{Title: "One", Blocks: []book.Block{{Kind: book.Heading, Text: "Één"}, {Kind: book.Note, Text: "x", NoteKey: "n1"}}},
				{Title: "Two", Blocks: []book.Block{{Kind: book.Code, Text: "go", Language: "go"}}},
			},
			Contents: []book.ContentsEntry{{Title: "Two", Section: 1}},
		},
	}
}

func count(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAddBook(t *testing.T) {
	s := openTestStore(t)
	if err := s.AddBook(t.Context(), newBook()); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"books": 1, "sections": 2, "blocks": 3, "toc_entries": 1} {
		if got := count(t, s, table); got != want {
			t.Errorf("%s has %d rows, want %d", table, got, want)
		}
	}
	var chars int
	if err := s.db.QueryRow("SELECT char_count FROM books").Scan(&chars); err != nil || chars != 5 {
		t.Errorf("char_count = %d, error = %v", chars, err)
	}

	id, found, err := s.FindByHash(t.Context(), "hash")
	if id != "b" || !found || err != nil {
		t.Errorf("same hash: %q, %v, %v", id, found, err)
	}
	if _, found, err := s.FindByHash(t.Context(), "other"); found || err != nil {
		t.Errorf("other hash: %v, %v", found, err)
	}
}

func TestAddBookStoresAllOrNothing(t *testing.T) {
	s := openTestStore(t)
	bad := newBook()
	bad.Content.Sections[1].Blocks[0].Kind = "unknown"
	if err := s.AddBook(t.Context(), bad); err == nil {
		t.Fatal("want an error")
	}
	for _, table := range []string{"books", "sections", "blocks", "toc_entries"} {
		if got := count(t, s, table); got != 0 {
			t.Errorf("%s has %d rows after a failure", table, got)
		}
	}
}
