package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

const smallPDF = "../../testdata/books/small.pdf"

// addOldPDF stores the small PDF as version 1 did: one empty image block for each page.
func addOldPDF(t *testing.T, l *Library, source string) {
	t.Helper()
	folder := filepath.Join(l.dataDir, "books", "old")
	file, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(folder, "images"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{"original.pdf": file, "images/cover.png": []byte("old")} {
		if err := os.WriteFile(filepath.Join(folder, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	image := func(page int) book.Block { return book.Block{Kind: book.Image, Page: page} }
	size := book.PageSize{Width: 400, Height: 600}
	err = l.store.AddBook(t.Context(), store.NewBook{
		ID: "old", SHA256: "old", SourceFormat: "pdf", SourcePath: "books/old/original.pdf", CoverPath: "books/old/images/cover.png",
		Converter: 1, AddedAt: time.Now(),
		Content: book.Book{
			Title: "My title", Pages: []book.PageSize{size, size, size, size, size},
			Sections: []book.Section{{Page: 1, Blocks: []book.Block{image(1), image(2), image(3), image(4), image(5)}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeKeepsThePlace(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	l.SavePosition("old", book.Position{SectionID: "old-0", Block: 2})
	if err := l.UpgradeBooks(t.Context()); err != nil {
		t.Fatal(err)
	}
	opened, err := l.OpenBook(t.Context(), "old")
	if err != nil {
		t.Fatal(err)
	}
	// Page 3 is now inside a paragraph that starts on page 2.
	if want := (book.Position{SectionID: "old-1", Offset: 12, Quote: "One, page 3"}); opened.Position != want {
		t.Errorf("position = %+v, want %+v", opened.Position, want)
	}
	if opened.Title != "My title" || opened.Layout != BookLayout || opened.Notice != "" {
		t.Errorf("opened = %+v", opened)
	}
	cover, err := os.ReadFile(filepath.Join(l.dataDir, "books/old/images/cover.png"))
	if err != nil || string(cover) == "old" {
		t.Errorf("the images are not new: %v", err)
	}
	if left, err := os.ReadDir(l.importingDir()); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

func TestOpenBookUpgradesFirst(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	opened, err := l.OpenBook(t.Context(), "old")
	if err != nil || len(opened.Sections) != 3 {
		t.Errorf("opened = %+v, error = %v", opened, err)
	}
	if _, found, err := l.store.Position(t.Context(), "old"); found || err != nil {
		t.Errorf("a book that was never read has a position: %v", err)
	}
}

func TestFailedUpgradeKeepsTheOldBook(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, "../../testdata/books/locked.pdf")
	l.SavePosition("old", book.Position{SectionID: "old-0", Block: 2})
	if err := l.UpgradeBooks(t.Context()); err != nil {
		t.Fatal(err)
	}
	opened, err := l.OpenBook(t.Context(), "old")
	if err != nil || opened.Position.Block != 2 || opened.CharCount != 5 {
		t.Errorf("opened = %+v, error = %v", opened, err)
	}
	if cover, err := os.ReadFile(filepath.Join(l.dataDir, "books/old/images/cover.png")); err != nil || string(cover) != "old" {
		t.Errorf("cover = %q, %v", cover, err)
	}
}

func TestReplaceUndoesTheImagesWhenTheStoreFails(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	workDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(workDir, "images"), 0o700); err != nil {
		t.Fatal(err)
	}
	// A contents entry without a section cannot be stored.
	broken := book.Book{Sections: []book.Section{{}}, Contents: []book.ContentsEntry{{Section: 4}}}
	if err := l.replaceBook(t.Context(), "old", workDir, 2, broken); err == nil {
		t.Error("the broken book was stored")
	}
	if cover, err := os.ReadFile(filepath.Join(l.dataDir, "books/old/images/cover.png")); err != nil || string(cover) != "old" {
		t.Errorf("cover = %q, %v", cover, err)
	}
}

func TestUpgradeKeepsThePlaceInAnEPUB(t *testing.T) {
	l := newLibrary(t)
	results, err := l.ImportBooks(t.Context(), []string{smallBook}, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	id := results[0].BookID
	before, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	last := before.Sections[len(before.Sections)-1].ID
	l.SavePosition(id, book.Position{SectionID: last, Offset: 3})
	before, err = l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.convertBookOf(t, id); err != nil {
		t.Fatal(err)
	}
	after, err := l.OpenBook(t.Context(), id)
	if err != nil || after.Position != before.Position || after.Position.Offset != 3 {
		t.Errorf("position %+v became %+v, %v", before.Position, after.Position, err)
	}
}

// convertBookOf converts a book again although its version is new.
func (l *Library) convertBookOf(t *testing.T, id string) error {
	t.Helper()
	source, err := l.store.Source(t.Context(), id)
	if err != nil {
		return err
	}
	workDir := t.TempDir()
	content, err := l.convert(t.Context(), "epub", filepath.Join(l.dataDir, source.Path), workDir, func(string, int, int) {})
	if err != nil {
		return err
	}
	return l.replaceBook(t.Context(), id, workDir, source.Converter, content)
}

func TestLayouts(t *testing.T) {
	page := []book.PageSize{{Width: 1, Height: 1}}
	text := []book.Section{{Blocks: []book.Block{{Kind: book.Text, Text: "a"}}}}
	empty := []book.Section{{Blocks: []book.Block{{Kind: book.Image, Page: 1}}}}
	tests := []struct {
		name    string
		content book.Book
		choice  Layout
		want    Layout
		count   int
		notice  string
	}{
		{"epub", book.Book{Sections: text}, "", BookLayout, 1, ""},
		{"pdf", book.Book{Sections: text, Pages: page}, "", BookLayout, 2, ""},
		{"pdf as printed", book.Book{Sections: text, Pages: page}, PrintedLayout, PrintedLayout, 2, ""},
		{"formulas", book.Book{Sections: text, Pages: page, Printed: book.ManyFormulas}, "", PrintedLayout, 2, "formulas"},
		{"formulas, book chosen", book.Book{Sections: text, Pages: page, Printed: book.ManyFormulas}, BookLayout, BookLayout, 2, ""},
		{"partly scanned", book.Book{Sections: text, Pages: page, Printed: book.TextMissing}, "", PrintedLayout, 2, "scanned"},
		{"scan", book.Book{Sections: empty, Pages: page, Printed: book.TextMissing}, "", PrintedLayout, 1, "scanned"},
		{"scan, book chosen", book.Book{Sections: empty, Pages: page, Printed: book.TextMissing}, BookLayout, PrintedLayout, 1, "scanned"},
		{"no copying", book.Book{Sections: empty, Pages: page, Printed: book.CopyForbidden}, "", PrintedLayout, 1, "copying"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := newLibrary(t)
			// A high version stops the conversion, because there is no file.
			err := l.store.AddBook(t.Context(), store.NewBook{ID: "b", SHA256: "b", SourceFormat: "epub", Converter: 99, AddedAt: time.Now(), Content: test.content})
			if err != nil {
				t.Fatal(err)
			}
			if test.choice != "" {
				if err := l.SetLayout(t.Context(), "b", test.choice); err != nil {
					t.Fatal(err)
				}
			}
			opened, err := l.OpenBook(t.Context(), "b")
			if err != nil {
				t.Fatal(err)
			}
			if opened.Layout != test.want || len(opened.Layouts) != test.count {
				t.Errorf("layout %q of %v", opened.Layout, opened.Layouts)
			}
			if wrongText := test.notice != "" && test.notice != "formulas"; opened.CanCopy == wrongText {
				t.Errorf("can copy: %v", opened.CanCopy)
			}
			if (opened.Notice != "") != (test.notice != "") || !strings.Contains(opened.Notice, test.notice) {
				t.Errorf("notice = %q", opened.Notice)
			}
			if again, err := l.OpenBook(t.Context(), "b"); err != nil || again.Notice != "" {
				t.Errorf("the second time: %q, %v", again.Notice, err)
			}
		})
	}
	if err := newLibrary(t).SetLayout(t.Context(), "b", "wide"); err == nil {
		t.Error("an unknown layout was accepted")
	}
}

func TestSettings(t *testing.T) {
	l := newLibrary(t)
	settings, err := l.Settings(t.Context())
	want := store.Settings{Theme: "paper", TextSize: 19, Typeface: "serif", Spacing: "normal", Pages: 2, LongLines: "scroll", ColorCode: true, HideControls: true, ShowMinutesLeft: true,
		LibraryView: "covers", LibrarySort: "lastRead", LibraryDescending: true, HighlightColor: "blue"}
	if err != nil || settings != want {
		t.Errorf("got %+v, %v", settings, err)
	}
	changed := store.Settings{Theme: "system", TextSize: 28, Typeface: "sans", Spacing: "open", Pages: 1, LongLines: "wrap", LineNumbers: true, ReadingRuler: true, OpenLastBook: true,
		LibraryView: "list", LibrarySort: "title", HighlightColor: "rose"}
	if err := l.SaveSettings(t.Context(), changed); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []store.Settings{{}, {Theme: "night", TextSize: 29, Typeface: "sans", Spacing: "open", Pages: 1, LongLines: "wrap"}} {
		if err := l.SaveSettings(t.Context(), bad); err == nil {
			t.Errorf("%+v was saved", bad)
		}
	}
	if settings, err := l.Settings(t.Context()); err != nil || settings != changed {
		t.Errorf("got %+v, %v", settings, err)
	}
}
