package pdf

import (
	"cmp"
	"math"
	"regexp"
	"slices"
)

var (
	digits     = regexp.MustCompile(`\d+`)
	pageNumber = regexp.MustCompile(`^[-–—\s]*(\d{1,4}|[ivxlcdm]{1,7})[-–—\s]*$`)
)

// edgeLine is one of the highest or lowest lines of a page, where headers and page numbers are.
type edgeLine struct {
	line
	index int
	// pattern is the text without its numbers, so "Page 1" and "Page 2" are equal.
	pattern string
	// outside is true when a clear gap separates the line from the text.
	outside bool
}

// findFurniture finds running headers, footers and page numbers.
func findFurniture(pages []surveyPage) []map[int]bool {
	edges := make([][]edgeLine, len(pages))
	for i, p := range pages {
		edges[i] = edgeLines(p)
	}
	known := countHeights(edges)
	found := make([]map[int]bool, len(pages))
	for i := range edges {
		found[i] = map[int]bool{}
		for _, e := range edges[i] {
			if isFurniture(edges, i, e, known[height(e)]) {
				found[i][e.index] = true
			}
		}
	}
	return found
}

// countHeights counts how often each height holds a page number or a repeated text.
func countHeights(edges [][]edgeLine) map[float64]int {
	counts := map[float64]int{}
	for i := range edges {
		for _, e := range edges[i] {
			if pageNumber.MatchString(e.text) || repeatsNearby(edges, i, e) {
				counts[height(e)]++
			}
		}
	}
	return counts
}

func height(e edgeLine) float64 { return math.Round(e.baseline/2) * 2 }

// A place that holds headers on many pages holds one here too, even if its text is new.
func isFurniture(edges [][]edgeLine, page int, e edgeLine, seen int) bool {
	if pageNumber.MatchString(e.text) && e.outside {
		return true
	}
	return !e.isFixed() && seen >= 6 && (e.outside || repeatsNearby(edges, page, e))
}

// edgeLines returns the two highest and the two lowest lines.
func edgeLines(p surveyPage) []edgeLine {
	lines := make([]edgeLine, len(p.lines))
	for i, l := range p.lines {
		lines[i] = edgeLine{line: l, index: i}
	}
	slices.SortStableFunc(lines, func(a, b edgeLine) int { return cmp.Compare(a.baseline, b.baseline) })
	if len(lines) > 4 {
		lines = append(lines[:2:2], lines[len(lines)-2:]...)
	}
	for i := range lines {
		lines[i].pattern = digits.ReplaceAllString(lines[i].text, "#")
		lines[i].outside = isOutside(p, lines[i].line)
	}
	return lines
}

func isOutside(p surveyPage, l line) bool {
	above, below := math.Inf(1), math.Inf(1)
	for _, other := range p.lines {
		switch gap := other.baseline - l.baseline; {
		case gap > 2:
			below = min(below, gap)
		case gap < -2:
			above = min(above, -gap)
		}
	}
	if l.baseline < p.box.height()/2 {
		return below > 1.5*l.size
	}
	return above > 1.5*l.size
}

func repeatsNearby(edges [][]edgeLine, page int, e edgeLine) bool {
	if len(e.pattern) < 4 || e.isFixed() {
		return false
	}
	for i := max(0, page-4); i < min(len(edges), page+5); i++ {
		if i == page {
			continue
		}
		for _, other := range edges[i] {
			if math.Abs(other.baseline-e.baseline) < 3 && other.pattern == e.pattern {
				return true
			}
		}
	}
	return false
}
