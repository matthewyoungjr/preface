package pdf

import (
	"math"

	"github.com/matthewyoungjr/preface/internal/book"
)

// formula finds a formula on its own line and shows it as it is printed.
func (c *pageConverter) formula(rows []row) int {
	if !c.isFormulaRow(rows[0]) || c.endsSentenceOf(rows[0]) {
		return 0
	}
	region, used := rows[0].box, 1
	for used < len(rows) && c.continuesFormula(region, rows[used]) {
		region = region.union(rows[used].box)
		used++
	}
	c.formulas++
	c.addPicture(c.wholeFormula(region), "Formula")
	return used
}

// endsSentenceOf is true for the last, short line of an indented paragraph.
func (c *pageConverter) endsSentenceOf(r row) bool {
	previous := c.last()
	if previous == nil || previous.kind != book.Text || !c.continuesParagraph(*previous, r) {
		return false
	}
	return math.Abs(previous.lastRow().left-r.left) < 3
}

// wholeFormula adds the parts of the formula that the file stores as separate rows.
func (c *pageConverter) wholeFormula(region rect) rect {
	for _, r := range c.page.rows {
		centre := (r.box.y0 + r.box.y1) / 2
		if centre > region.y0 && centre < region.y1 && r.box.x0 > c.margins.left+3 && r.box.x1 < c.margins.right+3 {
			region = region.union(r.box)
		}
	}
	return region
}

func (c *pageConverter) isFormulaRow(r row) bool {
	indented := r.box.x0 > c.margins.left+1.2*c.book.bodySize
	return indented && !r.isFixed() && r.mathShare() >= 0.3 && wordCount(r.text, 4) <= 3
}

func (c *pageConverter) continuesFormula(region rect, r row) bool {
	touches := r.box.y0 < region.y1+0.8*c.book.bodySize
	return touches && wordCount(r.text, 4) <= 3 && r.box.x0 > c.margins.left+3 ||
		c.isFormulaRow(r) && r.box.y0 < region.y1+0.9*c.book.bodySize
}
