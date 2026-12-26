package pdf

import "slices"

// rect uses points, with y growing down the page.
type rect struct{ x0, y0, x1, y1 float64 }

func (r rect) width() float64  { return r.x1 - r.x0 }
func (r rect) height() float64 { return r.y1 - r.y0 }
func (r rect) area() float64   { return r.width() * r.height() }

func (r rect) union(o rect) rect {
	return rect{min(r.x0, o.x0), min(r.y0, o.y0), max(r.x1, o.x1), max(r.y1, o.y1)}
}

func (r rect) grow(by float64) rect { return rect{r.x0 - by, r.y0 - by, r.x1 + by, r.y1 + by} }

func (r rect) overlaps(o rect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

func (r rect) containsCentre(o rect) bool {
	x, y := (o.x0+o.x1)/2, (o.y0+o.y1)/2
	return x > r.x0 && x < r.x1 && y > r.y0 && y < r.y1
}

func unionOf(rects []rect) rect {
	box := rects[0]
	for _, r := range rects[1:] {
		box = box.union(r)
	}
	return box
}

// rectGroup is the area of some rects that are close together.
type rectGroup struct {
	rect
	count int
}

// groupRects joins the rects that are closer than distance.
func groupRects(rects []rect, distance float64) []rectGroup {
	var groups []rectGroup
	for _, r := range rects {
		joined := rectGroup{rect: r, count: 1}
		for i := 0; i < len(groups); {
			if !groups[i].grow(distance).overlaps(joined.rect) {
				i++
				continue
			}
			joined.rect, joined.count = joined.union(groups[i].rect), joined.count+groups[i].count
			groups = slices.Delete(groups, i, i+1)
			// The larger area can now touch one that it missed before.
			i = 0
		}
		groups = append(groups, joined)
	}
	return groups
}
