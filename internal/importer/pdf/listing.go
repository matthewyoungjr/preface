package pdf

import (
	"cmp"
	"html"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/matthewyoungjr/preface/internal/book"
)

// finishListing rebuilds the spaces of a listing from the horizontal positions.
func (s *survey) finishListing(d draft) book.Block {
	base := slices.MinFunc(d.rows, func(a, b draftRow) int { return cmp.Compare(a.indent, b.indent) }).indent
	spacing := s.codeSpacing(d.rows)
	var text strings.Builder
	var starts []int
	for i, r := range d.rows {
		if i > 0 {
			text.WriteString(strings.Repeat("\n", s.linesBetween(d.rows[i-1], r, spacing)))
			if r.page != d.rows[i-1].page {
				starts = append(starts, utf8.RuneCountInString(text.String()))
			}
		}
		if d.pseudo {
			steps := int(math.Round((r.indent - base) / (0.5 * r.size)))
			text.WriteString(strings.Repeat(" ", steps) + withScripts(r.row))
			continue
		}
		text.WriteString(fixedLine(r, base))
	}
	listing := text.String()
	return book.Block{Kind: book.Code, Text: listing, HTML: "<pre><code>" + html.EscapeString(listing) + "</code></pre>", PageStarts: starts}
}

// linesBetween is 1 for two lines without an empty line between them.
func (s *survey) linesBetween(a, b draftRow, spacing float64) int {
	lines := int(math.Round((b.baseline - a.baseline) / spacing))
	if a.page != b.page {
		lines = 1 + s.emptyLinesAbove(b, spacing)
	}
	if a.number > 0 && b.number > 0 {
		lines = max(lines, b.number-a.number)
	}
	return max(1, lines)
}

// emptyLinesAbove is 1 when the first row of a page starts one line lower than code usually does.
// An empty line at the end of the page before leaves no trace.
func (s *survey) emptyLinesAbove(first draftRow, spacing float64) int {
	drop := (first.baseline - s.codeTop) / spacing
	if s.codeTop > 0 && drop > 0.7 && drop < 1.5 {
		return 1
	}
	return 0
}

func (s *survey) codeSpacing(rows []draftRow) float64 {
	gaps := map[float64]int{}
	for i := 1; i < len(rows); i++ {
		if gap := rows[i].baseline - rows[i-1].baseline; gap > 0 {
			gaps[math.Round(gap*2)/2]++
		}
	}
	if len(gaps) == 0 {
		return max(s.lineSpacing, 1)
	}
	smallest := math.Inf(1)
	for gap, count := range gaps {
		if count*5 >= len(rows) || len(rows) < 5 {
			smallest = min(smallest, gap)
		}
	}
	if math.IsInf(smallest, 1) {
		return mostCommon(gaps)
	}
	return smallest
}

func fixedLine(r draftRow, base float64) string {
	visible := inked(r.glyphs)
	start := visible[0].x - r.indent + base
	var text []rune
	for _, g := range visible {
		if advance := g.font.advance(g.size); advance > 0 {
			// A listing is never wider than this. The limit stops a wrong position from filling the memory.
			const widest = 400
			for column := min(widest, int(math.Round((g.x-start)/advance))); len(text) < column; {
				text = append(text, ' ')
			}
		}
		text = append(text, []rune(visibleText(g))...)
	}
	return string(text)
}

func visibleText(g glyph) string {
	return strings.ReplaceAll(withoutControls(g.text), hyphen, "-")
}

// withScripts writes x with a small 1 as x_1, because a listing has no markup.
func withScripts(r row) string {
	marks := map[string]string{"sub": "_", "sup": "^"}
	var text strings.Builder
	previous := ""
	for _, g := range r.glyphs {
		script := ""
		if !isBlank(g) {
			script = scriptOf(g, r)
		}
		if script != previous {
			text.WriteString(marks[script])
		}
		previous = script
		text.WriteString(visibleText(g))
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

func (c *pageConverter) code(rows []row) int {
	used := 0
	for used < len(rows) && rows[used].isFixed() && c.isListing(rows[used]) && !startsAgain(rows, used) {
		used++
	}
	if used == 0 || used == 1 && c.isTerm(rows) {
		return 0
	}
	if hasUnknown(rows[:used]) {
		c.addPrinted(rows[:used])
		return used
	}
	c.addListing(rows[:used], false)
	return used
}

// startsAgain is true for the first row of a second listing, right below the first one.
func startsAgain(rows []row, i int) bool {
	return i > 0 && rows[i].number > 0 && rows[i].number <= rows[i-1].number
}

// isListing keeps the last line of a paragraph out when it is only inline code.
func (c *pageConverter) isListing(r row) bool {
	previous := c.last()
	if previous == nil || previous.kind != book.Text || r.baseline-previous.region.y1 >= 1.1*c.book.lineSpacing {
		return true
	}
	atMargin := previous.open && math.Abs(r.box.x0-c.margins.left) < 3
	return !r.isInlineCode() && !atMargin
}

// isInlineCode is true for a row of a paragraph that has only code and its punctuation, which is in the font of the text.
func (r row) isInlineCode() bool {
	visible := inked(r.glyphs)
	last := visible[len(visible)-1]
	return r.isFixed() && !last.font.fixed && strings.Contains(".,:;?!)", last.text)
}

// isTerm is true for a name in a code font, with its description indented below it.
func (c *pageConverter) isTerm(rows []row) bool {
	if len(rows) < 2 || rows[1].isFixed() {
		return false
	}
	isIndented := rows[1].left > rows[0].left+0.8*rows[0].size
	return isIndented && rows[1].baseline-rows[0].baseline < 1.6*c.book.lineSpacing
}

func (c *pageConverter) addListing(rows []row, pseudo bool) {
	d := draft{kind: book.Code, page: c.page.number, pseudo: pseudo, region: rows[0].box}
	// The usual margin, not the one of this page, keeps the columns equal when a listing crosses pages.
	margin := c.book.usual[c.side(rows[0].column)].left
	for _, r := range rows {
		d.rows = append(d.rows, draftRow{row: r, indent: r.left - margin, page: c.page.number})
		d.region = d.region.union(r.box)
	}
	c.drafts = append(c.drafts, d)
}

// addPrinted shows rows as they are printed, because a wrong symbol can change what an algorithm does.
func (c *pageConverter) addPrinted(rows []row) {
	boxes := make([]rect, len(rows))
	for i, r := range rows {
		boxes[i] = r.box
	}
	c.addPicture(unionOf(boxes), "Listing")
}
