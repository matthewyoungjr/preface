package pdf

import (
	"regexp"

	"github.com/matthewyoungjr/preface/internal/book"
)

var (
	leader       = regexp.MustCompile(`(\s?[.…]){4,}\s?`)
	contentsLine = regexp.MustCompile(`(^|[\s.…])(\d{1,4}|[ivxl]+)$`)
)

// isContentsPage finds a printed table of contents or an index: most lines end with a page number.
func isContentsPage(rows []row) bool {
	numbers := 0
	for _, r := range rows {
		if !r.isFixed() && contentsLine.MatchString(r.text) {
			numbers++
		}
	}
	return len(rows) >= 8 && numbers*2 > len(rows)
}

// contentsLine keeps each line of a printed table of contents apart.
func (c *pageConverter) contentsLine(rows []row) int {
	if c.titles.has(rows[0].text) {
		return c.heading(rows)
	}
	r := rows[0]
	c.drafts = append(c.drafts, draft{
		kind: book.Text, tag: "div", page: c.page.number, region: r.box, size: r.size,
		rows: []draftRow{{row: withoutLeader(r), page: c.page.number}},
	})
	return 1
}

// withoutLeader replaces the dots between a title and its page number with one space.
func withoutLeader(r row) row {
	match := leader.FindStringIndex(r.text)
	if match == nil {
		return r
	}
	dots := 0
	var kept []glyph
	for i, g := range r.glyphs {
		isDot := g.text == "." || g.text == "…"
		if isDot {
			dots++
		}
		// The first dots can belong to a number such as 1.2.
		if isDot && isLeaderDot(r.glyphs, i) {
			g.text = " "
		}
		kept = append(kept, g)
	}
	return newRow(kept, r.column)
}

func isLeaderDot(glyphs []glyph, at int) bool {
	near := 0
	for _, step := range []int{-1, 1} {
		for i := at + step; i >= 0 && i < len(glyphs); i += step {
			if isBlank(glyphs[i]) {
				continue
			}
			if glyphs[i].text == "." || glyphs[i].text == "…" {
				near++
			}
			break
		}
	}
	return near > 0
}
