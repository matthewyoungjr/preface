package main

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

// row is one visual line of text in one column.
type row struct {
	box      rect
	baseline float64
	size     float64
	glyphs   []glyph
	column   int
}

func isBlank(g glyph) bool { return strings.TrimSpace(g.text) == "" }

func inked(glyphs []glyph) []glyph {
	return slices.DeleteFunc(slices.Clone(glyphs), isBlank)
}

// share is the part of the visible glyphs for which test is true.
func (r row) share(test func(glyph) bool) float64 {
	visible := inked(r.glyphs)
	count := 0
	for _, g := range visible {
		if test(g) {
			count++
		}
	}
	return float64(count) / max(1, float64(len(visible)))
}

func (r row) isFixed() bool { return r.share(func(g glyph) bool { return g.fixed }) > 0.85 }
func (r row) isBold() bool  { return r.share(func(g glyph) bool { return g.bold }) > 0.9 }

// left is the start of the first character cell. The box of a glyph starts at its ink, which differs per letter.
func (r row) left() float64 { return inked(r.glyphs)[0].x }

func (r row) plain() string {
	var text strings.Builder
	for _, g := range r.glyphs {
		text.WriteString(g.text)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(text.String(), "\x02", "-")), " ")
}

// buildRows turns the glyphs, in the order of the file, into rows in reading order.
func buildRows(p *page) {
	pieces := splitPieces(p.glyphs)
	gutter, twoColumns := findGutter(pieces, p.box)
	for i := range pieces {
		pieces[i].column = columnOf(pieces[i], gutter, twoColumns)
	}
	p.rows = sortRows(foldFragments(mergePieces(pieces)))
}

// splitPieces cuts where pdfium adds a line break, and where the text jumps.
func splitPieces(glyphs []glyph) []row {
	var pieces []row
	var current []glyph
	flush := func() {
		if len(inked(current)) > 0 {
			pieces = append(pieces, newRow(current))
		}
		current = nil
	}
	for _, g := range glyphs {
		if strings.ContainsAny(g.text, "\r\n") {
			flush()
			continue
		}
		if visible := inked(current); len(visible) > 0 && !isBlank(g) && jumps(visible[len(visible)-1], g) {
			flush()
		}
		current = append(current, g)
	}
	flush()
	return pieces
}

func jumps(a, b glyph) bool {
	size := max(a.size, b.size)
	return math.Abs(a.baseline-b.baseline) > 0.7*size || b.box.x0 < a.box.x0-size
}

func newRow(glyphs []glyph) row {
	visible := inked(glyphs)
	r := row{glyphs: glyphs, box: visible[0].box}
	sizes := map[float64]int{}
	for _, g := range visible {
		r.box = r.box.union(g.box)
		sizes[math.Round(g.size*2)/2]++
	}
	r.size = mostCommon(sizes)
	baselines := map[float64]int{}
	for _, g := range visible {
		if math.Abs(g.size-r.size) <= 0.5 {
			baselines[math.Round(g.baseline*2)/2]++
		}
	}
	r.baseline = mostCommon(baselines)
	return r
}

func mostCommon[K cmp.Ordered](counts map[K]int) K {
	var best K
	for key, count := range counts {
		if count > counts[best] || count == counts[best] && key > best {
			best = key
		}
	}
	return best
}

// findGutter looks for an empty strip near the middle with text on both sides.
func findGutter(pieces []row, box rect) (float64, bool) {
	middle := (box.x0 + box.x1) / 2
	left, right, crossing := 0, 0, 0
	for _, r := range pieces {
		switch {
		case r.box.x1 < middle+4 && r.box.width() > box.width()*0.2:
			left++
		case r.box.x0 > middle-4 && r.box.width() > box.width()*0.2:
			right++
		case r.box.x0 < middle-10 && r.box.x1 > middle+10:
			crossing++
		}
	}
	return middle, left >= 12 && right >= 12 && crossing*3 < left+right
}

