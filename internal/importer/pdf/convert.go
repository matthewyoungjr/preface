package pdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/klippa-app/go-pdfium/requests"

	"bookreader/internal/book"
	"bookreader/internal/importer"
)

// Version changes when the output of the converter changes, so that old books can be converted again.
const Version = 1

const (
	coverName  = "cover.png"
	coverWidth = 600
	// A4, for a page that gives no usable size.
	defaultWidth, defaultHeight = 595, 842
	progressStep                = 100
)

// Progress reports how many pages are done.
type Progress func(done, total int)

// Convert reads the PDF at path and stores its cover in imageDir. The book has one block for each page
// and no text yet, so it can only be shown as printed.
func Convert(ctx context.Context, engine *Engine, path, imageDir string, limits importer.Limits, progress Progress) (result book.Book, err error) {
	file, err := engine.Open(path)
	if err != nil {
		return book.Book{}, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	pages, err := file.readPages(ctx, limits.PDFPages, progress)
	if err != nil {
		return book.Book{}, err
	}
	outline, err := file.readOutline(len(pages))
	if err != nil {
		return book.Book{}, err
	}
	if err := file.saveCover(filepath.Join(imageDir, coverName)); err != nil {
		return book.Book{}, err
	}
	sections, contents := splitPages(len(pages), outline)
	return book.Book{
		Title:    file.detail("Title"),
		Author:   file.detail("Author"),
		Cover:    coverName,
		Pages:    pages,
		Sections: sections,
		Contents: contents,
	}, nil
}

func (f *File) readPages(ctx context.Context, limit int, progress Progress) ([]book.PageSize, error) {
	count, err := f.pdfium.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: f.document})
	switch {
	case err != nil:
		return nil, fmt.Errorf("count pages: %w", err)
	case count.PageCount <= 0:
		return nil, fmt.Errorf("%w: no pages", importer.ErrDamaged)
	case count.PageCount > limit:
		return nil, importer.ErrTooLarge
	}
	pages := make([]book.PageSize, count.PageCount)
	for i := range pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pages[i] = f.pageSize(i)
		if done := i + 1; done%progressStep == 0 || done == len(pages) {
			progress(done, len(pages))
		}
	}
	return pages, nil
}

// pageSize never fails: one broken page must not stop the import of a book.
func (f *File) pageSize(index int) book.PageSize {
	page, err := f.pdfium.FPDF_GetPageSizeByIndexF(&requests.FPDF_GetPageSizeByIndexF{Document: f.document, Index: index})
	if err != nil || page.Size.Width < 1 || page.Size.Height < 1 {
		return book.PageSize{Width: defaultWidth, Height: defaultHeight}
	}
	return book.PageSize{Width: float64(page.Size.Width), Height: float64(page.Size.Height)}
}

// detail returns one field of the file's own description, or nothing.
func (f *File) detail(name string) string {
	field, err := f.pdfium.FPDF_GetMetaText(&requests.FPDF_GetMetaText{Document: f.document, Tag: name})
	if err != nil {
		return ""
	}
	return cleanLine(field.Value)
}

func (f *File) saveCover(path string) error {
	cover, err := f.DrawPage(1, coverWidth)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, cover, 0o600); err != nil {
		return fmt.Errorf("save cover: %w", err)
	}
	return nil
}

// splitPages starts a section at each top-level entry of the outline. Pages before the first entry are a section too.
func splitPages(count int, outline []outlineEntry) ([]book.Section, []book.ContentsEntry) {
	titles := map[int]string{1: ""}
	for _, entry := range topLevel(outline) {
		if titles[entry.page] == "" {
			titles[entry.page] = entry.title
		}
	}
	var sections []book.Section
	places := make([]book.ContentsEntry, count+1)
	for page := 1; page <= count; page++ {
		if title, starts := titles[page]; starts {
			sections = append(sections, book.Section{Title: title})
		}
		last := &sections[len(sections)-1]
		places[page] = book.ContentsEntry{Section: len(sections) - 1, Block: len(last.Blocks)}
		last.Blocks = append(last.Blocks, book.Block{Kind: book.Image, Page: page})
	}
	var contents []book.ContentsEntry
	for _, entry := range outline {
		place := places[entry.page]
		place.Title, place.Depth = entry.title, entry.depth
		contents = append(contents, place)
	}
	return sections, contents
}

func topLevel(outline []outlineEntry) []outlineEntry {
	if len(outline) == 0 {
		return nil
	}
	top := slices.MinFunc(outline, func(a, b outlineEntry) int { return a.depth - b.depth }).depth
	return slices.DeleteFunc(slices.Clone(outline), func(e outlineEntry) bool { return e.depth != top })
}
