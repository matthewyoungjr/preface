package library

import (
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

func addHighlight(t *testing.T, l *Library, bookID string, selected book.Passage, note string) {
	t.Helper()
	if _, err := l.AddHighlight(t.Context(), bookID, selected, "blue", note); err != nil {
		t.Fatal(err)
	}
}

func openNotebook(t *testing.T, l *Library, query string) Notebook {
	t.Helper()
	notebook, err := l.Notebook(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	return notebook
}

func TestNotebook(t *testing.T) {
	l := newLibrary(t)
	if empty := openNotebook(t, l, ""); empty.Books == nil || empty.Entries == nil || len(empty.Entries) != 0 {
		t.Errorf("without highlights: %+v", empty)
	}
	addReadingBook(t, l, "a-b")
	addReadingBook(t, l, "c")
	addHighlight(t, l, "a-b", book.Passage{SectionID: "a-b-0", StartBlock: 3, EndBlock: 3, EndOffset: 9}, "Café")
	addHighlight(t, l, "c", book.Passage{SectionID: "c-1", EndOffset: 8}, "")
	if err := l.RemoveBook(t.Context(), "a-b", false); err != nil {
		t.Fatal(err)
	}

	all := openNotebook(t, l, " ")
	if len(all.Books) != 2 || all.Books[0] != (NotebookBook{ID: "a-b", Title: "Harbour", Removed: true, FileName: "Harbour.md"}) || all.Books[1].Removed {
		t.Errorf("books %+v", all.Books)
	}
	if len(all.Entries) != 2 || all.Entries[0].BookID != "c" || all.Entries[0].Chapter != "Two" {
		t.Fatalf("the newest must come first: %+v", all.Entries)
	}
	kept := all.Entries[1]
	if !kept.Removed || kept.Chapter != "Boats" || kept.Parts[0].Text != "The boats" || kept.Note != "Café" {
		t.Errorf("a highlight of a removed book: %+v", kept)
	}

	for query, want := range map[string]int{"cafe": 1, "THE": 2, "boats": 1, "two": 1, "harbour": 2, "x": 0} {
		if got := openNotebook(t, l, query); len(got.Entries) != want || len(got.Books) != 2 {
			t.Errorf("%q: %d entries and %d books, want %d and 2", query, len(got.Entries), len(got.Books), want)
		}
	}
}

func TestNotebookAfterNewConversion(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	addHighlight(t, l, "b", book.Passage{SectionID: "b-0", StartBlock: 3, EndBlock: 3, EndOffset: 9}, "")
	addHighlight(t, l, "b", book.Passage{SectionID: "b-1", EndOffset: 8}, "")
	openNotebook(t, l, "")
	// The new converter sees that the first text is code, and loses the last section.
	content := book.Book{Title: "Harbour", Sections: []book.Section{{Title: "New", Blocks: []book.Block{{Kind: book.Code, Text: "The boats", Language: "Go"}}}}}
	next := store.NewContent{BookID: "b", Converter: 100, Content: content}
	if err := l.store.ReplaceContent(t.Context(), next, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	entries := openNotebook(t, l, "").Entries
	if lost := entries[0]; lost.Chapter != "Two" || lost.Parts[0].Text != "The end." {
		t.Errorf("a highlight without its text must stay as it was: %+v", lost)
	}
	if found := entries[1]; found.Chapter != "New" || !found.Parts[0].IsCode || found.Block != 0 {
		t.Errorf("found again as %+v", found)
	}
}
