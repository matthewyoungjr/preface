package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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
