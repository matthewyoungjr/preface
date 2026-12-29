package store

import (
	"reflect"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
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

func TestListBooks(t *testing.T) {
	s := openTestStore(t)
	if books, err := s.ListBooks(t.Context()); err != nil || books == nil || len(books) != 0 {
		t.Errorf("an empty library must give an empty list: %v, %v", books, err)
	}
	walden := newBook()
	walden.CoverPath = "books/b/images/0001.png"
	newer := NewBook{ID: "c", SHA256: "other", SourceFormat: "epub", AddedAt: walden.AddedAt.Add(time.Hour), Content: book.Book{Title: "Emma"}}
	for _, b := range []NewBook{walden, newer} {
		if err := s.AddBook(t.Context(), b); err != nil {
			t.Fatal(err)
		}
	}
	checkOrder(t, s, "c", "b")

	// The position is after "Één" and one letter of "go". The note does not count.
	statements := []string{
		"INSERT INTO positions VALUES ('b', 'b-1', 0, 1, 'o', 'now')",
		"UPDATE books SET opened_at = '2026-01-01T00:00:00Z' WHERE id = 'b'",
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	books := checkOrder(t, s, "b", "c")
	want := BookSummary{ID: "b", Title: "Walden", Cover: "0001.png", Status: Unread, OpenedAt: "2026-01-01T00:00:00Z", Collections: []string{}, Started: true, Percent: 80, Quote: "o", Chapter: "Two"}
	if !reflect.DeepEqual(books[0], want) {
		t.Errorf("got %+v, want %+v", books[0], want)
	}
	if !reflect.DeepEqual(books[1], BookSummary{ID: "c", Title: "Emma", Status: Unread, Collections: []string{}}) {
		t.Errorf("got %+v", books[1])
	}
}

func checkOrder(t *testing.T, s *Store, first, second string) []BookSummary {
	t.Helper()
	books, err := s.ListBooks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 2 || books[0].ID != first || books[1].ID != second {
		t.Fatalf("got %+v, want %s then %s", books, first, second)
	}
	return books
}

func TestRemoveBookRemovesItsRows(t *testing.T) {
	s := openTestStore(t)
	if err := s.AddBook(t.Context(), newBook()); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveBook(t.Context(), "b", false); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"books", "sections", "blocks", "toc_entries"} {
		if got := count(t, s, table); got != 0 {
			t.Errorf("%s has %d rows left", table, got)
		}
	}
}
