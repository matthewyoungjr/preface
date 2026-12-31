package pdf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
)

func (s *sheet) box(gray, x, y, width, height float64) *sheet {
	fmt.Fprintf(s, "q %g g %g %g %g %g re f Q\n", gray, x, y, width, height)
	return s
}

var listing = []string{
	"func total(boats []Boat) int {", "sum := 0", "for _, boat := range boats {", "sum += boat.Length", "}", "return sum",
	"}", "func main() {", "fmt.Println(total(fleet))", "fmt.Println(len(fleet))", "}",
}

// lineBoxes draws a box behind each line of the listing, or a part of a line.
func (s *sheet) lineBoxes(gray, x, width, height float64) *sheet {
	for i := range listing {
		s.box(gray, x, 416-12*float64(i), width, height)
	}
	return s
}

func bars(s *sheet) *sheet { return s.lineBoxes(0.95, 50, 300, 12) }

// frame draws the two sides in short pieces, as some books do.
func frame(s *sheet) *sheet {
	return s.lineBoxes(0, 50, 0.5, 12).lineBoxes(0, 350, 0.5, 12).box(0, 50, 428, 300, 0.5).box(0, 50, 296, 300, 0.5)
}

func inlineMarks(s *sheet) *sheet { return s.lineBoxes(0.9, 59, 24, 11) }

// rules is a table with a rule above and below, and code in its cells.
func rules(s *sheet) *sheet {
	return inlineMarks(s).box(0, 50, 428, 300, 1).box(0, 50, 294, 300, 1)
}

func grid(s *sheet) *sheet {
	return frame(s).lineBoxes(0, 50, 300, 0.5).box(0, 200, 296, 0.5, 132)
}

// tallBoxes has letters in every box, but each box is taller than a line.
func tallBoxes(s *sheet) *sheet {
	for i := range listing {
		s.box(0.8, 55+10*float64(i%2), 296+10*float64(i), 285, 32)
	}
	return s
}

func chart(s *sheet) *sheet {
	for i := range listing {
		s.box(0.8, 55+26*float64(i), 296, 20, 34+10*float64(i))
	}
	return s
}

func arrows(s *sheet) *sheet {
	return bars(s).box(0, 340, 310, 0.5, 100).box(0, 300, 310, 40, 0.5)
}

// kindsOf counts the listings and the pictures.
func kindsOf(b book.Book) (listings, pictures int) {
	for _, block := range blocksOf(b) {
		switch block.Kind {
		case book.Code:
			listings++
		case book.Image:
			pictures++
		}
	}
	return listings, pictures
}

func TestCodeWithABackgroundIsText(t *testing.T) {
	for name, draw := range map[string]func(*sheet) *sheet{
		"one bar for each line": bars, "frame in pieces": frame, "marks behind words": inlineMarks,
	} {
		t.Run(name, func(t *testing.T) {
			page := draw(new(sheet).lines(500, prose...)).code(419, listing...).lines(240, prose...)
			result, _ := convertFile(t, writePDF(t, page))
			if listings, pictures := kindsOf(result); listings != 1 || pictures != 0 {
				t.Fatalf("got %d listings and %d pictures", listings, pictures)
			}
			if got := findText(t, blocksOf(result), listing[0]).Text; strings.Count(got, "\n")+1 != len(listing) {
				t.Errorf("listing = %q", got)
			}
		})
	}
}

func TestDrawingWithCodeIsAPicture(t *testing.T) {
	for name, draw := range map[string]func(*sheet) *sheet{
		"table with rules": rules, "table with a grid": grid, "chart": chart, "boxes taller than a line": tallBoxes, "lines across the code": arrows,
	} {
		t.Run(name, func(t *testing.T) {
			page := draw(new(sheet).lines(500, prose...)).code(419, listing...).lines(240, prose...)
			result, _ := convertFile(t, writePDF(t, page))
			if listings, pictures := kindsOf(result); listings != 0 || pictures != 1 {
				t.Errorf("got %d listings and %d pictures", listings, pictures)
			}
		})
	}
}

func TestFrameWithoutCodeIsAPicture(t *testing.T) {
	page := frame(new(sheet).lines(500, prose...)).lines(419, prose...).lines(240, prose...)
	result, _ := convertFile(t, writePDF(t, page))
	if _, pictures := kindsOf(result); pictures != 1 {
		t.Errorf("got %d pictures", pictures)
	}
}
