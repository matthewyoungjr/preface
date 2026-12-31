package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/highlight"
	"github.com/matthewyoungjr/preface/internal/store"
)

const goCode = "package main\n\nfunc main() {\n}"

// addOldCode stores a book as version 0.2.0 did, with a wrong language for each listing.
func addOldCode(t *testing.T, l *Library, id string, texts ...string) {
	t.Helper()
	blocks := []book.Block{{Kind: book.Text, HTML: "<p>Words</p>", Text: "Words"}}
	for _, text := range texts {
		block := book.Block{Kind: book.Code, HTML: "<pre><code></code></pre>", Text: text}
		highlight.Recolor(&block, "ruby")
		blocks = append(blocks, block)
	}
	err := l.store.AddBook(t.Context(), store.NewBook{
		ID: id, SHA256: id, SourceFormat: "epub", SourcePath: "books/" + id + "/original.epub", Converter: 6, AddedAt: time.Now(),
		Content: book.Book{Title: "Code", Sections: []book.Section{{Blocks: blocks}}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// labelsOf returns the labels of the listings in the first section, as the reader sees them.
func labelsOf(t *testing.T, l *Library, bookID string) []string {
	t.Helper()
	section, err := l.Section(t.Context(), store.SectionID(bookID, 0))
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, block := range section.Blocks {
		if block.Kind == book.Code {
			labels = append(labels, block.Language)
		}
	}
	return labels
}

func recolorAll(t *testing.T, l *Library) {
	t.Helper()
	if err := l.RecolorBooks(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestRecolorChangesOnlyTheColors(t *testing.T) {
	l := newLibrary(t)
	addOldCode(t, l, "b", goCode, "Total: 12")
	section := store.SectionID("b", 0)
	addHighlight(t, l, "b", book.Passage{SectionID: section, StartBlock: 0, EndBlock: 1, EndOffset: 12}, "a note")
	if parts := openNotebook(t, l, "").Entries[0].Parts; parts[1].Language != "Ruby" {
		t.Fatalf("parts %+v", parts)
	}
	l.SavePosition("b", book.Position{SectionID: section, Block: 1, Offset: 8})
	before := openTestBook(t, l, "b")
	l.CloseBook("b")
	recolorAll(t, l)

	if labels := labelsOf(t, l, "b"); labels[0] != "Go" || labels[1] != "" {
		t.Errorf("labels %q", labels)
	}
	after := openTestBook(t, l, "b")
	if after.Position != before.Position || after.CharCount != before.CharCount || after.Highlights[0] != before.Highlights[0] {
		t.Errorf("%+v became %+v", before, after)
	}
	entry := openNotebook(t, l, "").Entries[0]
	if entry.Note != "a note" || entry.Parts[1].Language != "Go" || entry.Parts[1].Text != "package main" {
		t.Errorf("entry %+v", entry)
	}
}

func TestRecolorReadsTheOriginalOnce(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	code, err := l.store.CodeOf(t.Context(), id)
	if err != nil || len(code.Listings) != 1 || code.Listings[0].GivenLanguage != "go" || code.Rules != highlight.Version {
		t.Fatalf("code %+v, %v", code, err)
	}
	// Version 0.2.0 did not keep the name.
	code.Rules, code.Listings[0].GivenLanguage = 0, ""
	if err := l.store.SaveColors(t.Context(), id, code); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(l.dataDir, "books", id, "original.epub")
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	recolorAll(t, l)
	code, err = l.store.CodeOf(t.Context(), id)
	if err != nil || code.Listings[0].GivenLanguage != "go" || code.Rules != highlight.Version {
		t.Errorf("code %+v, %v", code, err)
	}
	after, err := os.ReadFile(original)
	if err != nil || string(after) != string(before) {
		t.Errorf("the original file changed: %v", err)
	}
	if left, err := os.ReadDir(l.importingDir()); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

func TestRecolorContinuesAfterAStop(t *testing.T) {
	l := newLibrary(t)
	addOldCode(t, l, "a", goCode)
	addOldCode(t, l, "b", goCode)
	openTestBook(t, l, "a")
	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()
	if err := l.RecolorBooks(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v", err)
	}
	if a, b := labelsOf(t, l, "a"), labelsOf(t, l, "b"); a[0] != "Ruby" || b[0] != "Go" {
		t.Errorf("the open book has %q, the other one %q", a, b)
	}
	l.CloseBook("a")
	recolorAll(t, l)
	if a := labelsOf(t, l, "a"); a[0] != "Go" {
		t.Errorf("labels %q", a)
	}
	if left, err := l.store.FindOldColors(t.Context(), highlight.Version); err != nil || len(left) != 0 {
		t.Errorf("left %v, %v", left, err)
	}
}

// Two listings are clear, one is not, one is output and one is Python. The rules have run.
func addCode(t *testing.T, l *Library) {
	t.Helper()
	addOldCode(t, l, "b", goCode, "package other", "BidCapture", "Error: no such file", "def run(self):\n    return self.x")
	recolorAll(t, l)
}

// choose corrects a listing. The first one has the number 1, because a paragraph is before it.
func choose(t *testing.T, l *Library, number int, forAll bool, language *string) {
	t.Helper()
	if err := l.ChooseLanguage(t.Context(), "b", store.SectionID("b", 0), number, forAll, language); err != nil {
		t.Fatal(err)
	}
}

func TestChooseLanguage(t *testing.T) {
	type choice struct {
		number   int
		forAll   bool
		language *string
	}
	const this, all = false, true
	name := func(language string) *string { return &language }
	tests := []struct {
		name    string
		choices []choice
		want    []string
	}{
		{"nothing chosen", nil, []string{"Go", "Go", "", "", "Python"}},
		{"this listing", []choice{{1, this, name("Rust")}}, []string{"Rust", "Go", "", "", "Python"}},
		{"this listing as plain text", []choice{{1, this, name("")}}, []string{"", "Go", "", "", "Python"}},
		{"this output", []choice{{4, this, name("Shell")}}, []string{"Go", "Go", "", "Shell", "Python"}},
		{"all with this label", []choice{{1, all, name("Zig")}}, []string{"Zig", "Zig", "", "", "Python"}},
		{"all plain, but not output", []choice{{3, all, name("Ruby")}}, []string{"Go", "Go", "Ruby", "", "Python"}},
		{"one, then all with the old label", []choice{{1, this, name("C")}, {2, all, name("Zig")}}, []string{"C", "Zig", "", "", "Python"}},
		{"all, then all with the new label", []choice{{1, all, name("Python")}, {5, all, name("Ruby")}}, []string{"Ruby", "Ruby", "", "", "Ruby"}},
		{"a plain choice stays", []choice{{1, this, name("")}, {3, all, name("Ruby")}}, []string{"", "Go", "Ruby", "", "Python"}},
		{"this one automatic again", []choice{{1, this, name("C")}, {1, this, nil}}, []string{"Go", "Go", "", "", "Python"}},
		{"all automatic again", []choice{{1, all, name("Zig")}, {2, all, nil}}, []string{"Go", "Go", "", "", "Python"}},
		{"all as plain text, then automatic", []choice{{1, all, name("")}, {1, all, nil}}, []string{"Go", "Go", "", "", "Python"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := newLibrary(t)
			addCode(t, l)
			for _, c := range test.choices {
				choose(t, l, c.number, c.forAll, c.language)
			}
			if got := labelsOf(t, l, "b"); !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestLanguageMenu(t *testing.T) {
	l := newLibrary(t)
	addCode(t, l)
	rust, plain := "Rust", ""
	choose(t, l, 1, true, &rust)
	choose(t, l, 2, false, &plain)
	tests := []struct {
		name   string
		number int
		label  string
		canAll bool
		own    *string
		all    *string
	}{
		{"corrected with its label", 1, "Rust", true, nil, &rust},
		{"made plain", 2, "", false, &plain, &rust},
		{"not clear", 3, "", true, nil, nil},
		{"output", 4, "", false, nil, nil},
		{"found", 5, "Python", true, nil, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := l.LanguageMenu(t.Context(), "b", store.SectionID("b", 0), test.number)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageMenu{Label: test.label, CanChooseAll: test.canAll, Own: test.own, All: test.all, Languages: highlight.Labels()}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestBadLanguageChoices(t *testing.T) {
	l := newLibrary(t)
	addCode(t, l)
	klingon, rust := "Klingon", "Rust"
	if err := l.ChooseLanguage(t.Context(), "b", store.SectionID("b", 0), 1, false, &klingon); err == nil {
		t.Error("an unknown language was accepted")
	}
	if err := l.ChooseLanguage(t.Context(), "b", store.SectionID("b", 0), 0, false, &rust); err == nil {
		t.Error("a paragraph got a language")
	}
}

// The app has not coloured this book again yet. The other listings must keep what they show.
func TestChooseBeforeTheNewColors(t *testing.T) {
	l := newLibrary(t)
	addOldCode(t, l, "b", goCode, goCode)
	rust := "Rust"
	choose(t, l, 1, false, &rust)
	if got := labelsOf(t, l, "b"); !slices.Equal(got, []string{"Rust", "Ruby"}) {
		t.Errorf("got %q", got)
	}
	recolorAll(t, l)
	if got := labelsOf(t, l, "b"); !slices.Equal(got, []string{"Rust", "Go"}) {
		t.Errorf("after the new colours: %q", got)
	}
}

func TestChoicesSurviveANewConversion(t *testing.T) {
	l := newLibrary(t)
	addCode(t, l)
	zig, rust, ruby := "Zig", "Rust", "Ruby"
	choose(t, l, 1, true, &zig)
	choose(t, l, 3, false, &rust)
	choose(t, l, 5, false, &ruby)

	// The new text has another paragraph at the start, and the last listing is gone.
	content := book.Book{Sections: []book.Section{{Blocks: []book.Block{
		{Kind: book.Text, Text: "New"}, {Kind: book.Text, Text: "Words"},
		{Kind: book.Code, HTML: "<pre>x</pre>", Text: goCode}, {Kind: book.Code, HTML: "<pre>x</pre>", Text: "BidCapture"},
	}}}}
	highlight.Color(&content)
	workDir := t.TempDir()
	for _, folder := range []string{filepath.Join(workDir, "images"), filepath.Join(l.dataDir, "books/b/images")} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.replaceBook(t.Context(), "b", workDir, 6, 7, content); err != nil {
		t.Fatal(err)
	}
	if got := labelsOf(t, l, "b"); !slices.Equal(got, []string{"Zig", "Rust"}) {
		t.Errorf("got %q", got)
	}
	choices, err := l.store.LanguageChoices(t.Context(), "b")
	if err != nil || len(choices.Listings) != 2 || choices.Listings[1].Language != "Ruby" {
		t.Errorf("the choice for the missing listing is gone: %+v, %v", choices, err)
	}
}
