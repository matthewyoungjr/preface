package pdf

import (
	"math"
	"regexp"
	"slices"

	"github.com/matthewyoungjr/preface/internal/book"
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
	objects := slices.DeleteFunc(c.objects(), func(o rect) bool {
		return !band.grow(1).containsCentre(o) || o.height() > band.height()+8 || isInlineMark(o)
	})
	if len(objects) == 0 {
		return rect{}, false
	}
	box := unionOf(objects)
	if box.width() < 40 || box.height() < 20 {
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
	for _, box := range append(findImages(c.page), c.findDrawings()...) {
		if !isNamed(box) {
			found = append(found, c.addLabels(box, rows, box.grow(2*c.book.bodySize)))
		}
	}
	for _, group := range groupRects(found, 6) {
		figures = append(figures, figure{box: group.rect})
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

// findDrawings groups paths that touch. A frame, a table rule or a listing is not a drawing.
func (c *pageConverter) findDrawings() []rect {
	const fewest = 10
	paths := slices.DeleteFunc(slices.Clone(c.page.paths), func(path rect) bool {
		return path.area() > 0.6*c.page.box.area() || isInlineMark(path)
	})
	var found []rect
	for _, group := range groupRects(paths, 8) {
		isLarge := group.count >= fewest && group.height() > 30 && group.width() > 40
		if isLarge && !c.isCodeBox(group.rect) {
			found = append(found, group.rect)
		}
	}
	return found
}

// isInlineMark finds underlines and the backgrounds of inline code.
func isInlineMark(r rect) bool { return r.height() < 16 && r.width() < 90 && r.width() > 3*r.height() }

// insertFigure puts a figure before the first block that starts below its top edge.
func (c *pageConverter) insertFigure(f figure) {
	saved, err := c.pictures.save(c.page, f.box.grow(3))
	if err != nil {
		c.fail(err)
		return
	}
	if saved == nil {
		return
	}
	d := draft{kind: book.Image, page: c.page.number, region: f.box}
	for _, r := range f.caption {
		d.rows = append(d.rows, draftRow{row: r, page: c.page.number})
	}
	image := saved.html(d.captionText(c.book), c.book.bodySize)
	caption := ""
	if len(d.rows) > 0 {
		c.addSymbolPictures(f.caption)
		paragraph := c.book.newParagraph(d.rows)
		paragraph.plain = true
		caption = "<figcaption>" + paragraph.html() + "</figcaption>"
	}
	// The reader can enlarge a figure. An icon has nothing more to show.
	isIcon := caption == "" && f.box.width() < 8*c.book.bodySize
	d.html = image
	if !isIcon {
		d.html = "<figure>" + image + caption + "</figure>"
	}
	c.drafts = slices.Insert(c.drafts, c.placeFor(f.box), d)
}

func (c *pageConverter) placeFor(box rect) int {
	after := 0
	for i, d := range c.drafts {
		sameColumn := d.region.x0 < box.x1 && d.region.x1 > box.x0
		if sameColumn && d.region.y0 > box.y0 {
			return i
		}
		if sameColumn {
			after = i + 1
		}
	}
	if after == 0 {
		return len(c.drafts)
	}
	return after
}

func (c *pageConverter) addPicture(box rect, description string) {
	saved, err := c.pictures.save(c.page, box.grow(3))
	if err != nil {
		c.fail(err)
		return
	}
	if saved != nil {
		c.drafts = append(c.drafts, draft{
			kind: book.Image, page: c.page.number, region: box, html: saved.html(description, c.book.bodySize),
		})
	}
}
