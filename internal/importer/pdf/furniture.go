package pdf

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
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

// furniturePlaces are the heights on the page that hold page numbers or running headers and footers.
type furniturePlaces struct{ numbers, texts map[float64]bool }

// findFurniture finds running headers, footers and page numbers. When it is not sure, the line stays in the text.
func findFurniture(pages []surveyPage) []map[int]bool {
	edges := make([][]edgeLine, len(pages))
	for i, p := range pages {
		edges[i] = edgeLines(p)
	}
	places := furniturePlaces{numbers: numberPlaces(edges), texts: textPlaces(edges)}
	found := make([]map[int]bool, len(pages))
	for i := range edges {
		found[i] = map[int]bool{}
		for _, e := range edges[i] {
			if places.hold(e, repeatsNearby(edges, i, e)) {
				found[i][e.index] = true
			}
		}
	}
	return found
}

// numberPlaces finds the heights where numbers count up with the pages. The line numbers of a listing do not.
func numberPlaces(edges [][]edgeLine) map[float64]bool {
	const fewest = 3
	type series struct {
		height float64
		offset int
	}
	counts := map[series]int{}
	places := map[float64]bool{}
	for page := range edges {
		for _, e := range edges[page] {
			number, err := strconv.Atoi(digits.FindString(e.text))
			if err != nil || !pageNumber.MatchString(e.text) {
				continue
			}
			s := series{height(e), number - page}
			counts[s]++
			if counts[s] >= fewest {
				places[s.height] = true
			}
		}
	}
	return places
}

// textPlaces finds the heights that hold a repeated text on a large part of the pages.
// Text that repeats on a few pages, such as "Exercises", can be part of the book.
func textPlaces(edges [][]edgeLine) map[float64]bool {
	const fewest = 6
	counts := map[float64]int{}
	places := map[float64]bool{}
	for page := range edges {
		for _, e := range edges[page] {
			if repeatsNearby(edges, page, e) {
				counts[height(e)]++
			}
		}
	}
	for height, count := range counts {
		places[height] = count >= fewest && count*4 >= len(edges)
	}
	return places
}

func height(e edgeLine) float64 { return math.Round(e.baseline/2) * 2 }

// hold is true for a line that is furniture. A header that is new on this page counts too, when a gap separates it from the text.
func (p furniturePlaces) hold(e edgeLine, repeats bool) bool {
	if e.outside && p.numbers[height(e)] && pageNumber.MatchString(e.text) {
		return true
	}
	return p.texts[height(e)] && !e.isFixed() && (e.outside || repeats)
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
