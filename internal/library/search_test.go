package library

import (
	"strings"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

func addSearchBook(t *testing.T, l *Library, id string) {
	t.Helper()
	long := strings.Repeat("Many words come before it, ", 5) + "the pier" + strings.Repeat(", and more words follow", 5)
	content := book.Book{Title: "Harbour", Sections: []book.Section{
		{Blocks: []book.Block{
			{Kind: book.Text, HTML: `<p>🙂 Sa <b>r&amp;d</b><a data-note="n1" href="#n1">2</a></p>`, Text: "🙂 Sa r&d2"},
			{Kind: book.Note, NoteKey: "n1", HTML: "<p>A lighthouse.</p>", Text: "A lighthouse."},
			{Kind: book.Note, NoteKey: "lost", HTML: "<p>A lighthouse.</p>", Text: "A lighthouse."},
			{Kind: book.Text, HTML: "<p>x</p>", Text: "Une résignation, une Resignation."},
		}},
		{Blocks: []book.Block{
			{Kind: book.Text, HTML: "<p>x</p>", Text: long},
			{Kind: book.Code, HTML: "<pre>x</pre>", Text: "SELECT \"id\"\nFROM users;"},
		}},
	}}
	err := l.store.AddBook(t.Context(), store.NewBook{ID: id, SHA256: id, SourceFormat: "epub", Converter: 99, AddedAt: time.Now(), Content: content})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSearch(t *testing.T) {
	l := newLibrary(t)
	addSearchBook(t, l, "a")
	addSearchBook(t, l, "b")
	tests := []struct {
		query string
		want  []string
	}{
		{"resignation", []string{"Une [résignation], une Resignation.", "Une résignation, une [Resignation]."}},
		{"RÉSIGN", []string{"Une [résign]ation, une Resignation.", "Une résignation, une [Resign]ation."}},
		{"the pier", []string{"…it, Many words come before it, [the pier], and more words follow, and more words follow, and more…"}},
		{"pier the", nil},
		{"lighthouse", []string{"A [lighthouse]."}},
		{`"id"`, []string{"SELECT [\"id\"]\nFROM users;"}},
		{`" OR text:*`, nil},
		{"signat", []string{"Une ré[signat]ion, une Resignation.", "Une résignation, une Re[signat]ion."}},
		{"id\" from", []string{"SELECT \"[id\"\nFROM] users;"}},
		{" Â& ", nil},
		{"r&", []string{"🙂 Sa [r&]d2"}},
		{"d2", []string{"🙂 Sa r&[d2]"}},
		{"🙂", []string{"[🙂] Sa r&d2"}},
		{"%", nil},
		{"", nil},
	}
	for _, test := range tests {
		t.Run(test.query, func(t *testing.T) {
			result, err := l.Search(t.Context(), "b", test.query)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, m := range result.Matches {
				got = append(got, m.Before+"["+m.Quote+"]"+m.After)
			}
			if strings.Join(got, "|") != strings.Join(test.want, "|") {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestSearchPlaces(t *testing.T) {
	l := newLibrary(t)
	addSearchBook(t, l, "b")
	result, err := l.Search(t.Context(), "b", "resignation")
	if err != nil {
		t.Fatal(err)
	}
	want := book.Passage{SectionID: "b-0", StartBlock: 3, StartOffset: 21, EndBlock: 3, EndOffset: 32, Quote: "Resignation"}
	if got := result.Matches[1].Passage; got != want {
		t.Errorf("got %+v", got)
	}
	result, err = l.Search(t.Context(), "b", "lighthouse")
	if err != nil {
		t.Fatal(err)
	}
	mark := book.Passage{SectionID: "b-0", StartBlock: 0, StartOffset: 8, EndBlock: 0, EndOffset: 9, Quote: "lighthouse"}
	if got := result.Matches[0]; got.Passage != mark || !got.InNote {
		t.Errorf("a match in a footnote leads to %+v", got)
	}
}

func TestSearchStopsAtTheLimit(t *testing.T) {
	l := newLibrary(t)
	content := book.Book{Title: "x", Sections: []book.Section{{Blocks: []book.Block{{Kind: book.Text, Text: strings.Repeat("sea ", maxMatches+1)}}}}}
	if err := l.store.AddBook(t.Context(), store.NewBook{ID: "b", SHA256: "b", SourceFormat: "epub", Content: content}); err != nil {
		t.Fatal(err)
	}
	result, err := l.Search(t.Context(), "b", "sea")
	if err != nil || len(result.Matches) != maxMatches || !result.HasMore {
		t.Errorf("%d matches, more %v, %v", len(result.Matches), result.HasMore, err)
	}
}

func TestSearchFollowsTheText(t *testing.T) {
	l := newLibrary(t)
	addSearchBook(t, l, "b")
	count := func(query string) int {
		result, err := l.Search(t.Context(), "b", query)
		if err != nil {
			t.Fatal(err)
		}
		return len(result.Matches)
	}
	next := store.NewContent{BookID: "b", Converter: 100, Content: book.Book{Sections: []book.Section{{Blocks: []book.Block{{Kind: book.Text, Text: "New words."}}}}}}
	if err := l.store.ReplaceContent(t.Context(), next, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if count("new") != 1 || count("pier") != 0 {
		t.Error("a new conversion must replace the search text")
	}
	if err := l.RemoveBook(t.Context(), "b", false); err != nil {
		t.Fatal(err)
	}
	if count("new") != 0 {
		t.Error("a removed book must have no search text")
	}
}
