package main

import (
	"math"
	"regexp"
	"slices"
)

var (
	digits     = regexp.MustCompile(`\d+`)
	pageNumber = regexp.MustCompile(`^[-–—\s]*(\d{1,4}|[ivxlcdm]{1,7})[-–—\s]*$`)
)

// removeFurniture deletes running headers, footers and page numbers. It returns how many rows it removed.
func removeFurniture(pages []*page) int {
	known := furnitureHeights(pages)
	removed := 0
	for i, p := range pages {
		edges := edgeRows(p)
		before := len(p.rows)
		// The rows are compared with the full page, so filter a copy.
		kept := slices.DeleteFunc(slices.Clone(p.rows), func(r row) bool {
			isEdge := slices.ContainsFunc(edges, func(e row) bool { return e.box == r.box })
			return isEdge && isFurniture(pages, i, r, known[height(r)])
		})
		p.rows = kept
		removed += before - len(kept)
	}
	return removed
}

// furnitureHeights counts how often each height holds a page number or a repeated text.
func furnitureHeights(pages []*page) map[float64]int {
	known := map[float64]int{}
	for i, p := range pages {
		for _, r := range edgeRows(p) {
			if pageNumber.MatchString(r.plain()) || repeatsNearby(pages, i, r) {
				known[height(r)]++
			}
		}
	}
	return known
}

// A place that holds headers on many pages holds one here too, even if its text is new.
func isFurniture(pages []*page, index int, r row, seen int) bool {
	outside := isOutside(pages[index], r)
	if pageNumber.MatchString(r.plain()) && outside {
		return true
	}
	return !r.isFixed() && seen >= 6 && (outside || repeatsNearby(pages, index, r))
}

func height(r row) float64 { return math.Round(r.baseline/2) * 2 }

// edgeRows returns the two highest and the two lowest rows.
func edgeRows(p *page) []row {
	rows := slices.Clone(p.rows)
	slices.SortFunc(rows, func(a, b row) int { return int(math.Copysign(1, a.baseline-b.baseline)) })
	if len(rows) <= 4 {
		return rows
	}
	return append(rows[:2:2], rows[len(rows)-2:]...)
}

// isOutside checks for a clear gap between the row and the rest of the text.
func isOutside(p *page, r row) bool {
	above, below := math.Inf(1), math.Inf(1)
	for _, other := range p.rows {
		switch gap := other.baseline - r.baseline; {
		case gap > 2:
			below = min(below, gap)
		case gap < -2:
			above = min(above, -gap)
		}
	}
	atTop := r.baseline < p.box.height()/2
	if atTop {
		return below > 1.5*r.size
	}
	return above > 1.5*r.size
}

func repeatsNearby(pages []*page, index int, r row) bool {
	text := digits.ReplaceAllString(r.plain(), "#")
	if len(text) < 4 || r.isFixed() {
		return false
	}
	for i := max(0, index-4); i < min(len(pages), index+5); i++ {
		if i == index {
			continue
		}
		for _, other := range edgeRows(pages[i]) {
			if math.Abs(other.baseline-r.baseline) < 3 && digits.ReplaceAllString(other.plain(), "#") == text {
				return true
			}
		}
	}
	return false
}
