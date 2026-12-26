package pdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/klippa-app/go-pdfium/requests"

	"bookreader/internal/book"
	"bookreader/internal/importer"
)

// Version changes when the output of the converter changes, so that old books can be converted again.
const Version = 4

const (
	coverName  = "cover.png"
	coverWidth = 600
	// A4, for a page that gives no usable size.
	defaultWidth, defaultHeight = 595, 842
	progressStep                = 100
)

// Progress reports how many pages are done.
type Progress func(done, total int)

// Convert reads the PDF at path and stores its cover and figures in imageDir.
// In the HTML, image sources are "images/<name>" for a figure and "pages/<number>" for a whole page.
func Convert(ctx context.Context, engine *Engine, path, imageDir string, limits importer.Limits, progress Progress) (result book.Book, err error) {
	file, err := engine.Open(path)
	if err != nil {
		return book.Book{}, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	pages, err := file.readPages(limits.PDFPages)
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
	content, err := file.convertPages(ctx, len(pages), outline, imageDir, progress)
	if err != nil {
		return book.Book{}, err
	}
	sections, contents := content.split(len(pages), outline)
	return book.Book{
		Title:    file.detail("Title"),
		Author:   file.detail("Author"),
		Cover:    coverName,
		Pages:    pages,
		Printed:  content.reason,
		Sections: sections,
		Contents: contents,
	}, nil
}

func (f *File) readPages(limit int) ([]book.PageSize, error) {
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
		pages[i] = f.pageSize(i)
	}
	return pages, nil
}

// content is the converted text, before it is split into sections.
type content struct {
	blocks []book.Block
	// anchors maps a line of the contents to its block.
	anchors map[int]int
	reason  book.PrintedReason
}

// convertPages reads the book twice: once to learn what is normal in it, and once to convert it.
// It keeps one page in memory, and the finished blocks.
func (f *File) convertPages(ctx context.Context, count int, outline []outlineEntry, imageDir string, progress Progress) (content, error) {
	if forbidden, err := f.forbidsCopying(); err != nil || forbidden {
		return pageImages(count, book.CopyForbidden), err
	}
	report := func(done int) {
		if done%progressStep == 0 || done == 2*count {
			progress(done/2, count)
		}
	}
	reader := &pageReader{file: f, fonts: map[string]*font{}}
	known, err := reader.survey(ctx, count, report)
	if err != nil {
		return content{}, err
	}
	if known.textlessShare() > 0.5 {
		return pageImages(count, book.TextMissing), nil
	}
	return reader.convert(ctx, known, outline, imageDir, func(done int) { report(count + done) })
}

func (r *pageReader) convert(ctx context.Context, known *survey, outline []outlineEntry, imageDir string, report func(done int)) (content, error) {
	saved := &pictures{file: r.file, dir: imageDir, symbols: map[string]*picture{}}
	defer saved.release()
	a := &assembler{book: known, content: content{anchors: map[int]int{}}}
	formulas := 0
	for number := 1; number <= len(known.pages); number++ {
		if err := ctx.Err(); err != nil {
			return content{}, err
		}
		p, err := r.read(number)
		if err != nil {
			return content{}, fmt.Errorf("page %d: %w", number, err)
		}
		p.rows = known.withoutFurniture(p)
		c := &pageConverter{page: p, book: known, pictures: saved, titles: titlesOn(outline, number)}
		if err := c.convert(); err != nil {
			return content{}, fmt.Errorf("page %d: %w", number, err)
		}
		a.add(c.drafts, number)
		formulas += c.formulas
		report(number)
	}
	a.flush(len(a.waiting))
	a.finishNotes()
	a.reason = known.printedReason(formulas)
	return a.content, nil
}

func (f *File) forbidsCopying() (bool, error) {
	allowed, err := f.pdfium.FPDF_GetDocPermissions(&requests.FPDF_GetDocPermissions{Document: f.document})
	if err != nil {
		return false, fmt.Errorf("read permissions: %w", err)
	}
	return !allowed.CopyOrExtractText, nil
}

// pageImages is the content of a book without usable text: one block for each page.
func pageImages(count int, reason book.PrintedReason) content {
	c := content{reason: reason}
	for page := 1; page <= count; page++ {
		c.blocks = append(c.blocks, book.Block{Kind: book.Image, Page: page})
	}
	return c
}

func (s *survey) textlessShare() float64 {
	textless := 0
	for _, p := range s.pages {
		if p.textless {
			textless++
		}
	}
	return float64(textless) / float64(len(s.pages))
}

// printedReason tells why a book should open as printed. The limits come from docs/pdf-trial.md.
func (s *survey) printedReason(formulas int) book.PrintedReason {
	switch {
	case s.textlessShare() > 0.1:
		return book.TextMissing
	case s.unknown*1000 > s.characters:
		return book.UnknownSymbols
	case formulas*4 > len(s.pages):
		return book.ManyFormulas
	}
	return ""
}

func (s *survey) withoutFurniture(p *page) []row {
	var kept []row
	for i, r := range p.rows {
		if !s.furniture[p.number-1][i] {
			kept = append(kept, r)
		}
	}
	return kept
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
