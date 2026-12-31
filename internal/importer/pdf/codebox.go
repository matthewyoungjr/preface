package pdf

import "slices"

// isCodeBox is true for code with only a frame or a background. Any other shape makes it a drawing.
func (c *pageConverter) isCodeBox(box rect) bool {
	if !c.isMostlyCodeAndProse(box) {
		return false
	}
	paths := slices.DeleteFunc(slices.Clone(c.page.paths), func(path rect) bool { return !box.grow(1).containsCentre(path) })
	framed := hasSides(paths, box)
	return !slices.ContainsFunc(paths, func(path rect) bool {
		isFrame := framed && isOnEdge(path, box)
		return !isFrame && !c.isBackground(path, box)
	})
}

// isMostlyCodeAndProse is false without code, because a table can have the same shapes.
func (c *pageConverter) isMostlyCodeAndProse(box rect) bool {
	rows, code, prose := 0, 0, 0
	for _, r := range c.page.rows {
		if !box.containsCentre(r.box) {
			continue
		}
		rows++
		switch {
		case r.isFixed():
			code++
		case c.book.isProse(r.line):
			prose++
		}
	}
	return code > 0 && 2*(code+prose) >= rows
}

// edgeWidth is how far a line of a frame can be from the edge of the frame.
const edgeWidth = 2

// hasSides tells a frame from a table that has only horizontal rules.
func hasSides(paths []rect, box rect) bool {
	left := slices.ContainsFunc(paths, func(path rect) bool { return path.x1 < box.x0+edgeWidth })
	right := slices.ContainsFunc(paths, func(path rect) bool { return path.x0 > box.x1-edgeWidth })
	return left && right
}

func isOnEdge(path, box rect) bool {
	return path.x1 < box.x0+edgeWidth || path.x0 > box.x1-edgeWidth ||
		path.y1 < box.y0+edgeWidth || path.y0 > box.y1-edgeWidth
}

// isBackground finds a bar as wide as the box, or a mark behind letters of one line. A thin line is not a background.
func (c *pageConverter) isBackground(path, box rect) bool {
	if path.height() < 5 || path.width() < 3 {
		return false
	}
	if path.width() > box.width()-4 {
		return true
	}
	return path.height() < 2*c.book.bodySize && slices.ContainsFunc(c.page.glyphs, func(g glyph) bool {
		return !isBlank(g) && path.containsCentre(g.box)
	})
}
