package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/enums"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
	"github.com/klippa-app/go-pdfium/webassembly"
)

// rect uses points, with y growing down the page.
type rect struct{ x0, y0, x1, y1 float64 }

func (r rect) width() float64  { return r.x1 - r.x0 }
func (r rect) height() float64 { return r.y1 - r.y0 }

func (r rect) union(o rect) rect {
	return rect{min(r.x0, o.x0), min(r.y0, o.y0), max(r.x1, o.x1), max(r.y1, o.y1)}
}

func (r rect) grow(by float64) rect { return rect{r.x0 - by, r.y0 - by, r.x1 + by, r.y1 + by} }

func (r rect) overlaps(o rect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

func (r rect) containsCentre(o rect) bool {
	x, y := (o.x0+o.x1)/2, (o.y0+o.y1)/2
	return x > r.x0 && x < r.x1 && y > r.y0 && y < r.y1
}

type glyph struct {
	text                string
	box                 rect
	x, baseline         float64
	size                float64
	font                string
	fixed, italic, bold bool
	// broken is true when the file does not say which character this is.
	broken bool
}

type page struct {
	number int
	box    rect
	// left and top are the corner of the visible page. A cropped page does not start at zero.
	left, top float64
	glyphs    []glyph
	images    []rect
	forms     []rect
	paths     []rect
	regions   []rect
	rows      []row
	// repaired counts the symbols that repairSymbol corrected.
	repaired int
}

type outlineEntry struct {
	title string
	depth int
	page  int
}

type pdfReader struct {
	pool     pdfium.Pool
	instance pdfium.Pdfium
}

func newPDFReader() (*pdfReader, error) {
	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		return nil, fmt.Errorf("start pdfium: %w", err)
	}
	instance, err := pool.GetInstance(time.Minute)
	if err != nil {
		return nil, fmt.Errorf("get pdfium instance: %w", err)
	}
	return &pdfReader{pool: pool, instance: instance}, nil
}

func (r *pdfReader) close() error { return r.pool.Close() }

type document struct {
	pdf pdfium.Pdfium
	ref references.FPDF_DOCUMENT
}

func (r *pdfReader) open(path string) (*document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	opened, err := r.instance.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return nil, fmt.Errorf("open document: %w", err)
	}
	return &document{pdf: r.instance, ref: opened.Document}, nil
}

func (d *document) close() error {
	_, err := d.pdf.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: d.ref})
	return err
}

func (d *document) readPages() ([]*page, error) {
	count, err := d.pdf.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: d.ref})
	if err != nil {
		return nil, err
	}
	pages := make([]*page, count.PageCount)
	for i := range pages {
		if pages[i], err = d.readPage(i); err != nil {
			return nil, fmt.Errorf("read page %d: %w", i+1, err)
		}
	}
	return pages, nil
}

func (d *document) readPage(index int) (*page, error) {
	loaded, err := d.pdf.FPDF_LoadPage(&requests.FPDF_LoadPage{Document: d.ref, Index: index})
	if err != nil {
		return nil, err
	}
	defer d.pdf.FPDF_ClosePage(&requests.FPDF_ClosePage{Page: loaded.Page})

	ref := requests.Page{ByReference: &loaded.Page}
	bounds, err := d.pdf.FPDF_GetPageBoundingBox(&requests.FPDF_GetPageBoundingBox{Page: ref})
	if err != nil {
		return nil, err
	}
	visible := bounds.Rect
	p := &page{
		number: index + 1,
		box:    rect{x1: float64(visible.Right - visible.Left), y1: float64(visible.Top - visible.Bottom)},
		left:   float64(visible.Left),
		top:    float64(visible.Top),
	}
	if err := d.readGlyphs(p, loaded.Page); err != nil {
		return nil, err
	}
	return p, d.readObjects(p, ref)
}

func (d *document) readGlyphs(p *page, ref references.FPDF_PAGE) error {
	text, err := d.pdf.FPDFText_LoadPage(&requests.FPDFText_LoadPage{Page: requests.Page{ByReference: &ref}})
	if err != nil {
		return err
	}
	defer d.pdf.FPDFText_ClosePage(&requests.FPDFText_ClosePage{TextPage: text.TextPage})

	structured, err := d.pdf.GetPageTextStructured(&requests.GetPageTextStructured{
		Page: requests.Page{ByReference: &ref}, Mode: requests.GetPageTextStructuredModeChars, CollectFontInformation: true,
	})
	if err != nil {
		return err
	}
	for i, char := range structured.Chars {
		g, err := d.readGlyph(text.TextPage, i, char, p)
		if err != nil {
			return err
		}
		if fixed, ok := repairSymbol(g.font, g.text); ok && g.broken {
			g.text, g.broken = fixed, false
			p.repaired++
		}
		p.glyphs = append(p.glyphs, g)
	}
	p.glyphs = joinNegations(p.glyphs)
	return nil
}

