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
	// number is the printed line number of a listing, or 0. It is not part of the text.
	number int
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
