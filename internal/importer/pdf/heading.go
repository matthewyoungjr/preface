package pdf

import (
	"fmt"

	"github.com/matthewyoungjr/preface/internal/book"
)

func (c *pageConverter) heading(rows []row) int {
	first := rows[0]
	title := c.takeTitle(first.text)
	if title == nil && !c.looksLikeHeading(rows) || isTooLong(first) {
		return 0
	}
	used := 1
	if title == nil {
		title, used = c.takeLongTitle(rows)
	}
	d := draft{kind: book.Heading}
	depth := c.depthBySize(first.size)
	if title != nil {
		depth, d.entries = title.depth, []int{title.index}
	}
	d.tag = fmt.Sprintf("h%d", min(depth, 5)+1)
	c.start(d, first)
	for _, r := range rows[1:used] {
		c.appendRow(c.last(), r)
	}
	return used
}

// takeLongTitle joins the rows of a heading until they are a title in the contents. It also returns how many rows it joined.
func (c *pageConverter) takeLongTitle(rows []row) (title *titleEntry, used int) {
	text := rows[0].text
	for used = 1; title == nil && used < len(rows) && continuesHeading(rows[used-1], rows[used]); used++ {
		text += " " + rows[used].text
		title = c.takeTitle(text)
	}
	return title, used
}

// isTooLong also finds a formula, because it can be as large as a heading.
func isTooLong(r row) bool { return len(r.text) > 160 || r.mathShare() > 0.5 }

func continuesHeading(previous, next row) bool {
	return next.size == previous.size && next.baseline-previous.baseline < 1.6*previous.size && next.mainFont() == previous.mainFont()
}

func (c *pageConverter) looksLikeHeading(rows []row) bool {
	first := rows[0]
	if first.size >= 1.12*c.book.bodySize && wordCount(first.text, 1) > 0 {
		return true
	}
	return first.isBold() && !first.isFixed() && c.standsAlone(rows)
}

// standsAlone checks that a bold row is a heading and not the start of a paragraph.
func (c *pageConverter) standsAlone(rows []row) bool {
	if len(rows) < 2 || !c.isShort(rows[0]) || wordCount(rows[0].text, 2) == 0 {
		return false
	}
	return !rows[1].isBold() && rows[1].baseline-rows[0].baseline > 1.1*c.book.lineSpacing
}

func (c *pageConverter) depthBySize(size float64) int {
	switch ratio := size / c.book.bodySize; {
	case ratio > 1.7:
		return 0
	case ratio > 1.35:
		return 1
	}
	return 2
}
