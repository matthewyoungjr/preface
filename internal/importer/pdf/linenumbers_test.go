package pdf

import (
	"fmt"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
)

// code writes a listing in 9 points, one line every 12 points.
func (s *sheet) code(y float64, lines ...string) *sheet {
	for i, line := range lines {
		if line != "" {
			s.text("Code", 9, 60, y-12*float64(i), line)
		}
	}
	return s
}

// numbered writes a listing with small line numbers to the left of it.
func (s *sheet) numbered(y float64, first int, lines ...string) *sheet {
	for i := range lines {
		number := fmt.Sprint(first + i)
		s.text("Serif", 5, 50-2.5*float64(len(number)), y-12*float64(i), number)
	}
	return s.code(y, lines...)
}

func listingsOf(t *testing.T, sheets ...*sheet) []string {
	t.Helper()
	result, _ := convertFile(t, writePDF(t, sheets...))
	var listings []string
	for _, block := range blocksOf(result) {
		if block.Kind == book.Code {
			listings = append(listings, block.Text)
		}
	}
	return listings
}

func TestLineNumbersAreRemoved(t *testing.T) {
	listings := listingsOf(t,
		fullPage().numbered(110, 8, "func one() {", "    if ready {", "", "        start(1)", "    }"),
		new(sheet).numbered(560, 13, "", "    stop()", "}").lines(460, prose...))
	want := "func one() {\n    if ready {\n\n        start(1)\n    }\n\n    stop()\n}"
	if len(listings) != 1 || listings[0] != want {
		t.Errorf("got %q", listings)
	}
}

func TestOtherNumbersStay(t *testing.T) {
	tests := []struct {
		name string
		page *sheet
		want string
	}{
		{"program output", fullPage().code(300, "1  Gull", "2  Heron", "3  Tern"), "1  Gull\n2  Heron\n3  Tern"},
		{"part of the code", fullPage().code(300, "1 + count", "2 + count", "3 + count"), "1 + count\n2 + count\n3 + count"},
		{"numbers that do not rise by one", fullPage().
			text("Serif", 5, 45, 300, "10").text("Serif", 5, 45, 288, "20").text("Serif", 5, 45, 276, "30").
			code(300, "raise(the, sail)", "leave(the, harbour)", "watch(the, weather)"),
			"10 raise(the, sail)\n20 leave(the, harbour)\n30 watch(the, weather)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			listings := listingsOf(t, test.page, fullPage())
			if len(listings) != 1 || listings[0] != test.want {
				t.Errorf("got %q, want %q", listings, test.want)
			}
		})
	}
}
