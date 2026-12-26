package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

// line is what the first pass keeps of a row.
type line struct {
	text     string
	box      rect
	left     float64
	baseline float64
	size     float64
	// column 0 spans the page. Columns 1 and 2 are the left and right half.
	column int
	fonts  []fontCount
}

// fontCount counts the visible glyphs of one font. symbols are those that are signs of a formula.
type fontCount struct {
	font           *font
	count, symbols int
}

// row is one visual line of text in one column.
type row struct {
	line
	glyphs []glyph
}

func isBlank(g glyph) bool { return strings.TrimSpace(g.text) == "" }

func inked(glyphs []glyph) []glyph {
	return slices.DeleteFunc(slices.Clone(glyphs), isBlank)
}

// share is the part of the visible glyphs in fonts for which test is true.
func (l line) share(test func(*font) bool) float64 {
	count, all := 0, 0
	for _, f := range l.fonts {
		all += f.count
		if test(f.font) {
			count += f.count
		}
	}
	return float64(count) / max(1, float64(all))
}

func (l line) isFixed() bool { return l.share(func(f *font) bool { return f.fixed }) > 0.85 }
func (l line) isBold() bool  { return l.share(func(f *font) bool { return f.bold }) > 0.9 }

func (l line) mathShare() float64 {
	count, all := 0, 0
	for _, f := range l.fonts {
		all += f.count
		if f.font.math {
			count += f.count
		} else {
			count += f.symbols
		}
	}
	return float64(count) / max(1, float64(all))
}

// mainFont is the font of most of the glyphs.
func (l line) mainFont() *font {
	return slices.MaxFunc(l.fonts, func(a, b fontCount) int { return cmp.Compare(a.count, b.count) }).font
}

// buildRows turns the glyphs, in the order of the file, into rows in reading order.
func buildRows(glyphs []glyph, box rect) []row {
	pieces := splitPieces(glyphs)
	if twoColumns := hasGutter(pieces, box); twoColumns {
		for i := range pieces {
			pieces[i].column = columnOf(pieces[i], (box.x0+box.x1)/2)
		}
	}
	return sortRows(foldFragments(mergePieces(pieces)))
}

// splitPieces cuts where PDFium adds a line break, and where the text jumps.
func splitPieces(glyphs []glyph) []row {
	var pieces []row
	var current []glyph
	last := -1
	flush := func() {
		if last >= 0 {
			pieces = append(pieces, newRow(current, 0))
		}
		current, last = nil, -1
	}
	for _, g := range glyphs {
		if strings.ContainsAny(g.text, "\r\n") {
			flush()
			continue
		}
		if last >= 0 && !isBlank(g) && jumps(current[last], g) {
			flush()
		}
		if !isBlank(g) {
			last = len(current)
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

func newRow(glyphs []glyph, column int) row {
	visible := inked(glyphs)
	r := row{glyphs: glyphs, line: line{box: visible[0].box, left: visible[0].x, column: column, text: plainText(glyphs)}}
	sizes, baselines := map[float64]int{}, map[float64]int{}
	for _, g := range visible {
		r.box = r.box.union(g.box)
		sizes[math.Round(g.size*2)/2]++
		r.countFont(g)
	}
	r.size = mostCommon(sizes)
	for _, g := range visible {
		if math.Abs(g.size-r.size) <= 0.5 {
			baselines[math.Round(g.baseline*2)/2]++
		}
	}
	r.baseline = mostCommon(baselines)
	return r
}

func (r *row) countFont(g glyph) {
	i := slices.IndexFunc(r.fonts, func(f fontCount) bool { return f.font == g.font })
	if i < 0 {
		i = len(r.fonts)
		r.fonts = append(r.fonts, fontCount{font: g.font})
	}
	r.fonts[i].count++
	if strings.ContainsAny(g.text, mathSymbols) {
		r.fonts[i].symbols++
	}
}

func plainText(glyphs []glyph) string {
	var text strings.Builder
	for _, g := range glyphs {
		text.WriteString(g.text)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(text.String(), hyphen, "-")), " ")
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

// hasGutter looks for an empty strip near the middle with text on both sides.
func hasGutter(pieces []row, box rect) bool {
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
	return left >= 12 && right >= 12 && crossing*3 < left+right
}

func columnOf(r row, gutter float64) int {
	switch {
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
		small, large := min(r.size, piece.size), max(r.size, piece.size)
		// A decorative number can be ten times larger than the text beside it.
		near := math.Abs(r.baseline-piece.baseline) < 0.45*large && large < 3*small
		if near && r.column == piece.column && !overlapsX(r, piece) {
			return i
		}
	}
	return -1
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
		space := rect{a.box.x1, a.box.y0, b.box.x0, a.box.y1}
		glyphs = append(glyphs, glyph{text: " ", size: a.size, box: space, x: a.box.x1, baseline: a.baseline, font: a.glyphs[0].font})
	}
	return newRow(append(glyphs, b.glyphs...), a.column)
}

// foldFragments puts parts of a tall inline formula, such as a small matrix, back into their sentence.
func foldFragments(rows []row) []row {
	var kept []row
	hosts := map[int][]row{}
	for i, r := range rows {
		host := slices.IndexFunc(rows, func(h row) bool { return isFragmentOf(r, h) })
		if host < 0 || host == i {
			kept = append(kept, r)
			continue
		}
		hosts[host] = append(hosts[host], r)
	}
	for host := range rows {
		fragments := hosts[host]
		if len(fragments) == 0 {
			continue
		}
		at := slices.IndexFunc(kept, func(r row) bool { return r.box == rows[host].box })
		if at < 0 {
			kept = append(kept, fragments...)
			continue
		}
		for _, fragment := range fragments {
			kept[at] = newRow(insertByX(kept[at].glyphs, fragment.glyphs), kept[at].column)
		}
	}
	return kept
}

func isFragmentOf(r, host row) bool {
	inside := r.box.x0 > host.box.x0 && r.box.x1 < host.box.x1 && r.column == host.column
	near := math.Abs(r.baseline-host.baseline) < 0.8*host.size && r.size < 1.5*host.size
	return inside && near && r.box.width() < 0.25*host.box.width() && wordCount(host.text, 3) >= 4 && wordCount(r.text, 3) == 0
}

func insertByX(glyphs, fragment []glyph) []glyph {
	at := slices.IndexFunc(glyphs, func(g glyph) bool { return !isBlank(g) && g.x > fragment[0].x })
	if at < 0 {
		at = len(glyphs)
	}
	return slices.Insert(slices.Clone(glyphs), at, fragment...)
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

// wordCount counts the words with at least minimum letters.
func wordCount(text string, minimum int) int {
	count := 0
	for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len([]rune(word)) >= minimum {
			count++
		}
	}
	return count
}
