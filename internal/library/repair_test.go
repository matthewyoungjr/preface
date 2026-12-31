package library

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/store"
)

func muchSpace(string) (int64, error) { return math.MaxInt64, nil }

// repairAll returns what the repair told on its way.
func repairAll(t *testing.T, l *Library) []Repair {
	t.Helper()
	var told []Repair
	if err := l.RepairPDFs(t.Context(), muchSpace, func(now Repair) { told = append(told, now) }); err != nil {
		t.Fatal(err)
	}
	return told
}

func converterOf(t *testing.T, l *Library, id string) int {
	t.Helper()
	source, err := l.store.Source(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return source.Converter
}

func backups(t *testing.T, l *Library) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(l.dataDir, backupName+"*"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestRepairGoesOnAfterABadBook(t *testing.T) {
	l := newLibrary(t)
	addOldPDFAs(t, l, "good", smallPDF)
	addOldPDFAs(t, l, "locked", "../../testdata/books/locked.pdf")
	addOldPDFAs(t, l, "missing", smallPDF)
	if err := os.Remove(filepath.Join(l.dataDir, "books/missing/original.pdf")); err != nil {
		t.Fatal(err)
	}
	told := repairAll(t, l)
	want := []Repair{{Current: 1, Total: 3}, {Current: 1, Total: 3}, {Current: 2, Total: 3}, {Current: 3, Total: 3}, {}}
	if !slices.Equal(told, want) {
		t.Errorf("told %+v", told)
	}
	for id, version := range map[string]int{"good": pdf.Version, "locked": 1, "missing": 1} {
		if got := converterOf(t, l, id); got != version {
			t.Errorf("%s has converter %d, want %d", id, got, version)
		}
		if opened := openTestBook(t, l, id); opened.CharCount == 0 {
			t.Errorf("%s has no text", id)
		}
	}
	if again := repairAll(t, l); len(again) != 0 {
		t.Errorf("the second repair told %+v", again)
	}
}

func TestRepairLeavesEPUBsAlone(t *testing.T) {
	l := newLibrary(t)
	err := l.store.AddBook(t.Context(), store.NewBook{ID: "e", SHA256: "e", SourceFormat: "epub", Converter: 1, AddedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if told := repairAll(t, l); len(told) != 0 || converterOf(t, l, "e") != 1 || len(backups(t, l)) != 0 {
		t.Errorf("told %+v", told)
	}
}

func TestRepairContinuesAfterAStop(t *testing.T) {
	l := newLibrary(t)
	for _, id := range []string{"a", "b", "c"} {
		addOldPDFAs(t, l, id, smallPDF)
	}
	ctx, stop := context.WithCancel(t.Context())
	err := l.RepairPDFs(ctx, muchSpace, func(now Repair) {
		if now.Current == 2 {
			stop()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
	before := backups(t, l)

	next, err := New(t.Context(), l.store, l.dataDir, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if told := repairAll(t, next); told[0].Total != 2 {
		t.Errorf("the next start told %+v", told)
	}
	for _, id := range []string{"a", "b", "c"} {
		if got := converterOf(t, next, id); got != pdf.Version {
			t.Errorf("%s has converter %d", id, got)
		}
	}
	if after := backups(t, next); len(before) != 1 || !slices.Equal(after, before) {
		t.Errorf("backups %v became %v", before, after)
	}
}

func TestRepairBackup(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	// A start that ended during the backup leaves this.
	if err := os.MkdirAll(filepath.Join(l.dataDir, backupName+".unfinished", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	repairAll(t, l)
	found := backups(t, l)
	if len(found) != 1 || strings.HasSuffix(found[0], ".unfinished") {
		t.Fatalf("backups %v", found)
	}
	if cover, err := os.ReadFile(filepath.Join(found[0], "books/old/images/cover.png")); err != nil || string(cover) != "old" {
		t.Errorf("cover = %q, %v", cover, err)
	}
	// The backup opens as a library with the old text.
	s, err := store.Open(t.Context(), filepath.Join(found[0], "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	source, err := s.Source(t.Context(), "old")
	text, err2 := s.LoadText(t.Context(), "old")
	if err := errors.Join(err, err2); err != nil || source.Converter != 1 || len(text.Sections) != 1 {
		t.Errorf("source %+v, %d sections, %v", source, len(text.Sections), err)
	}
}

func TestNoRepairWithoutABackup(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	noSpace := func(string) (int64, error) { return 1000, nil }
	if err := l.RepairPDFs(t.Context(), noSpace, func(Repair) {}); err == nil {
		t.Error("want an error")
	}
	if now := l.Repair(); !strings.Contains(now.Problem, "MB of free disk space") || now.Total != 0 {
		t.Errorf("now %+v", now)
	}
	if converterOf(t, l, "old") != 1 || len(backups(t, l)) != 0 {
		t.Error("the repair changed something")
	}
	repairAll(t, l)
	if converterOf(t, l, "old") != pdf.Version || l.Repair() != (Repair{}) {
		t.Error("the next start did not repair the book")
	}
}

func TestRepairWaitsForAnOpenBook(t *testing.T) {
	l := newLibrary(t)
	addOldPDFAs(t, l, "open", smallPDF)
	addOldPDFAs(t, l, "other", smallPDF)
	openTestBook(t, l, "open")
	isWaiting := make(chan struct{})
	done := make(chan error)
	go func() {
		done <- l.RepairPDFs(t.Context(), muchSpace, func(now Repair) {
			if now.Current == 2 {
				close(isWaiting)
			}
		})
	}()
	<-isWaiting
	if converterOf(t, l, "other") != pdf.Version || converterOf(t, l, "open") != 1 {
		t.Error("the repair must do the closed book first")
	}
	l.CloseBook("other")
	select {
	case err := <-done:
		t.Fatalf("the repair did not wait: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	l.CloseBook("open")
	if err := <-done; err != nil || converterOf(t, l, "open") != pdf.Version {
		t.Errorf("after the book closed: %v", err)
	}
}

func TestRepairKeepsABookThatOpensMeanwhile(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	l.open.set("old")
	if err := l.convertAgain(t.Context(), "old"); !errors.Is(err, errBookOpen) || converterOf(t, l, "old") != 1 {
		t.Errorf("error = %v", err)
	}
}

func TestLostHighlights(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	for _, passage := range []book.Passage{
		{SectionID: "b-0", StartBlock: 3, StartOffset: 4, EndBlock: 3, EndOffset: 11},
		{SectionID: "b-1", EndOffset: 8},
	} {
		if _, err := l.AddHighlight(t.Context(), "b", passage, "blue", "my note"); err != nil {
			t.Fatal(err)
		}
	}
	next := store.NewContent{BookID: "b", Converter: 100, Content: book.Book{Sections: []book.Section{
		{ID: "b-0", Blocks: []book.Block{{Kind: book.Text, Text: "New. The boats 🙂 came in."}}},
	}}}
	if err := l.movePlaces(t.Context(), &next); err != nil {
		t.Fatal(err)
	}
	if err := l.store.ReplaceContent(t.Context(), next, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	lost, err := l.LostHighlights(t.Context())
	if err != nil || len(lost) != 1 || lost[0].Quote != "The end." || lost[0].Title != "Harbour" {
		t.Errorf("lost %+v, %v", lost, err)
	}
	if err := l.ForgetLost(t.Context()); err != nil {
		t.Fatal(err)
	}
	if lost, err := l.LostHighlights(t.Context()); err != nil || len(lost) != 0 {
		t.Errorf("still in the list: %+v, %v", lost, err)
	}
	opened := openTestBook(t, l, "b")
	if len(opened.Highlights) != 2 || opened.Highlights[0].StartOffset != 9 || !opened.Highlights[1].Missing || opened.Highlights[1].Note != "my note" {
		t.Errorf("highlights %+v", opened.Highlights)
	}
}

// The app can stop at any step of the swap.
func TestImagesAfterAStopInTheSwap(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"before the new images", map[string]string{"old-images-1": "old"}, "old"},
		{"before the new text", map[string]string{"old-images-1": "old", "images": "new"}, "old"},
		{"after the new text", map[string]string{"old-images-0": "older", "images": "new"}, "new"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := newLibrary(t)
			addOldPDF(t, l, smallPDF)
			folder := filepath.Join(l.dataDir, "books", "old")
			if err := os.RemoveAll(filepath.Join(folder, "images")); err != nil {
				t.Fatal(err)
			}
			for name, content := range test.files {
				if err := os.Mkdir(filepath.Join(folder, name), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(folder, name, "cover.png"), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := New(t.Context(), l.store, l.dataDir, cacheDir); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(filepath.Join(folder, "images", "cover.png")); err != nil || string(got) != test.want {
				t.Errorf("images are %q, want %q, %v", got, test.want, err)
			}
			if left, _ := filepath.Glob(filepath.Join(folder, oldImages+"*")); len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}
