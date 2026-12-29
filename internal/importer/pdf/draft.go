package pdf

import (
	"fmt"

	"github.com/matthewyoungjr/preface/internal/book"
)

// draft is a block that can still grow. A paragraph can continue on the next page.
type draft struct {
	kind   book.Kind
	page   int
	rows   []draftRow
	region rect
	size   float64
	// open is true when the last row is full, so the text can continue.
	open bool
	// pseudo is true for an algorithm that is not in a fixed-width font.
	pseudo bool
	// tag is the HTML element of a heading or a paragraph.
	tag string
	// item is set for one entry of a list.
	item *listItem
	// html is ready for a picture.
	html string
	// note is the key of a footnote.
	note string
	// entries are the lines of the contents that lead here.
	entries []int
}

// draftRow keeps the distance to the margin, so that a listing can continue on the next page.
type draftRow struct {
	row
	indent float64
	page   int
}

type listItem struct {
	// number is 0 for a bullet.
	number int
}

func (d draft) before() string {
	switch {
	case d.item == nil:
		return "<" + d.tag + ">"
	case d.item.number == 0:
		return "<ul><li>"
	}
	return fmt.Sprintf(`<ol start="%d"><li>`, d.item.number)
}

func (d draft) after() string {
	switch {
	case d.item == nil:
		return "</" + d.tag + ">"
	case d.item.number == 0:
		return "</li></ul>"
	}
	return "</li></ol>"
}

func (d draft) lastRow() draftRow { return d.rows[len(d.rows)-1] }

func (s *survey) finish(d draft) book.Block {
	var block book.Block
	switch d.kind {
	case book.Image:
		block = book.Block{Kind: book.Image, HTML: d.html, Text: d.captionText(s)}
	case book.Code:
		block = s.finishListing(d)
	default:
		block = s.finishText(d)
	}
	block.Page = d.page
	return block
}

// captionText is the text of a figure. The rows of a picture are its caption.
func (d draft) captionText(s *survey) string {
	if len(d.rows) == 0 {
		return ""
	}
	return s.newParagraph(d.rows).text()
}

func (d draft) lastPage() int {
	if len(d.rows) == 0 {
		return d.page
	}
	return d.lastRow().page
}
