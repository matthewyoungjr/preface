package pdf

import (
	"cmp"
	"math"
	"regexp"
	"slices"
)

// figure is a part of the page that stays an image, with its caption.
type figure struct {
	box     rect
	caption []row
}

var (
	captionStart = regexp.MustCompile(`^(Figure|Fig\.|Table|Listing|Algorithm|Example|Diagram)\s+[\dA-Z]+([.-]\d+)*`)
	captionMark  = regexp.MustCompile(`^(Figure|Fig\.|Table|Listing|Algorithm|Example|Diagram)\s+[\dA-Z]+([.-]\d+)*[.:]\s`)
	pictured     = regexp.MustCompile(`^(Figure|Fig\.|Table|Diagram)`)
	tableName    = regexp.MustCompile(`^Table`)
)

// takeFigures removes the figures and tables of the page from its rows.
func (c *pageConverter) takeFigures(rows []row) (left []row, figures []figure) {
	for i := 0; i < len(rows); i++ {
		if !c.isCaption(rows[i]) || !pictured.MatchString(rows[i].text) {
			continue
		}
		end := i + 1
		for end < len(rows) && continuesCaption(rows[end-1], rows[end]) {
			end++
		}
		if box, ok := c.regionOf(rows, i, end); ok {
			figures = append(figures, figure{box: box, caption: rows[i:end:end]})
		}
		i = end - 1
	}
	figures = c.addUnnamed(rows, figures)
	left = slices.DeleteFunc(slices.Clone(rows), func(r row) bool {
		return slices.ContainsFunc(figures, func(f figure) bool {
			isCaption := slices.ContainsFunc(f.caption, func(l row) bool { return l.box == r.box })
			return isCaption || f.box.containsCentre(r.box)
		})
	})
	return left, figures
}

// isCaption tells a caption from a sentence that starts with "Figure 1".
func (c *pageConverter) isCaption(r row) bool {
	if !captionStart.MatchString(r.text) {
		return false
	}
	otherStyle := r.mainFont() != c.book.body || math.Abs(r.size-c.book.bodySize) > 0.3
	return otherStyle || captionMark.MatchString(r.text)
}

func continuesCaption(previous, next row) bool {
	gap := next.baseline - previous.baseline
	sameStyle := next.mainFont() == previous.mainFont() && math.Abs(next.size-previous.size) < 0.3
	return sameStyle && next.column == previous.column && gap > 0 && gap < 1.5*next.size
}

// regionOf finds what the caption in rows[start:end] belongs to. Tables have their caption above, figures below.
func (c *pageConverter) regionOf(rows []row, start, end int) (rect, bool) {
	if tableName.MatchString(rows[start].text) {
		if box, ok := c.tableBelow(rows, end); ok {
			return box, true
		}
	}
	above, below := c.bandAbove(rows, start), c.bandBelow(rows, end)
	if box, ok := c.objectsIn(rows, above); ok {
		return box, true
	}
	return c.objectsIn(rows, below)
}

// bandAbove is the space between the caption and the text before it.
func (c *pageConverter) bandAbove(rows []row, caption int) rect {
	band := c.columnBox(rows[caption].column)
	band.y1 = rows[caption].box.y0
	for i := caption - 1; i >= 0 && rows[i].column == rows[caption].column; i-- {
		if c.isText(rows[i]) {
			band.y0 = rows[i].box.y1
			break
		}
	}
	return band
}

func (c *pageConverter) bandBelow(rows []row, next int) rect {
	last := rows[next-1]
	band := c.columnBox(last.column)
	band.y0 = last.box.y1
	for _, r := range rows[next:] {
		if r.column != last.column {
			break
		}
		if c.isText(r) {
			band.y1 = r.box.y0
			break
		}
	}
	return band
}

func (c *pageConverter) columnBox(column int) rect {
	box, middle := c.page.box, (c.page.box.x0+c.page.box.x1)/2
	switch column {
	case 1:
		box.x1 = middle
	case 2:
		box.x0 = middle
	}
	return box
}

