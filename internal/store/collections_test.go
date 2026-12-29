package store

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
)

func onlyBook(t *testing.T, s *Store) BookSummary {
	t.Helper()
	books, err := s.ListBooks(t.Context())
	if err != nil || len(books) != 1 {
		t.Fatalf("books = %v, error = %v", books, err)
	}
	return books[0]
}

func TestStatus(t *testing.T) {
	s := openTestStore(t)
	if err := s.AddBook(t.Context(), newBook()); err != nil {
		t.Fatal(err)
	}
	place := book.Position{SectionID: SectionID("b", 1), Offset: 1}
	open := func() error { return s.MarkOpened(t.Context(), "b", time.Now()) }
	set := func(status Status) func() error {
		return func() error { return s.SetStatus(t.Context(), "b", status) }
	}
	steps := []struct {
		name string
		do   func() error
		want Status
	}{
		{"new", func() error { return nil }, Unread},
		{"opened", open, Reading},
		{"finished", set(Finished), Finished},
		{"earlier page", func() error { return s.SavePosition(t.Context(), "b", place, time.Now()) }, Finished},
		{"opened again", open, Finished},
		{"marked as unread", set(Unread), Unread},
		{"opened after that", open, Reading},
	}
	for _, step := range steps {
		if err := step.do(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := onlyBook(t, s).Status; got != step.want {
			t.Errorf("%s: status = %q, want %q", step.name, got, step.want)
		}
	}
	if got, found, err := s.Position(t.Context(), "b"); got.SectionID != place.SectionID || !found || err != nil {
		t.Errorf("position = %v, %v, %v", got, found, err)
	}
	if err := s.SetStatus(t.Context(), "b", "other"); err == nil {
		t.Error("an unknown status must fail")
	}
	if err := s.SetStatus(t.Context(), "x", Finished); !errors.Is(err, ErrNoBook) {
		t.Errorf("unknown book: %v", err)
	}
}

func TestCollections(t *testing.T) {
	s := openTestStore(t)
	if err := s.AddBook(t.Context(), newBook()); err != nil {
		t.Fatal(err)
	}
	add := func(id, name string) error {
		return s.AddCollection(t.Context(), Collection{ID: id, Name: name}, time.Now())
	}
	if err := errors.Join(add("1", "Work"), add("2", "Classics")); err != nil {
		t.Fatal(err)
	}
	if add("3", "work") == nil || add("4", "") == nil {
		t.Error("a name must be new and not empty")
	}
	for _, id := range []string{"1", "2", "2"} {
		if err := s.PutInCollection(t.Context(), id, "b", true); err != nil {
			t.Fatal(err)
		}
	}
	got := onlyBook(t, s).Collections
	slices.Sort(got)
	if !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("collections of the book = %v", got)
	}

	err := errors.Join(
		s.PutInCollection(t.Context(), "2", "b", false),
		s.RenameCollection(t.Context(), "2", "Old books"),
		s.RemoveCollection(t.Context(), "1"),
	)
	if err != nil {
		t.Fatal(err)
	}
	collections, err := s.Collections(t.Context())
	if err != nil || !slices.Equal(collections, []Collection{{"2", "Old books"}}) {
		t.Errorf("collections = %v, error = %v", collections, err)
	}
	if got := onlyBook(t, s).Collections; len(got) != 0 {
		t.Errorf("collections of the book = %v", got)
	}
	if err := s.RemoveCollection(t.Context(), "1"); !errors.Is(err, ErrNoCollection) {
		t.Errorf("unknown collection: %v", err)
	}

	if err := s.PutInCollection(t.Context(), "2", "b", true); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveBook(t.Context(), "b", false); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, "collection_books"); n != 0 {
		t.Errorf("%d rows stay after the book", n)
	}
}
