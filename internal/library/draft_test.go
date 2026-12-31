package library

import (
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

func TestSaveDraftOfDetails(t *testing.T) {
	old := store.Details{Title: "Old", Author: "Me", Rating: 3}
	tests := []struct {
		name  string
		write func(l *Library, id string) error
		want  store.Details
	}{
		{"nothing written", func(*Library, string) error { return nil }, old},
		{"the last text wins", func(l *Library, id string) error {
			l.KeepDetails(id, store.Details{Title: "N"})
			l.KeepDetails(id, store.Details{Title: " New ", Author: "Me", Rating: 3})
			return nil
		}, store.Details{Title: "New", Author: "Me", Rating: 3}},
		{"an unfinished line", func(l *Library, id string) error {
			l.KeepDetails(id, store.Details{Title: "Old", Author: "Me", Rating: 3, Line: "Remember the se"})
			return nil
		}, store.Details{Title: "Old", Author: "Me", Rating: 3, Line: "Remember the se"}},
		{"no title", func(l *Library, id string) error {
			l.KeepDetails(id, store.Details{Title: " ", Author: "Me", Rating: 3})
			return nil
		}, old},
		{"a finished change replaces the draft", func(l *Library, id string) error {
			l.KeepDetails(id, store.Details{Title: "Draft"})
			return l.SaveDetails(t.Context(), id, store.Details{Title: "Saved"})
		}, store.Details{Title: "Saved"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := newLibrary(t)
			id := importSmallBook(t, l)
			if err := l.SaveDetails(t.Context(), id, old); err != nil {
				t.Fatal(err)
			}
			if err := test.write(l, id); err != nil {
				t.Fatal(err)
			}
			if err := l.SaveDraft(t.Context()); err != nil {
				t.Fatal(err)
			}
			if info, err := l.BookInfo(t.Context(), id); err != nil || info.Details != test.want {
				t.Errorf("details = %+v, want %+v, error = %v", info.Details, test.want, err)
			}
		})
	}
}

func TestSaveDraftOfANote(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	added, err := l.AddHighlight(t.Context(), id, book.Passage{SectionID: opened.Sections[0].ID, EndOffset: 3}, "blue", "old")
	if err != nil {
		t.Fatal(err)
	}
	l.KeepNote(added.ID, "blue", "new")
	if err := l.SaveDraft(t.Context()); err != nil {
		t.Fatal(err)
	}
	notebook, err := l.Notebook(t.Context(), "")
	if err != nil || len(notebook.Entries) != 1 || notebook.Entries[0].Note != "new" {
		t.Errorf("notebook = %+v, error = %v", notebook, err)
	}

	l.KeepNote(added.ID, "blue", "later")
	if err := l.RemoveHighlight(t.Context(), added.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveDraft(t.Context()); err != nil {
		t.Errorf("the note of a removed highlight: %v", err)
	}
}

func TestSaveDraftOfANewHighlight(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	selected := book.Passage{SectionID: opened.Sections[0].ID, EndOffset: 3}
	saved := func() int {
		t.Helper()
		if err := l.SaveDraft(t.Context()); err != nil {
			t.Fatal(err)
		}
		notebook, err := l.Notebook(t.Context(), "")
		if err != nil {
			t.Fatal(err)
		}
		return len(notebook.Entries)
	}

	l.KeepHighlight(id, selected, "amber", "a note")
	l.KeepHighlight(id, selected, "amber", "")
	if count := saved(); count != 0 {
		t.Errorf("an empty note gives %d highlights, want 0", count)
	}
	l.KeepHighlight(id, selected, "amber", "a note")
	if _, err := l.AddHighlight(t.Context(), id, selected, "amber", "a note"); err != nil {
		t.Fatal(err)
	}
	if count := saved(); count != 1 {
		t.Errorf("a finished highlight is saved %d times, want 1", count)
	}
	l.KeepHighlight(id, selected, "rose", "another note")
	if count := saved(); count != 2 {
		t.Errorf("got %d highlights, want 2", count)
	}
}
