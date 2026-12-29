package pdf

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/klippa-app/go-pdfium/enums"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
	"golang.org/x/text/unicode/norm"
)

// hyphen is what PDFium returns for a hyphen that splits a word at the end of a line.
const hyphen = "\x02"

type glyph struct {
	text        string
	box         rect
	x, baseline float64
	size        float64
	font        *font
	// italic is also true for a letter that is italic by its code, as in formulas.
	italic bool
	// broken is true when the file does not say which character this is.
	broken bool
	// picture shows a broken glyph as it is printed.
	picture *picture
	// note is the key of the footnote that this mark leads to.
	note string
}

// page holds everything that one printed page shows. Only one page is in memory at a time.
type page struct {
	number int
	box    rect
	// left and top are the corner of the visible page. A cropped page does not start at zero.
	left, top float64
	// turned is true for a page that is shown sideways, or has mostly sideways text.
	turned bool
	glyphs []glyph
	images []rect
	forms  []rect
	paths  []rect
	rows   []row
}

// pageReader reads pages. The fonts are shared, so both passes see the same ones.
type pageReader struct {
	file  *File
	fonts map[string]*font
}

func (r *pageReader) read(number int) (p *page, err error) {
	pdfium := r.file.pdfium
	loaded, err := pdfium.FPDF_LoadPage(&requests.FPDF_LoadPage{Document: r.file.document, Index: number - 1})
	if err != nil {
		// One broken page must not stop the import of a book.
		slog.Warn("load page", "page", number, "error", err)
		return &page{number: number, box: rect{x1: defaultWidth, y1: defaultHeight}, turned: true}, nil
	}
	defer pdfium.FPDF_ClosePage(&requests.FPDF_ClosePage{Page: loaded.Page})

	ref := requests.Page{ByReference: &loaded.Page}
	p, err = r.newPage(number, ref)
	if err != nil {
		return nil, err
	}
	if err := r.readGlyphs(p, loaded.Page); err != nil {
		return nil, fmt.Errorf("read text: %w", err)
	}
	if err := r.readObjects(p, ref); err != nil {
		return nil, fmt.Errorf("read drawings: %w", err)
	}
	p.rows = buildRows(p.glyphs, p.box)
	return p, nil
}

// newPage returns a page with its size and nothing on it.
func (r *pageReader) newPage(number int, ref requests.Page) (*page, error) {
	bounds, err := r.file.pdfium.FPDF_GetPageBoundingBox(&requests.FPDF_GetPageBoundingBox{Page: ref})
	if err != nil {
		return nil, fmt.Errorf("read page size: %w", err)
	}
	rotation, err := r.file.pdfium.FPDFPage_GetRotation(&requests.FPDFPage_GetRotation{Page: ref})
	if err != nil {
		return nil, fmt.Errorf("read page rotation: %w", err)
	}
	visible := bounds.Rect
	return &page{
		number: number,
		box:    rect{x1: float64(visible.Right - visible.Left), y1: float64(visible.Top - visible.Bottom)},
		left:   float64(visible.Left),
		top:    float64(visible.Top),
		turned: rotation.PageRotation != enums.FPDF_PAGE_ROTATION_NONE,
	}, nil
}

func (r *pageReader) readGlyphs(p *page, ref references.FPDF_PAGE) error {
	pdfium := r.file.pdfium
	text, err := pdfium.FPDFText_LoadPage(&requests.FPDFText_LoadPage{Page: requests.Page{ByReference: &ref}})
	if err != nil {
		return err
	}
	defer pdfium.FPDFText_ClosePage(&requests.FPDFText_ClosePage{TextPage: text.TextPage})

	structured, err := pdfium.GetPageTextStructured(&requests.GetPageTextStructured{
		Page: requests.Page{ByReference: &ref}, Mode: requests.GetPageTextStructuredModeChars, CollectFontInformation: true,
	})
	if err != nil {
		return err
	}
	return r.addGlyphs(p, text.TextPage, structured.Chars)
}

// addGlyphs leaves out sideways text, such as a stamp in the margin.
func (r *pageReader) addGlyphs(p *page, text references.FPDF_TEXTPAGE, chars []*responses.GetPageTextStructuredChar) error {
	sideways := 0
	var firstHalf rune
	for i, char := range chars {
		if char.Angle > 0.1 && char.Angle < 6.18 {
			sideways++
			continue
		}
		// PDFium returns a character outside the basic plane as two halves.
		if char.Text == "\uFFFD" {
			half, err := r.halfAt(text, i)
			if err != nil {
				return err
			}
			if isFirstHalf(half) {
				firstHalf = half
				continue
			}
			char.Text = string(utf16.DecodeRune(firstHalf, half))
		}
		g, err := r.readGlyph(text, i, char, p)
		if err != nil {
			return err
		}
		p.glyphs = append(p.glyphs, g)
	}
	p.glyphs = joinNegations(p.glyphs)
	p.turned = p.turned || sideways > len(p.glyphs)
	return nil
}

