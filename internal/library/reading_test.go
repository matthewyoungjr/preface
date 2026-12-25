package library

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"

	"bookreader/internal/book"
	"bookreader/internal/store"
)

func addReadingBook(t *testing.T, l *Library, id string) {
	t.Helper()
	content := book.Book{
		Title: "Harbour",
		Sections: []book.Section{
			{Title: "One", Blocks: []book.Block{
				{Kind: book.Heading, HTML: "<h1>Één</h1>", Text: "Één"},
				{Kind: book.Note, HTML: "<p>hidden</p>", Text: "hidden", NoteKey: "n1"},
				{Kind: book.Image, HTML: `<p><img alt="src=&#34;images/" src="images/1.png"/></p>`},
				{Kind: book.Text, HTML: "<p>The boats 🙂 came in.</p>", Text: "The boats 🙂 came in."},
			}},
			{Title: "Two", Blocks: []book.Block{{Kind: book.Text, HTML: "<p>The end.</p>", Text: "The end."}}},
		},
		Contents: []book.ContentsEntry{{Title: "Boats", Section: 0, Block: 3}, {Title: "Two", Section: 1, Depth: 1}},
	}
	err := l.store.AddBook(t.Context(), store.NewBook{
		ID: id, SHA256: id, SourceFormat: "epub", AddedAt: time.Now(), Content: content,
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
	if opened.CharCount != 31 || opened.Sections[1] != (OpenedSection{ID: "b-1", Start: 23}) {
		t.Errorf("length %d, sections %+v", opened.CharCount, opened.Sections)
	}
	if opened.Contents[0].Start != 3 || opened.Contents[1].Start != 23 || opened.Contents[1].Depth != 1 {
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
	if want := `<p><img alt="src=&#34;images/" src="/books/b/images/1.png"/></p>`; image.HTML != want {
		t.Errorf("image: got %s", image.HTML)
	}
	if last.Number != 3 || last.Start != 3 {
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
