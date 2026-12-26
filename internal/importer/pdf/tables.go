package pdf

import (
	"cmp"
	"math"
	"slices"
)

// tableBelow finds a table that starts at rows[next]: wide rules with rows of separate cells between them.
func (c *pageConverter) tableBelow(rows []row, next int) (rect, bool) {
	if next >= len(rows) || rows[next].isFixed() {
		return rect{}, false
	}
	first := rows[next]
	rules := c.rulesFrom(first.box.y0 - 1.5*first.size)
	if len(rules) < 2 || rules[0].y0 > first.box.y1+2 {
		return rect{}, false
	}
	box, cells := joinRules(rules, rows[next:])
	if cells < 2 {
		return rect{}, false
	}
	for _, r := range rows[next:] {
		if box.containsCentre(r.box) {
			box = box.union(r.box)
		}
	}
	return box, true
}

// joinRules returns the area from the first rule to the last one of the same table, with its count of split rows.
func joinRules(rules []rect, rows []row) (box rect, cells int) {
	box = rules[0]
	for _, rule := range rules[1:] {
		if math.Abs(rule.x0-rules[0].x0) > 12 || math.Abs(rule.x1-rules[0].x1) > 12 {
			break
		}
		inside, split := countCells(rows, rect{rule.x0, box.y1, rule.x1, rule.y0})
		if inside > 0 && split*3 < inside {
			break
		}
		box, cells = box.union(rule), cells+split
	}
	return box, cells
}

// countCells counts the rows inside an area, and those with a wide gap between two cells.
func countCells(rows []row, area rect) (inside, split int) {
	for _, r := range rows {
		if !area.containsCentre(r.box) {
			continue
		}
		inside++
		if hasWideGap(r) {
			split++
		}
	}
	return inside, split
}

func hasWideGap(r row) bool {
	visible := inked(r.glyphs)
	for i := 1; i < len(visible); i++ {
		if visible[i].box.x0-visible[i-1].box.x1 > 1.5*r.size {
			return true
		}
	}
	return false
}

// rulesFrom returns the wide lines and bars below a height, from top to bottom.
func (c *pageConverter) rulesFrom(y float64) []rect {
	var parts []rect
	for _, path := range c.page.paths {
		if path.y0 >= y && path.height() < 3*c.book.lineSpacing && path.width() > 3*path.height() {
			parts = append(parts, path)
		}
	}
	return slices.DeleteFunc(joinBroken(parts), func(r rect) bool { return r.width() < 100 })
}

// joinBroken puts the parts of each broken line together.
func joinBroken(parts []rect) []rect {
	slices.SortFunc(parts, func(a, b rect) int { return cmp.Or(cmp.Compare(a.y0, b.y0), cmp.Compare(a.x0, b.x0)) })
	var rules []rect
	for _, part := range parts {
		last := len(rules) - 1
		if last >= 0 && part.y0-rules[last].y0 < 2 && part.x0-rules[last].x1 < 6 {
			rules[last] = rules[last].union(part)
			continue
		}
		rules = append(rules, part)
	}
	return rules
}
