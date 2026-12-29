package library

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/matthewyoungjr/quire/internal/book"
	"github.com/matthewyoungjr/quire/internal/store"
)

func addReadingBook(t *testing.T, l *Library, id string) {
	t.Helper()
	content := book.Book{
		Title: "Harbour",
		Sections: []book.Section{
			{Title: "One", Blocks: []book.Block{
				{Kind: book.Heading, HTML: "<h1>Één</h1>", Text: "Één"},
				{Kind: book.Note, HTML: "<p>hidden</p>", Text: "hidden", NoteKey: "n1"},
				{Kind: book.Image, HTML: `<p><img alt="src=&#34;images/" src="images/1.png"/><img src="pages/7"/></p>`},
				{Kind: book.Text, HTML: "<p>The boats 🙂 came in.</p>", Text: "The boats 🙂 came in."},
			}},
			{Title: "Two", Blocks: []book.Block{{Kind: book.Text, HTML: "<p>The end.</p>", Text: "The end."}}},
		},
		Contents: []book.ContentsEntry{{Title: "Boats", Section: 0, Block: 3}, {Title: "Two", Section: 1, Depth: 1}},
	}
	err := l.store.AddBook(t.Context(), store.NewBook{
		ID: id, SHA256: id, SourceFormat: "epub", Converter: 99, AddedAt: time.Now(), Content: content,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpenBook(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	opened, err := l.OpenBook(t.Context(), "b")
	if err != nil {
		t.Fatal(err)
	}
	if opened.CharCount != 32 || opened.Sections[1] != (OpenedSection{ID: "b-1", Start: 24}) {
		t.Errorf("length %d, sections %+v", opened.CharCount, opened.Sections)
	}
	if opened.Contents[0].Start != 4 || opened.Contents[1].Start != 24 || opened.Contents[1].Depth != 1 {
		t.Errorf("contents %+v", opened.Contents)
	}
	if want := (book.Position{SectionID: "b-0", Quote: "Één"}); opened.Position != want {
		t.Errorf("a new book opens at %+v, want %+v", opened.Position, want)
	}
	if _, err := l.OpenBook(t.Context(), "unknown"); !errors.Is(err, store.ErrNoBook) {
		t.Errorf("unknown book: %v", err)
	}
}

func TestGetSection(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	content, err := l.GetSection(t.Context(), "b-0")
	if err != nil {
		t.Fatal(err)
	}
	if len(content.Blocks) != 3 {
		t.Fatalf("got %+v, want 3 blocks without the note", content.Blocks)
	}
	image, last := content.Blocks[1], content.Blocks[2]
	if want := `<p><img alt="src=&#34;images/" src="/books/b/images/1.png"/><img src="/books/b/pages/7?width=1200"/></p>`; image.HTML != want {
		t.Errorf("image: got %s", image.HTML)
	}
	if last.Number != 3 || last.Start != 4 {
		t.Errorf("the note must keep its number and have no length: %+v", last)
	}
	if _, err := l.GetSection(t.Context(), "unknown"); !errors.Is(err, store.ErrNoSection) {
		t.Errorf("unknown section: %v", err)
	}
}

func TestSavePosition(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	addReadingBook(t, l, "other")

	l.SavePosition("b", book.Position{SectionID: "b-1"})
	l.SavePosition("b", book.Position{SectionID: "b-0", Block: 3, Offset: 10})
	opened, err := l.OpenBook(t.Context(), "b")
	if err != nil {
		t.Fatal(err)
	}
	if want := (book.Position{SectionID: "b-0", Block: 3, Offset: 10, Quote: "🙂 came in."}); opened.Position != want {
		t.Errorf("got %+v, want %+v", opened.Position, want)
	}
	books, err := l.ListBooks(t.Context())
	if err != nil || !books[0].Started || books[0].ID != "b" {
		t.Errorf("the read book must come first: %+v, %v", books, err)
	}

	l.SavePosition("b", book.Position{SectionID: "other-0"})
	if err := l.SavePending(t.Context()); !errors.Is(err, store.ErrNoSection) {
		t.Errorf("section of another book: %v", err)
	}
	if err := l.SavePending(t.Context()); err != nil {
		t.Errorf("nothing is waiting: %v", err)
	}
}

func TestSavePositionWritesAfterTheDelay(t *testing.T) {
	l := newLibrary(t)
	addReadingBook(t, l, "b")
	l.SavePosition("b", book.Position{SectionID: "b-1", Offset: 4})
	if _, found, err := l.store.Position(t.Context(), "b"); found || err != nil {
		t.Errorf("saved too early: %v, %v", found, err)
	}
	time.Sleep(saveDelay + 300*time.Millisecond)
	if p, found, err := l.store.Position(t.Context(), "b"); !found || err != nil || p.Quote != "end." {
		t.Errorf("got %+v, %v, %v", p, found, err)
	}
}

func TestImagesStayInTheBooksFolder(t *testing.T) {
	images := newLibrary(t).Images()
	for _, path := range []string{"../library.db", "b/images/../../../library.db", "/etc/hosts"} {
		if _, err := fs.ReadFile(images, path); err == nil || !strings.Contains(err.Error(), "invalid") {
			t.Errorf("%s: got %v, want an invalid path", path, err)
		}
	}
}

// addPDF returns the id of a PDF without text. It has 5 pages, and its second section holds pages 2 to 4.
func addPDF(t *testing.T, l *Library) string {
	t.Helper()
	results, err := l.ImportBooks(t.Context(), []string{"../../testdata/books/no-copy.pdf"}, ignoreProgress)
	if err != nil || results[0].Status != Added {
		t.Fatalf("results = %+v, error = %v", results, err)
	}
	return results[0].BookID
}

func TestOpenPDF(t *testing.T) {
	l := newLibrary(t)
	id := addPDF(t, l)
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(opened.Pages) != 5 || opened.CharCount != 5 || opened.Contents[1].Start != 3 {
		t.Errorf("opened = %+v", opened)
	}
	if second := opened.Sections[1]; second.FirstPage != 2 || second.LastPage != 4 || opened.Sections[2].LastPage != 5 {
		t.Errorf("sections = %+v", opened.Sections)
	}
	section, err := l.GetSection(t.Context(), opened.Sections[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	want := PageBlock{Number: 2, Kind: book.Image, Start: 2, Page: 4, PageStarts: []int{}}
	if len(section.Blocks) != 3 || !reflect.DeepEqual(section.Blocks[2], want) {
		t.Errorf("blocks = %+v", section.Blocks)
	}
}

func TestSavePositionInPDF(t *testing.T) {
	l := newLibrary(t)
	id := addPDF(t, l)
	place := book.Position{SectionID: id + "-1", Block: 1}
	l.SavePosition(id, place)
	books, err := l.ListBooks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if books[0].Percent != 40 || books[0].Chapter != "Chapter One" || books[0].Cover == "" {
		t.Errorf("book = %+v", books[0])
	}
	if opened, err := l.OpenBook(t.Context(), id); err != nil || opened.Position != place {
		t.Errorf("position = %+v, error = %v", opened.Position, err)
	}
}

func TestRemoveBookClosesItsPDF(t *testing.T) {
	l := newLibrary(t)
	id := addPDF(t, l)
	if _, err := l.PageImage(t.Context(), id, 4, 100); err != nil {
		t.Fatal(err)
	}
	if err := l.RemoveBook(t.Context(), id, false); err != nil {
		t.Fatal(err)
	}
	if l.drawer.file != nil {
		t.Error("the file is still open")
	}
	if _, err := l.PageImage(t.Context(), id, 4, 100); !errors.Is(err, store.ErrNoPage) {
		t.Errorf("page of a removed book: %v", err)
	}
}

func TestDrawerTakesTwoPagesAtOnce(t *testing.T) {
	l := newLibrary(t)
	blocks := []book.Block{{Kind: book.Text, Text: "One, page 2", Page: 2}, {Kind: book.Text, Text: "One, page 3", Page: 3}}
	var pages sync.WaitGroup
	for _, number := range []int{2, 3} {
		pages.Go(func() {
			if image, err := l.drawer.draw("b", smallPDF, number, 200); err != nil || len(image) == 0 {
				t.Errorf("draw page %d: %d bytes, %v", number, len(image), err)
			}
		})
		pages.Go(func() {
			if words, err := l.drawer.findWords("b", smallPDF, number, blocks); err != nil || len(words) == 0 {
				t.Errorf("find words on page %d: %v, %v", number, words, err)
			}
		})
	}
	pages.Wait()
	if len(l.drawer.images) != 2 {
		t.Errorf("%d images, want one for each page", len(l.drawer.images))
	}
}

func TestDrawerKeepsFewImages(t *testing.T) {
	l := newLibrary(t)
	for width := range keptPageImages + 5 {
		if _, err := l.drawer.draw("b", "../../testdata/books/no-copy.pdf", 1, width+1); err != nil {
			t.Fatal(err)
		}
	}
	if len(l.drawer.images) != keptPageImages || l.drawer.images[0].width != 6 {
		t.Errorf("%d images, the oldest has width %d", len(l.drawer.images), l.drawer.images[0].width)
	}
	if err := l.drawer.closeUnless("other"); err != nil || l.drawer.file != nil {
		t.Errorf("another book opened: %v", err)
	}
}
