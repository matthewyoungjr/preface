// Package epub converts EPUB 2 and 3 files into the internal book.
package epub

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer"
)

// Version changes when the output of the converter changes, so that old books can be converted again.
const Version = 6

// Progress reports how many files of the reading order are done.
type Progress func(done, total int)

type converter struct {
	archive   *archive
	images    *imageStore
	sections  []book.Section
	places    placeIndex
	links     []target
	noteCount int
}

// Convert reads the EPUB at path and stores its images in imageDir.
// In the HTML, image sources are "images/<name>" and links are "#<section>.<block>" or web addresses.
func Convert(ctx context.Context, path, imageDir string, limits importer.Limits, progress Progress) (result book.Book, err error) {
	files, err := openArchive(path, limits)
	if err != nil {
		return book.Book{}, err
	}
	defer func() { err = errors.Join(err, files.Close()) }()

	if err := checkProtection(files); err != nil {
		return book.Book{}, err
	}
	p, err := readPackage(files)
	if err != nil {
		return book.Book{}, err
	}
	c := &converter{archive: files, images: newImageStore(files, imageDir), places: placeIndex{}}
	if err := c.addSections(ctx, p.spinePages(), progress); err != nil {
		return book.Book{}, err
	}
	return c.finish(p)
}

func (c *converter) addSections(ctx context.Context, pages []spinePage, progress Progress) error {
	for i, page := range pages {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := c.addSection(page); err != nil {
			return fmt.Errorf("convert %q: %w", page.path, err)
		}
		progress(i+1, len(pages))
	}
	if len(c.sections) == 0 {
		return fmt.Errorf("%w: no readable text", importer.ErrDamaged)
	}
	return nil
}

func (c *converter) addSection(page spinePage) error {
	if c.archive.files[page.path] == nil {
		return nil
	}
	body, err := c.readPage(page)
	if err != nil {
		return err
	}
	split, err := splitBlocks(body, &c.noteCount)
	if err != nil || len(split.blocks) == 0 {
		return err
	}
	c.places.addSection(len(c.sections), page.path, split.ids)
	c.sections = append(c.sections, book.Section{Blocks: split.blocks})
	return nil
}

// readPage returns the prepared body of a page. The reading order can also name an image directly.
func (c *converter) readPage(page spinePage) (*html.Node, error) {
	if !page.isImage {
		body, err := c.archive.readHTML(page.path)
		if err != nil {
			return nil, err
		}
		return body, c.prepare(body, page.path)
	}
	name, err := c.images.add(page.path)
	if err != nil {
		return nil, err
	}
	image := newElement(atom.Img)
	showImage(image, name)
	body := newElement(atom.Body)
	body.AppendChild(image)
	return body, nil
}

func (c *converter) finish(p packageFile) (book.Book, error) {
	links, err := readContents(c.archive, p)
	if err != nil {
		return book.Book{}, err
	}
	cover, err := c.storeCover(p)
	if err != nil {
		return book.Book{}, err
	}
	c.resolveLinks()
	contents := contentsFromLinks(links, c.places)
	if len(contents) == 0 {
		contents = contentsFromHeadings(c.sections)
	}
	nameSections(c.sections, contents)
	return book.Book{
		Title:    p.title(),
		Author:   p.author(),
		Language: p.language(),
		Subjects: p.subjects(),
		Cover:    cover,
		Sections: c.sections,
		Contents: contents,
	}, nil
}

func (c *converter) storeCover(p packageFile) (string, error) {
	item, ok := p.cover()
	if !ok || !strings.HasPrefix(item.MediaType, "image/") {
		return "", nil
	}
	file, ok := resolve(p.path, item.Href)
	if !ok {
		return "", nil
	}
	return c.images.add(file.path)
}
