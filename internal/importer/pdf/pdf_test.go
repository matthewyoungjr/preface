package pdf

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"bookreader/internal/book"
	"bookreader/internal/importer"
)

const books = "../../../testdata/books/"

// One engine for all tests, because the first start takes a second.
var engine *Engine

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pdfium")
	if err != nil {
		panic(err)
	}
	engine = NewEngine(dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func ignoreProgress(int, int) {}

func TestConvert(t *testing.T) {
	images := t.TempDir()
	var steps [][2]int
	got, err := Convert(t.Context(), engine, books+"small.pdf", images, importer.DefaultLimits, func(done, total int) {
		steps = append(steps, [2]int{done, total})
	})
	if err != nil {
		t.Fatal(err)
	}
	tall, wide := book.PageSize{Width: 400, Height: 600}, book.PageSize{Width: 600, Height: 400}
	page := func(number int) book.Block { return book.Block{Kind: book.Image, Page: number} }
	want := book.Book{
		Title:  "Small PDF",
		Author: "Test Author",
		Cover:  "cover.png",
		Pages:  []book.PageSize{tall, tall, tall, wide, tall},
		Sections: []book.Section{
			{Blocks: []book.Block{page(1)}},
			{Title: "Chapter One", Blocks: []book.Block{page(2), page(3), page(4)}},
			{Title: "Chapter Two", Blocks: []book.Block{page(5)}},
		},
		Contents: []book.ContentsEntry{
			{Title: "Chapter One", Section: 1},
			{Title: "A wide page", Depth: 1, Section: 1, Block: 2},
			{Title: "Chapter Two", Section: 2},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if !reflect.DeepEqual(steps, [][2]int{{5, 5}}) {
		t.Errorf("progress = %v", steps)
	}
	if _, err := os.Stat(filepath.Join(images, "cover.png")); err != nil {
		t.Error(err)
	}
}

func TestSplitPages(t *testing.T) {
	tests := []struct {
		name    string
		outline []outlineEntry
		titles  []string
		lengths []int
	}{
		{"no outline", nil, []string{""}, []int{6}},
		{"starts on the first page", []outlineEntry{{"A", 0, 1}, {"B", 0, 4}}, []string{"A", "B"}, []int{3, 3}},
		{"two entries on one page", []outlineEntry{{"A", 0, 3}, {"B", 0, 3}}, []string{"", "A"}, []int{2, 4}},
		{"wrong order", []outlineEntry{{"B", 0, 5}, {"A", 0, 2}}, []string{"", "A", "B"}, []int{1, 3, 2}},
		{"no entry at depth 0", []outlineEntry{{"A", 1, 1}, {"a", 2, 2}, {"B", 1, 6}}, []string{"A", "B"}, []int{5, 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sections, contents := splitPages(6, test.outline)
			var titles []string
			var lengths []int
			for _, section := range sections {
				titles, lengths = append(titles, section.Title), append(lengths, len(section.Blocks))
			}
			if !reflect.DeepEqual(titles, test.titles) || !reflect.DeepEqual(lengths, test.lengths) {
				t.Errorf("got %q %v, want %q %v", titles, lengths, test.titles, test.lengths)
			}
			for i, entry := range contents {
				if page := sections[entry.Section].Blocks[entry.Block].Page; page != test.outline[i].page {
					t.Errorf("%q leads to page %d, want %d", entry.Title, page, test.outline[i].page)
				}
			}
		})
	}
}

func TestBadFiles(t *testing.T) {
	small, err := os.ReadFile(books + "small.pdf")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, content []byte) string {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tests := []struct {
		name, path string
		want       error
	}{
		{"empty", write("a.pdf", nil), importer.ErrDamaged},
		{"header only", write("a.pdf", []byte("%PDF-1.7")), importer.ErrDamaged},
		{"cut off", write("a.pdf", small[:300]), importer.ErrDamaged},
		{"password", books + "locked.pdf", importer.ErrPassword},
		{"missing", "missing.pdf", os.ErrNotExist},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Convert(t.Context(), engine, test.path, t.TempDir(), importer.DefaultLimits, ignoreProgress)
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestLoopInOutlineEnds(t *testing.T) {
	got, err := Convert(t.Context(), engine, books+"outline-loop.pdf", t.TempDir(), importer.DefaultLimits, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Contents) == 0 || len(got.Contents) > maxOutlineItems {
		t.Errorf("contents have %d entries", len(got.Contents))
	}
}

func TestPageLimitAndStop(t *testing.T) {
	limits := importer.DefaultLimits
	limits.PDFPages = 4
	if _, err := Convert(t.Context(), engine, books+"small.pdf", t.TempDir(), limits, ignoreProgress); !errors.Is(err, importer.ErrTooLarge) {
		t.Errorf("page limit: %v", err)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Convert(stopped, engine, books+"small.pdf", t.TempDir(), importer.DefaultLimits, ignoreProgress); !errors.Is(err, context.Canceled) {
		t.Errorf("stop: %v", err)
	}
}

func TestDrawPage(t *testing.T) {
	file, err := engine.Open(books + "small.pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	tests := []struct{ number, width, wantWidth, wantHeight int }{
		{1, 200, 200, 300},
		{4, 300, 300, 200},
		{1, 1_000_000, maxImageWidth, 6144},
		{1, -5, 1, 2},
	}
	for _, test := range tests {
		image, err := file.DrawPage(test.number, test.width)
		if err != nil {
			t.Fatal(err)
		}
		size, err := png.DecodeConfig(bytes.NewReader(image))
		if err != nil || size.Width != test.wantWidth || size.Height != test.wantHeight {
			t.Errorf("page %d at %d: got %dx%d, error %v", test.number, test.width, size.Width, size.Height, err)
		}
	}
	for _, number := range []int{0, 6} {
		if _, err := file.DrawPage(number, 100); err == nil {
			t.Errorf("page %d does not exist, but it was drawn", number)
		}
	}
}
