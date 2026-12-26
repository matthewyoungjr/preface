package pdf

import (
	"cmp"
	"html"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"bookreader/internal/book"
)

// finishListing rebuilds the spaces of a listing from the horizontal positions.
func (s *survey) finishListing(d draft) book.Block {
	base := slices.MinFunc(d.rows, func(a, b draftRow) int { return cmp.Compare(a.indent, b.indent) }).indent
	spacing := s.codeSpacing(d.rows)
	var text strings.Builder
	var starts []int
	for i, r := range d.rows {
		if i > 0 {
			// A page break has no gap that says how many lines are empty.
			gap := max(0, r.baseline-d.rows[i-1].baseline)
			text.WriteString(strings.Repeat("\n", max(1, int(math.Round(gap/spacing)))))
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
