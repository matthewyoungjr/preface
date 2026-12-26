package pdf

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf16"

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
	pdf := r.file.pdfium
	loaded, err := pdf.FPDF_LoadPage(&requests.FPDF_LoadPage{Document: r.file.document, Index: number - 1})
	if err != nil {
		// One broken page must not stop the import of a book.
		slog.Warn("load page", "page", number, "error", err)
		return &page{number: number, box: rect{x1: defaultWidth, y1: defaultHeight}, turned: true}, nil
	}
	defer pdf.FPDF_ClosePage(&requests.FPDF_ClosePage{Page: loaded.Page})

	ref := requests.Page{ByReference: &loaded.Page}
	bounds, err := pdf.FPDF_GetPageBoundingBox(&requests.FPDF_GetPageBoundingBox{Page: ref})
	if err != nil {
		return nil, fmt.Errorf("read page size: %w", err)
	}
	rotation, err := pdf.FPDFPage_GetRotation(&requests.FPDFPage_GetRotation{Page: ref})
	if err != nil {
		return nil, fmt.Errorf("read page rotation: %w", err)
	}
	visible := bounds.Rect
	p = &page{
		number: number,
		box:    rect{x1: float64(visible.Right - visible.Left), y1: float64(visible.Top - visible.Bottom)},
		left:   float64(visible.Left),
		top:    float64(visible.Top),
		turned: rotation.PageRotation != enums.FPDF_PAGE_ROTATION_NONE,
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

func (r *pageReader) readGlyphs(p *page, ref references.FPDF_PAGE) error {
	pdf := r.file.pdfium
	text, err := pdf.FPDFText_LoadPage(&requests.FPDFText_LoadPage{Page: requests.Page{ByReference: &ref}})
	if err != nil {
		return err
	}
	defer pdf.FPDFText_ClosePage(&requests.FPDFText_ClosePage{TextPage: text.TextPage})

	structured, err := pdf.GetPageTextStructured(&requests.GetPageTextStructured{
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
		isHalf, err := r.joinHalves(&firstHalf, text, i, char)
		if err != nil {
			return err
		}
		if isHalf {
			continue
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

// joinHalves repairs a character outside the basic plane, because PDFium returns it as two halves.
// It returns true for the first half, which shows nothing.
func (r *pageReader) joinHalves(first *rune, text references.FPDF_TEXTPAGE, index int, char *responses.GetPageTextStructuredChar) (bool, error) {
	if char.Text != "\uFFFD" {
		return false, nil
	}
	half, err := r.file.pdfium.FPDFText_GetUnicode(&requests.FPDFText_GetUnicode{TextPage: text, Index: index})
	if err != nil {
		return false, err
	}
	unit := rune(half.Unicode)
	if unit >= 0xD800 && unit < 0xDC00 {
		*first = unit
		return true, nil
	}
	char.Text = string(utf16.DecodeRune(*first, unit))
	return false, nil
}

// readGlyph changes the origin from the bottom of the paper to the top of the visible page.
func (r *pageReader) readGlyph(text references.FPDF_TEXTPAGE, index int, char *responses.GetPageTextStructuredChar, p *page) (glyph, error) {
	pdf := r.file.pdfium
	origin, err := pdf.FPDFText_GetCharOrigin(&requests.FPDFText_GetCharOrigin{TextPage: text, Index: index})
	if err != nil {
		return glyph{}, err
	}
	mapError, err := pdf.FPDFText_HasUnicodeMapError(&requests.FPDFText_HasUnicodeMapError{TextPage: text, Index: index})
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
	if letter := []rune(g.text); len(letter) == 1 && letter[0] >= 0x1D400 && letter[0] <= 0x1D7FF {
		g.text, g.italic = norm.NFKC.String(g.text), true
	}
	if g.broken {
		g.text, g.broken = repairSymbol(g.font.name, g.text)
	}
	return g, nil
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
	pdf := r.file.pdfium
	count, err := pdf.FPDFPage_CountObjects(&requests.FPDFPage_CountObjects{Page: ref})
	if err != nil {
		return err
	}
	for i := range count.Count {
		object, err := pdf.FPDFPage_GetObject(&requests.FPDFPage_GetObject{Page: ref, Index: i})
		if err != nil {
			return err
		}
		kind, err := pdf.FPDFPageObj_GetType(&requests.FPDFPageObj_GetType{PageObject: object.PageObject})
		if err != nil {
			return err
		}
		if kind.Type == enums.FPDF_PAGEOBJ_TEXT {
			continue
		}
		bounds, err := pdf.FPDFPageObj_GetBounds(&requests.FPDFPageObj_GetBounds{PageObject: object.PageObject})
		if err != nil {
			// An object without bounds, such as an empty path, shows nothing.
			continue
		}
		p.addObject(kind.Type, rect{
			float64(bounds.Left) - p.left, p.top - float64(bounds.Top),
			float64(bounds.Right) - p.left, p.top - float64(bounds.Bottom),
		})
	}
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