func (r *pageReader) halfAt(text references.FPDF_TEXTPAGE, index int) (rune, error) {
	half, err := r.file.pdfium.FPDFText_GetUnicode(&requests.FPDFText_GetUnicode{TextPage: text, Index: index})
	if err != nil {
		return 0, err
	}
	return rune(half.Unicode), nil
}

func isFirstHalf(half rune) bool { return half >= 0xD800 && half < 0xDC00 }

// readGlyph changes the origin from the bottom of the paper to the top of the visible page.
func (r *pageReader) readGlyph(text references.FPDF_TEXTPAGE, index int, char *responses.GetPageTextStructuredChar, p *page) (glyph, error) {
	pdfium := r.file.pdfium
	origin, err := pdfium.FPDFText_GetCharOrigin(&requests.FPDFText_GetCharOrigin{TextPage: text, Index: index})
	if err != nil {
		return glyph{}, err
	}
	mapError, err := pdfium.FPDFText_HasUnicodeMapError(&requests.FPDFText_HasUnicodeMapError{TextPage: text, Index: index})
	if err != nil {
		return glyph{}, err
	}
	position := char.PointPosition
	g := glyph{
		text:     ligatures.Replace(char.Text),
		box:      rect{position.Left - p.left, p.top - position.Top, position.Right - p.left, p.top - position.Bottom},
		x:        origin.X - p.left,
		baseline: p.top - origin.Y,
		size:     char.FontInformation.RenderedSize,
		font:     r.fontOf(char.FontInformation),
		broken:   mapError.HasUnicodeMapError || isUnreadable(char.Text),
	}
	g.italic = g.font.italic
	if isMathLetter(g.text) {
		g.text, g.italic = norm.NFKC.String(g.text), true
	}
	if g.broken {
		g.text, g.broken = repairSymbol(g.font.name, g.text)
	}
	return g, nil
}

// isMathLetter is true for a letter that is italic or bold by its code.
func isMathLetter(text string) bool {
	letter, size := utf8.DecodeRuneInString(text)
	return size == len(text) && letter >= 0x1D400 && letter <= 0x1D7FF
}

func (r *pageReader) fontOf(info *responses.FontInformation) *font {
	key := fmt.Sprint(info.Name, info.Flags)
	if r.fonts[key] == nil {
		r.fonts[key] = newFont(info.Name, info.Flags)
	}
	return r.fonts[key]
}

var ligatures = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "\u00ad", hyphen, "\ufffe", hyphen)

func (r *pageReader) readObjects(p *page, ref requests.Page) error {
	count, err := r.file.pdfium.FPDFPage_CountObjects(&requests.FPDFPage_CountObjects{Page: ref})
	if err != nil {
		return err
	}
	for i := range count.Count {
		if err := r.readObject(p, ref, i); err != nil {
			return err
		}
	}
	return nil
}

func (r *pageReader) readObject(p *page, ref requests.Page, index int) error {
	pdfium := r.file.pdfium
	object, err := pdfium.FPDFPage_GetObject(&requests.FPDFPage_GetObject{Page: ref, Index: index})
	if err != nil {
		return err
	}
	kind, err := pdfium.FPDFPageObj_GetType(&requests.FPDFPageObj_GetType{PageObject: object.PageObject})
	if err != nil {
		return err
	}
	if kind.Type == enums.FPDF_PAGEOBJ_TEXT {
		return nil
	}
	bounds, err := pdfium.FPDFPageObj_GetBounds(&requests.FPDFPageObj_GetBounds{PageObject: object.PageObject})
	if err != nil {
		// An object without bounds, such as an empty path, shows nothing.
		return nil
	}
	p.addObject(kind.Type, rect{
		float64(bounds.Left) - p.left, p.top - float64(bounds.Top),
		float64(bounds.Right) - p.left, p.top - float64(bounds.Bottom),
	})
	return nil
}

func (p *page) addObject(kind enums.FPDF_PAGEOBJ, box rect) {
	switch kind {
	case enums.FPDF_PAGEOBJ_IMAGE:
		p.images = append(p.images, box)
	case enums.FPDF_PAGEOBJ_FORM:
		p.forms = append(p.forms, box)
	case enums.FPDF_PAGEOBJ_PATH, enums.FPDF_PAGEOBJ_SHADING:
		p.paths = append(p.paths, box)
	}
}

// isPicture is true when the page can only be shown as an image.
func (p *page) isPicture() bool {
	hasObjects := len(p.images)+len(p.forms)+len(p.paths) > 0
	return p.turned || p.isScan() || len(p.rows) == 0 && hasObjects
}

// isScan is true when one image covers the page. Any text then comes from text recognition.
func (p *page) isScan() bool {
	return slices.ContainsFunc(p.images, func(r rect) bool { return r.area() > 0.7*p.box.area() })
}
