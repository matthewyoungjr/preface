package library

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

func importSmallBook(t *testing.T, l *Library) string {
	t.Helper()
	results, err := l.ImportBooks(t.Context(), []string{smallBook}, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	return results[0].BookID
}

func writeImage(t *testing.T, name string, encode func(*bytes.Buffer, image.Image) error) (path string, content []byte) {
	t.Helper()
	var buffer bytes.Buffer
	if err := encode(&buffer, image.NewGray(image.Rect(0, 0, 40, 60))); err != nil {
		t.Fatal(err)
	}
	return writeFile(t, name, buffer.Bytes()), buffer.Bytes()
}

func writeFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func asPNG(w *bytes.Buffer, m image.Image) error  { return png.Encode(w, m) }
func asJPEG(w *bytes.Buffer, m image.Image) error { return jpeg.Encode(w, m, nil) }

func coverOf(t *testing.T, l *Library, id string) []byte {
	t.Helper()
	path, err := l.CoverFile(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestDetailsSurviveANewConversion(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	id := "old"
	original := filepath.Join(l.dataDir, "books", id, "original.pdf")
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	cover, content := writeImage(t, "new.png", asPNG)
	want := store.Details{Title: "My title", Author: "Me", Series: "Gulls, 2", Language: "fr", Rating: 4, Line: "The sea 🙂 wins."}
	padded := want
	padded.Title, padded.Line = "  My title ", " The sea 🙂 wins. "
	if err := errors.Join(l.SaveDetails(t.Context(), id, padded), l.SetCover(t.Context(), id, cover)); err != nil {
		t.Fatal(err)
	}

	repairAll(t, l)
	info, err := l.BookInfo(t.Context(), id)
	if err != nil || info.Details != want || !info.HasOwnCover || info.CharCount == 0 {
		t.Errorf("info = %+v, error = %v", info, err)
	}
	if !bytes.Equal(coverOf(t, l, id), content) {
		t.Error("the cover changed")
	}
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil || opened.Language != "fr" || opened.Title != "My title" {
		t.Errorf("opened %q in %q, error = %v", opened.Title, opened.Language, err)
	}
	after, err := os.ReadFile(original)
	if err != nil || !bytes.Equal(after, before) {
		t.Errorf("the original file changed, error = %v", err)
	}
}

func TestFinishingShowsOnce(t *testing.T) {
	l := newLibrary(t)
	addOldPDF(t, l, smallPDF)
	other := importSmallBook(t, l)
	take := func(l *Library, id string, want bool) {
		t.Helper()
		if due, err := l.TakeFinishing(t.Context(), id); err != nil || due != want {
			t.Errorf("%s: due = %v, want %v, error = %v", id, due, want, err)
		}
	}
	take(l, "old", true)
	take(l, "old", false)
	if err := l.SetStatus(t.Context(), "old", store.Unread); err != nil {
		t.Fatal(err)
	}
	repairAll(t, l)
	take(l, "old", false)
	take(l, "unknown", false)

	// A restart reads the same file.
	s, err := store.Open(t.Context(), filepath.Join(l.dataDir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	next, err := New(t.Context(), s, l.dataDir, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	take(next, "old", false)
	take(next, other, true)
}

func TestSaveDetailsRefuses(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	if err := l.SaveDetails(t.Context(), id, store.Details{Title: "  "}); !errors.Is(err, ErrNoTitle) {
		t.Errorf("no title: %v", err)
	}
	if err := l.SaveDetails(t.Context(), id, store.Details{Title: "x", Rating: 6}); err == nil {
		t.Error("6 stars must fail")
	}
	if err := l.SaveDetails(t.Context(), "x", store.Details{Title: "x"}); !errors.Is(err, store.ErrNoBook) {
		t.Errorf("unknown book: %v", err)
	}
}

func TestCover(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	original := coverOf(t, l, id)
	files := len(bookFiles(t, l))

	first, _ := writeImage(t, "a.png", asPNG)
	// The name says PNG, but the content counts.
	second, content := writeImage(t, "b.png", asJPEG)
	if err := errors.Join(l.SetCover(t.Context(), id, first), l.SetCover(t.Context(), id, second)); err != nil {
		t.Fatal(err)
	}
	if path, _ := l.CoverFile(t.Context(), id); filepath.Ext(path) != ".jpeg" || !bytes.Equal(coverOf(t, l, id), content) {
		t.Errorf("cover = %s", path)
	}

	bad := map[string]error{
		writeFile(t, "text.png", []byte("no image")):          ErrNoImage,
		writeFile(t, "cut.jpg", content[:len(content)/2]):     ErrNoImage,
		writeFile(t, "big.png", make([]byte, maxCoverSize+1)): ErrCoverTooBig,
		filepath.Join(t.TempDir(), "missing.png"):             os.ErrNotExist,
	}
	for path, want := range bad {
		if err := l.SetCover(t.Context(), id, path); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", filepath.Base(path), err, want)
		}
	}
	if err := l.SetCover(t.Context(), "..", first); !errors.Is(err, store.ErrNoBook) {
		t.Errorf("unknown book: %v", err)
	}
	if !bytes.Equal(coverOf(t, l, id), content) {
		t.Error("a bad image replaced the cover")
	}

	if err := l.RemoveCover(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(coverOf(t, l, id), original) || len(bookFiles(t, l)) != files {
		t.Errorf("the first cover is not back, or files stay: %v", bookFiles(t, l))
	}
}

func TestRemovedBookKeepsItsNewTitle(t *testing.T) {
	l := newLibrary(t)
	id := importSmallBook(t, l)
	opened, err := l.OpenBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	selected := book.Passage{SectionID: opened.Sections[0].ID, EndOffset: 3}
	if _, err := l.AddHighlight(t.Context(), id, selected, "blue", ""); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(l.SaveDetails(t.Context(), id, store.Details{Title: "New", Author: "Me"}), l.RemoveBook(t.Context(), id, false)); err != nil {
		t.Fatal(err)
	}
	notebook, err := l.Notebook(t.Context(), "")
	if err != nil || len(notebook.Entries) != 1 || notebook.Entries[0].Title != "New" || notebook.Entries[0].Author != "Me" {
		t.Errorf("notebook = %+v, error = %v", notebook, err)
	}
}
