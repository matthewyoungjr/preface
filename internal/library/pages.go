package library

import (
	"context"
	"path/filepath"
	"slices"
	"sync"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
)

// A large screen shows two pages and prepares four more, so this holds a few page turns.
const keptPageImages = 16

// pageDrawer keeps the PDF that is being read open, with its last page images.
type pageDrawer struct {
	engine *pdf.Engine
	mutex  sync.Mutex
	bookID string
	file   *pdf.File
	images []pageImage
}

type pageImage struct {
	number, width int
	png           []byte
}

// PageImage draws a page of a book as a PNG image. Width is in pixels.
func (l *Library) PageImage(ctx context.Context, bookID string, number, width int) ([]byte, error) {
	source, err := l.store.PageSource(ctx, bookID, number)
	if err != nil {
		return nil, err
	}
	return l.drawer.draw(bookID, filepath.Join(l.dataDir, source), number, width)
}

// PageText returns the words of a section that are on a printed page, with their places.
func (l *Library) PageText(ctx context.Context, sectionID string, number int) ([]pdf.Word, error) {
	bookID, section, err := l.store.LoadSection(ctx, sectionID)
	if err != nil {
		return nil, err
	}
	source, err := l.store.PageSource(ctx, bookID, number)
	if err != nil {
		return nil, err
	}
	return l.drawer.findWords(bookID, filepath.Join(l.dataDir, source), number, section.Blocks)
}

func (d *pageDrawer) findWords(bookID, path string, number int, blocks []book.Block) ([]pdf.Word, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if err := d.open(bookID, path); err != nil {
		return nil, err
	}
	return d.file.FindWords(number, blocks)
}

func (d *pageDrawer) draw(bookID, path string, number, width int) ([]byte, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if err := d.open(bookID, path); err != nil {
		return nil, err
	}
	known := slices.IndexFunc(d.images, func(i pageImage) bool { return i.number == number && i.width == width })
	if known >= 0 {
		return d.images[known].png, nil
	}
	image, err := d.file.DrawPage(number, width)
	if err != nil {
		return nil, err
	}
	if len(d.images) == keptPageImages {
		d.images = slices.Delete(d.images, 0, 1)
	}
	d.images = append(d.images, pageImage{number: number, width: width, png: image})
	return image, nil
}

func (d *pageDrawer) open(bookID, path string) error {
	if d.file != nil && d.bookID == bookID {
		return nil
	}
	if err := d.close(); err != nil {
		return err
	}
	file, err := d.engine.Open(path)
	if err != nil {
		return err
	}
	d.bookID, d.file = bookID, file
	return nil
}

func (d *pageDrawer) close() error {
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.bookID, d.file, d.images = "", nil, nil
	return err
}

// closeUnless frees the memory of the last PDF when another book is opened.
func (d *pageDrawer) closeUnless(bookID string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.bookID == bookID {
		return nil
	}
	return d.close()
}

// release frees the memory of a PDF that is being removed.
func (d *pageDrawer) release(bookID string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.bookID != bookID {
		return nil
	}
	return d.close()
}