// readGlyph changes the origin from the bottom of the paper to the top of the visible page.
func (d *document) readGlyph(text references.FPDF_TEXTPAGE, index int, char *responses.GetPageTextStructuredChar, p *page) (glyph, error) {
	origin, err := d.pdf.FPDFText_GetCharOrigin(&requests.FPDFText_GetCharOrigin{TextPage: text, Index: index})
	if err != nil {
		return glyph{}, err
	}
	mapError, err := d.pdf.FPDFText_HasUnicodeMapError(&requests.FPDFText_HasUnicodeMapError{TextPage: text, Index: index})
	if err != nil {
		return glyph{}, err
	}
	const fixedPitch, italic, forceBold = 1, 1 << 6, 1 << 18
	font, position := char.FontInformation, char.PointPosition
	return glyph{
		text:     ligatures.Replace(char.Text),
		box:      rect{position.Left - p.left, p.top - position.Top, position.Right - p.left, p.top - position.Bottom},
		x:        origin.X - p.left,
		baseline: p.top - origin.Y,
		size:     font.RenderedSize,
		font:     font.Name,
		fixed:    font.Flags&fixedPitch != 0 || fixedName.MatchString(font.Name),
		italic:   font.Flags&italic != 0,
		bold:     font.Flags&forceBold != 0 || boldName.MatchString(font.Name),
		broken:   mapError.HasUnicodeMapError || countPrivate(char.Text) > 0 || strings.Contains(char.Text, "\uFFFD"),
	}, nil
}

var (
	fixedName = regexp.MustCompile(`(?i)mono|courier|consol|cmtt|lmtt|typewriter|menlo|hack-`)
	boldName  = regexp.MustCompile(`(?i)bold|cmbx|-medi|black|demi`)
	ligatures = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "\u00ad", "\x02", "\ufffe", "\x02")
)

func (d *document) readObjects(p *page, ref requests.Page) error {
	count, err := d.pdf.FPDFPage_CountObjects(&requests.FPDFPage_CountObjects{Page: ref})
	if err != nil {
		return err
	}
	for i := range count.Count {
		object, err := d.pdf.FPDFPage_GetObject(&requests.FPDFPage_GetObject{Page: ref, Index: i})
		if err != nil {
			return err
		}
		kind, err := d.pdf.FPDFPageObj_GetType(&requests.FPDFPageObj_GetType{PageObject: object.PageObject})
		if err != nil {
			return err
		}
		if kind.Type == enums.FPDF_PAGEOBJ_TEXT {
			continue
		}
		bounds, err := d.pdf.FPDFPageObj_GetBounds(&requests.FPDFPageObj_GetBounds{PageObject: object.PageObject})
		if err != nil {
			// An object without bounds, such as an empty path, shows nothing.
			continue
		}
		box := rect{float64(bounds.Left) - p.left, p.top - float64(bounds.Top), float64(bounds.Right) - p.left, p.top - float64(bounds.Bottom)}
		switch kind.Type {
		case enums.FPDF_PAGEOBJ_IMAGE:
			p.images = append(p.images, box)
		case enums.FPDF_PAGEOBJ_FORM:
			p.forms = append(p.forms, box)
		case enums.FPDF_PAGEOBJ_PATH, enums.FPDF_PAGEOBJ_SHADING:
			p.paths = append(p.paths, box)
		}
	}
	return nil
}

func (d *document) outline() []outlineEntry {
	bookmarks, err := d.pdf.GetBookmarks(&requests.GetBookmarks{Document: d.ref})
	if err != nil {
		// Many PDFs have no outline.
		return nil
	}
	return flattenOutline(bookmarks.Bookmarks, 0)
}

// saveRegions draws the parts of the pages that stay images.
func (d *document) saveRegions(blocks []pageBlock, dir string) error {
	const dpi = 160
	for i := range blocks {
		b := &blocks[i]
		if b.image == "" {
			continue
		}
		area := b.region.grow(3)
		rendered, err := d.pdf.RenderPageInDPI(&requests.RenderPageInDPI{
			DPI:  dpi,
			Page: requests.Page{ByIndex: &requests.PageByIndex{Document: d.ref, Index: b.page - 1}},
			Crop: cropOf(area),
		})
		if err != nil {
			return fmt.Errorf("draw region on page %d: %w", b.page, err)
		}
		file, err := os.Create(filepath.Join(dir, b.image))
		if err != nil {
			return err
		}
		encodeErr := png.Encode(file, rendered.Result.RenderedImage)
		rendered.Cleanup()
		if closeErr := file.Close(); encodeErr != nil || closeErr != nil {
			return fmt.Errorf("save region: %w, %w", encodeErr, closeErr)
		}
	}
	return nil
}