// Column 0 spans the page. Columns 1 and 2 are the left and right half.
func columnOf(r row, gutter float64, twoColumns bool) int {
	switch {
	case !twoColumns:
		return 0
	case r.box.x1 < gutter+4:
		return 1
	case r.box.x0 > gutter-4:
		return 2
	}
	return 0
}

// mergePieces joins pieces that sit on the same line, such as a sentence with a change of font.
func mergePieces(pieces []row) []row {
	slices.SortStableFunc(pieces, func(a, b row) int { return cmp.Compare(a.baseline, b.baseline) })
	var rows []row
	for _, piece := range pieces {
		if i := lineOf(rows, piece); i >= 0 {
			rows[i] = join(rows[i], piece)
			continue
		}
		rows = append(rows, piece)
	}
	return rows
}

func lineOf(rows []row, piece row) int {
	for i := len(rows) - 1; i >= 0 && i >= len(rows)-6; i-- {
		r := rows[i]
		near := math.Abs(r.baseline-piece.baseline) < 0.45*max(r.size, piece.size)
		if near && r.column == piece.column && !overlapsX(r, piece) {
			return i
		}
	}
	return -1
}

// foldFragments puts parts of a tall inline formula, such as a small matrix, back into their sentence.
func foldFragments(rows []row) []row {
	var kept []row
	for i, r := range rows {
		host := slices.IndexFunc(rows, func(h row) bool { return isFragmentOf(r, h) })
		if host < 0 || host == i {
			kept = append(kept, r)
			continue
		}
		rows[host].glyphs = insertByX(rows[host].glyphs, r.glyphs)
	}
	for i := range kept {
		at := slices.IndexFunc(rows, func(r row) bool { return r.box == kept[i].box })
		kept[i].glyphs = rows[at].glyphs
	}
	return kept
}

func isFragmentOf(r, host row) bool {
	inside := r.box.x0 > host.box.x0 && r.box.x1 < host.box.x1 && r.column == host.column
	near := math.Abs(r.baseline-host.baseline) < 0.8*host.size
	return inside && near && r.box.width() < 0.25*host.box.width() && wordCount(host.plain(), 3) >= 4 && wordCount(r.plain(), 3) == 0
}

func insertByX(glyphs, fragment []glyph) []glyph {
	at := slices.IndexFunc(glyphs, func(g glyph) bool { return !isBlank(g) && g.x > fragment[0].x })
	if at < 0 {
		at = len(glyphs)
	}
	return slices.Insert(slices.Clone(glyphs), at, fragment...)
}

func overlapsX(a, b row) bool {
	return min(a.box.x1, b.box.x1)-max(a.box.x0, b.box.x0) > 0.3*max(a.size, b.size)
}

func join(a, b row) row {
	if b.box.x0 < a.box.x0 {
		a, b = b, a
	}
	glyphs := slices.Clone(a.glyphs)
	if b.box.x0-a.box.x1 > 0.12*a.size {
		glyphs = append(glyphs, glyph{text: " ", size: a.size, box: rect{a.box.x1, a.box.y0, b.box.x0, a.box.y1}, x: a.box.x1, baseline: a.baseline})
	}
	joined := newRow(append(glyphs, b.glyphs...))
	joined.column = a.column
	return joined
}

// sortRows orders by band, column and height. A full-width row ends a band of two columns.
func sortRows(rows []row) []row {
	slices.SortStableFunc(rows, func(a, b row) int { return cmp.Compare(a.baseline, b.baseline) })
	var sorted, left, right []row
	flush := func() {
		sorted = append(append(sorted, left...), right...)
		left, right = nil, nil
	}
	for _, r := range rows {
		switch r.column {
		case 1:
			left = append(left, r)
		case 2:
			right = append(right, r)
		default:
			flush()
			sorted = append(sorted, r)
		}
	}
	flush()
	return sorted
}

func wordCount(text string, minimum int) int {
	count := 0
	for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len([]rune(word)) >= minimum {
			count++
		}
	}
	return count
}
