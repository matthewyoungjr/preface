package main

import (
	"slices"

	"github.com/klippa-app/go-pdfium/requests"
)

func cropOf(area rect) *requests.RenderPageCrop {
	return &requests.RenderPageCrop{X: area.x0, Y: area.y0, Width: area.width(), Height: area.height()}
}

// isScan is true when one image covers the page. Any text then comes from text recognition.
func (p *page) isScan() bool {
	return slices.ContainsFunc(p.images, func(r rect) bool {
		return r.width()*r.height() > 0.7*p.box.width()*p.box.height()
	})
}

// findFigures collects images, embedded drawings and dense groups of lines.
func findFigures(p *page) []rect {
	var found []rect
	for _, r := range append(slices.Clone(p.images), p.forms...) {
		if r.width() > 40 && r.height() > 30 && r.width()*r.height() < 0.7*p.box.width()*p.box.height() {
			found = append(found, r)
		}
	}
	return mergeRects(append(found, findDrawings(p)...), 6)
}

// findDrawings groups paths that touch. A frame or a table rule alone is not a drawing.
func findDrawings(p *page) []rect {
	const fewest = 10
	var groups []rect
	var counts []int
	for _, path := range p.paths {
		if path.width()*path.height() > 0.6*p.box.width()*p.box.height() || isInlineMark(path) {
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

func mergeRects(rects []rect, distance float64) []rect {
	var merged []rect
	for _, r := range rects {
		for i := 0; i < len(merged); {
			if !merged[i].grow(distance).overlaps(r) {
				i++
				continue
			}
			r = r.union(merged[i])
			merged = slices.Delete(merged, i, i+1)
			i = 0
		}
		merged = append(merged, r)
	}
	return merged
}
