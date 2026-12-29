package pdf

import (
	"fmt"
	"slices"

	"github.com/matthewyoungjr/preface/internal/book"
)

// pageConverter turns the rows of one page into drafts.
type pageConverter struct {
	page     *page
	book     *survey
	pictures *pictures
	titles   titles
	margins  margins
	formulas int
	drafts   []draft
	err      error
}

func (c *pageConverter) convert() error {
	if c.isPicturePage() {
		c.addWholePage()
		return c.err
	}
	rows, toRows := c.page.rows, c.contentsLine
	var figures []figure
	if !isContentsPage(rows) {
		toRows = c.next
		rows, figures = c.takeFigures(rows)
	}
	rows, notes := c.takeNotes(rows)
	c.addSymbolPictures(rows)
	c.addSymbolPictures(notes)
	c.linkNotes(rows, notes)
	for len(rows) > 0 {
		end := slices.IndexFunc(rows, func(r row) bool { return r.column != rows[0].column })
		if end < 0 {
			end = len(rows)
		}
		c.convertColumn(rows[:end], toRows)
		rows = rows[end:]
	}
	for _, f := range figures {
		c.insertFigure(f)
	}
	if len(notes) > 0 {
		c.addNotes(notes)
	}
	return c.err
}

// isPicturePage is true for a cover or a drawing that fills the page.
func (c *pageConverter) isPicturePage() bool {
	if c.page.isPicture() {
		return true
	}
	if c.page.number == 1 && c.isCover() {
		return true
	}
	covered, words := 0.0, 0
	for _, group := range groupRects(append(findImages(c.page), findDrawings(c.page)...), 6) {
		covered += group.area()
	}
	for _, r := range c.page.rows {
		words += wordCount(r.text, 2)
	}
	return covered > 0.4*c.page.box.area() && words < 60 && !slices.ContainsFunc(c.page.rows, c.isCaption)
}

// isCover finds a first page with a design. A paper has text on its first page.
func (c *pageConverter) isCover() bool {
	hasObjects := len(c.page.images)+len(c.page.forms)+len(c.page.paths) > 0
	return hasObjects && !slices.ContainsFunc(c.page.rows, func(r row) bool { return c.book.isProse(r.line) })
}

func (c *pageConverter) addWholePage() {
	if len(c.page.rows)+len(c.page.images)+len(c.page.forms)+len(c.page.paths) == 0 && !c.page.turned {
		return
	}
	var entries []int
	for _, found := range c.titles {
		for _, entry := range found {
			entries = append(entries, entry.index)
		}
	}
	image := fmt.Sprintf(`<img src="pages/%d" alt="Page %d"/>`, c.page.number, c.page.number)
	c.drafts = []draft{{kind: book.Image, page: c.page.number, html: image, region: c.page.box, entries: entries}}
}

func (c *pageConverter) fail(err error) {
	if c.err == nil {
		c.err = err
	}
}

// addSymbolPictures gives each unknown character its printed image. The app never shows a guess.
func (c *pageConverter) addSymbolPictures(rows []row) {
	for _, r := range rows {
		for i := range r.glyphs {
			g := &r.glyphs[i]
			if !isUnknown(*g) {
				continue
			}
			symbol, err := c.pictures.saveSymbol(c.page, *g)
			if err != nil {
				c.fail(err)
				return
			}
			g.picture = symbol
		}
	}
}

func isUnknown(g glyph) bool { return (g.broken || g.font.broken) && !isBlank(g) && g.text != hyphen }

func hasUnknown(rows []row) bool {
	return slices.ContainsFunc(rows, func(r row) bool { return slices.ContainsFunc(r.glyphs, isUnknown) })
}

func (c *pageConverter) side(column int) pageSide {
	return pageSide{odd: c.page.number%2 == 1, column: column}
}

func (c *pageConverter) convertColumn(rows []row, step func([]row) int) {
	c.margins = c.book.marginsOf(rows, c.side(rows[0].column))
	for len(rows) > 0 {
		rows = rows[step(rows):]
	}
}

// next converts the block at the start of rows and returns how many rows it used.
func (c *pageConverter) next(rows []row) int {
	if isDecoration(rows[0], c.book.bodySize) {
		return 1
	}
	steps := []func([]row) int{c.code, c.caption, c.numberedSteps, c.pseudocode, c.heading, c.formula}
	for _, step := range steps {
		if used := step(rows); used > 0 {
			return used
		}
	}
	c.prose(rows[0])
	return 1
}

// isDecoration finds the very large number that some books print next to a chapter title.
func isDecoration(r row, bodySize float64) bool {
	return r.size > 4*bodySize && pageNumber.MatchString(r.text)
}

func (c *pageConverter) last() *draft {
	if len(c.drafts) == 0 {
		return nil
	}
	return &c.drafts[len(c.drafts)-1]
}

// start adds a draft with its first row.
func (c *pageConverter) start(d draft, first row) {
	d.page, d.region, d.size = c.page.number, first.box, first.size
	c.appendRow(&d, first)
	c.drafts = append(c.drafts, d)
}

func (c *pageConverter) appendRow(d *draft, r row) {
	d.rows = append(d.rows, draftRow{row: r, page: c.page.number})
	d.region = d.region.union(r.box)
	d.open = r.box.x1 > c.margins.right-0.06*(c.margins.right-c.margins.left)
}