// isText is true for a row that cannot be a label in a figure.
func (c *pageConverter) isText(r row) bool {
	return r.isFixed() || r.mainFont() == c.book.body && c.book.isProse(r.line) || c.isCaption(r) || c.titles.has(r.text)
}

// objectsIn joins the drawings and images in a band, with the labels that touch them.
func (c *pageConverter) objectsIn(rows []row, band rect) (rect, bool) {
	var box rect
	found := false
	for _, object := range c.objects() {
		if !band.grow(1).containsCentre(object) || object.height() > band.height()+8 || isInlineMark(object) {
			continue
		}
		if !found {
			box, found = object, true
			continue
		}
		box = box.union(object)
	}
	if !found || box.width() < 40 || box.height() < 20 {
		return rect{}, false
	}
	box = c.addLabels(box, rows, band)
	return rect{box.x0, max(box.y0, band.y0), box.x1, min(box.y1, band.y1)}, true
}

func (c *pageConverter) objects() []rect {
	return slices.Concat(c.page.images, c.page.forms, c.page.paths)
}

// addLabels adds the rows that are close to a figure and are not running text.
func (c *pageConverter) addLabels(box rect, rows []row, band rect) rect {
	for changed := true; changed; {
		changed = false
		for _, r := range rows {
			if c.isText(r) || !band.containsCentre(r.box) || !box.grow(c.book.bodySize).overlaps(r.box) {
				continue
			}
			if larger := box.union(r.box); larger != box {
				box, changed = larger, true
			}
		}
	}
	return box
}

// addUnnamed adds the images, drawings and tables that have no caption.
func (c *pageConverter) addUnnamed(rows []row, figures []figure) []figure {
	named := figures
	isNamed := func(box rect) bool {
		return slices.ContainsFunc(named, func(f figure) bool { return f.box.grow(4).overlaps(box) })
	}
	var found []rect
	for i := range rows {
		if box, ok := c.tableBelow(rows, i); ok && !isNamed(box) {
			found = append(found, box)
		}
	}
	for _, box := range append(findImages(c.page), findDrawings(c.page)...) {
		if !isNamed(box) {
			found = append(found, c.addLabels(box, rows, box.grow(2*c.book.bodySize)))
		}
	}
	for _, box := range mergeRects(found, 6) {
		figures = append(figures, figure{box: box})
	}
	return figures
}

func findImages(p *page) []rect {
	var found []rect
	for _, r := range slices.Concat(p.images, p.forms) {
		if r.width() > 40 && r.height() > 30 && r.area() < 0.7*p.box.area() {
			found = append(found, r)
		}
	}
	return found
}

// findDrawings groups paths that touch. A frame or a table rule alone is not a drawing.
func findDrawings(p *page) []rect {
	const fewest = 10
	var groups []rect
	var counts []int
	for _, path := range p.paths {
		if path.area() > 0.6*p.box.area() || isInlineMark(path) {
			continue
		}
		merged, count := path, 1
		for i := 0; i < len(groups); {
			if !groups[i].grow(8).overlaps(merged) {
				i++
				continue
			}
			merged, count = merged.union(groups[i]), count+counts[i]
			groups, counts = slices.Delete(groups, i, i+1), slices.Delete(counts, i, i+1)
			i = 0
		}
		groups, counts = append(groups, merged), append(counts, count)
	}
	var found []rect
	for i, group := range groups {
		if counts[i] >= fewest && group.height() > 30 && group.width() > 40 {
			found = append(found, group)
		}
	}
	return found
}

// isInlineMark finds underlines and the backgrounds of inline code.
func isInlineMark(r rect) bool { return r.height() < 16 && r.width() < 90 && r.width() > 3*r.height() }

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

// rulesFrom returns the wide lines and bars below a height, from top to bottom. The parts of a broken line are joined.
func (c *pageConverter) rulesFrom(y float64) []rect {
	var parts []rect
	for _, path := range c.page.paths {
		if path.y0 >= y && path.height() < 3*c.book.lineSpacing && path.width() > 3*path.height() {
			parts = append(parts, path)
		}
	}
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
	return slices.DeleteFunc(rules, func(r rect) bool { return r.width() < 100 })
}
