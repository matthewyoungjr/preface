package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// filled has text down to a height of 170 points, so a listing below it ends the page.
func filled() *sheet {
	s := new(sheet)
	for y := 520.0; y > 170; y -= 60 {
		s.lines(y, prose...)
	}
	return s
}

func TestListingsOverTwoPages(t *testing.T) {
	first := []string{"func one() {", "    if ready {", "        start(1)"}
	rest := []string{"        wait(2)", "    }", "}"}
	other := []string{"SELECT name", "FROM books", "WHERE id = 1;"}
	joined := "func one() {\n    if ready {\n        start(1)\n        wait(2)\n    }\n}"
	apart := []string{"func one() {\n    if ready {\n        start(1)", "SELECT name\nFROM books\nWHERE id = 1;"}
	tests := []struct {
		name          string
		first, second *sheet
		want          []string
	}{
		{"one listing", filled().code(120, first...), new(sheet).code(560, rest...), []string{joined}},
		{"header and page number between", filled().code(120, first...),
			new(sheet).text("Serif", 9, 50, 580, "A Book of Boats").code(550, rest...), []string{joined}},
		{"caption between", filled().code(120, first...), new(sheet).text("Bold", 10, 50, 560, "Listing 2. A query").code(540, other...), apart},
		{"first one ends in the middle of the page", fullPage().code(400, first...), new(sheet).code(560, other...), apart},
		{"numbers start again", filled().numbered(120, 1, first...), new(sheet).numbered(560, 1, other...), apart},
		{"only the second one has numbers", filled().code(120, first...), new(sheet).numbered(560, 1, other...), apart},
		{"below each other", fullPage().numbered(400, 1, first...).numbered(352, 1, other...), new(sheet), apart},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sheets := []*sheet{filled().lines(100, prose...), test.first, test.second.lines(460, prose...)}
			for range 8 {
				sheets = append(sheets, filled().lines(100, prose...))
			}
			for i, s := range sheets {
				if i != 1 && i != 2 {
					s.text("Serif", 9, 50, 580, "A Book of Boats")
				}
				s.text("Serif", 10, 195, 30, fmt.Sprint(i+1))
			}
			if listings := listingsOf(t, sheets...); !slices.Equal(listings, test.want) {
				t.Errorf("got %q", listings)
			}
		})
	}
}

func TestInlineCodeEndsAParagraph(t *testing.T) {
	page := filled().lines(120, "There is a way to register such a handler in this book of boats, and you call").
		text("Code", 9, 54, 105, "register(handler)").text("Serif", 10, 146, 105, ".")
	result, _ := convertFile(t, writePDF(t, page, filled()))
	block := findText(t, blocksOf(result), "There is a way")
	if want := "and you call register(handler)."; !strings.HasSuffix(block.Text, want) {
		t.Errorf("got %q, want the end %q", block.Text, want)
	}
}

func TestEmptyLineAtAPageBreak(t *testing.T) {
	start := []string{"func one() {", "    start(1)"}
	rest := []string{"    wait(2)", "}"}
	var sheets []*sheet
	for range 3 {
		sheets = append(sheets, filled().code(108, start...), new(sheet).code(560, rest...).lines(460, prose...))
	}
	sheets = append(sheets, filled().code(108, start...), new(sheet).code(548, rest...).lines(460, prose...))
	want := "func one() {\n    start(1)\n    wait(2)\n}"
	wantEmpty := "func one() {\n    start(1)\n\n    wait(2)\n}"
	if listings := listingsOf(t, sheets...); !slices.Equal(listings, []string{want, want, want, wantEmpty}) {
		t.Errorf("got %q", listings)
	}
}
