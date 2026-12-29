package library

import (
	"testing"

	"github.com/matthewyoungjr/quire/internal/book"
	"github.com/matthewyoungjr/quire/internal/store"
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
