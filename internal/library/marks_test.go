package library

import (
	"errors"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

func openTestBook(t *testing.T, l *Library, id string) OpenedBook {
	t.Helper()
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return opened
}

func TestHighlights(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	boats := book.Passage{SectionID: "b-0", StartBlock: 3, StartOffset: 3, EndBlock: 3, EndOffset: 12, Quote: "ignored"}
	added, err := l.AddHighlight(t.Context(), "b", boats, "amber", "Nice")
	if err != nil {
		t.Fatal(err)
	}
	if added.Quote != "boats 🙂" || added.StartOffset != 4 || added.EndOffset != 11 {
		t.Errorf("added %+v", added)
	}
	if got := openTestBook(t, l, "b").Highlights; len(got) != 1 || got[0] != added {
		t.Errorf("opened with %+v", got)
	}
	if err := l.ChangeHighlight(t.Context(), added.ID, "rose", ""); err != nil {
		t.Fatal(err)
	}
	if got := openTestBook(t, l, "b").Highlights[0]; got.Color != "rose" || got.Note != "" {
		t.Errorf("changed to %+v", got)
	}
	if err := l.RemoveHighlight(t.Context(), added.ID); err != nil {
		t.Fatal(err)
	}
	if got := openTestBook(t, l, "b").Highlights; len(got) != 0 {
		t.Errorf("after removal: %+v", got)
	}
}

func TestBadHighlights(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	addReadingBook(t, l, "other")
	good := book.Passage{SectionID: "b-0", StartBlock: 3, EndBlock: 3, EndOffset: 9}
	noText := book.Passage{SectionID: "b-0", StartBlock: 2, EndBlock: 2, EndOffset: 9}
	tests := []struct {
		name, bookID, color string
		selected            book.Passage
		want                error
	}{
		{"no text", "b", "blue", noText, errNoText},
		{"section of another book", "other", "blue", good, store.ErrNoSection},
		{"unknown section", "b", "blue", book.Passage{SectionID: "x"}, store.ErrNoSection},
		{"unknown colour", "b", "green", good, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := l.AddHighlight(t.Context(), test.bookID, test.selected, test.color, "")
			if err == nil || test.want != nil && !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
	if err := l.RemoveHighlight(t.Context(), "x"); !errors.Is(err, store.ErrNoMark) {
		t.Errorf("unknown highlight: %v", err)
	}
}

func TestBookmarks(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	added, err := l.AddBookmark(t.Context(), "b", book.Position{SectionID: "b-0", Block: 3, Offset: 4})
	if err != nil || added.Quote != "boats 🙂 came in." {
		t.Fatalf("added %+v, %v", added, err)
	}
	if got := openTestBook(t, l, "b").Bookmarks; len(got) != 1 || got[0] != added {
		t.Errorf("opened with %+v", got)
	}
	if err := l.RemoveBookmark(t.Context(), added.ID); err != nil {
		t.Fatal(err)
	}
	if got := openTestBook(t, l, "b").Bookmarks; len(got) != 0 {
		t.Errorf("after removal: %+v", got)
	}
}

func TestUpgradeKeepsMarks(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	boats := book.Passage{SectionID: "b-0", StartBlock: 3, StartOffset: 4, EndBlock: 3, EndOffset: 20}
	if _, err := l.AddHighlight(t.Context(), "b", boats, "blue", ""); err != nil {
		t.Fatal(err)
	}
	end := book.Passage{SectionID: "b-1", EndOffset: 8}
	if _, err := l.AddHighlight(t.Context(), "b", end, "blue", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := l.AddBookmark(t.Context(), "b", book.Position{SectionID: "b-0", Block: 3, Offset: 4}); err != nil {
		t.Fatal(err)
	}
	// The new converter finds one more block, splits the paragraph and loses the last section.
	content := book.Book{Title: "Harbour", Sections: []book.Section{{ID: "b-0", Blocks: []book.Block{
		{Kind: book.Text, Text: "New."}, {Kind: book.Text, Text: "The boats 🙂"}, {Kind: book.Text, Text: "came in."},
	}}}}
	next := store.NewContent{BookID: "b", Converter: 100, Content: content}
	if err := l.movePlaces(t.Context(), &next); err != nil {
		t.Fatal(err)
	}
	if err := l.store.ReplaceContent(t.Context(), next, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	opened := openTestBook(t, l, "b")
	if len(opened.Bookmarks) != 1 || opened.Bookmarks[0].Block != 1 || opened.Bookmarks[0].Offset != 4 {
		t.Errorf("bookmarks %+v", opened.Bookmarks)
	}
	moved, lost := opened.Highlights[0], opened.Highlights[1]
	if moved.Missing || moved.StartBlock != 1 || moved.StartOffset != 4 || moved.EndBlock != 2 || moved.EndOffset != 8 {
		t.Errorf("moved to %+v", moved)
	}
	if !lost.Missing || lost.Quote != "The end." {
		t.Errorf("a highlight without its text must stay in the list: %+v", lost)
	}
}

func TestRemovedBookKeepsItsHighlights(t *testing.T) {
	for _, withHighlights := range []bool{false, true} {
		l := newLibrary(t)
		addReadingBook(t, l, "b")
		if _, err := l.AddHighlight(t.Context(), "b", book.Passage{SectionID: "b-1", EndOffset: 8}, "blue", ""); err != nil {
			t.Fatal(err)
		}
		id := openTestBook(t, l, "b").Highlights[0].ID
		if err := l.RemoveBook(t.Context(), "b", withHighlights); err != nil {
			t.Fatal(err)
		}
		// Only a highlight that is still there can change.
		err := l.ChangeHighlight(t.Context(), id, "rose", "")
		if isGone := errors.Is(err, store.ErrNoMark); isGone != withHighlights {
			t.Errorf("withHighlights %v: %v", withHighlights, err)
		}
	}
}
