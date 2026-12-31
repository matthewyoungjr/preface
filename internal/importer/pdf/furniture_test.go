package pdf

import (
	"fmt"
	"strings"
	"testing"
)

func fullPage() *sheet {
	return new(sheet).lines(520, prose...).lines(460, prose...)
}

func textOf(t *testing.T, sheets ...*sheet) string {
	t.Helper()
	result, _ := convertFile(t, writePDF(t, sheets...))
	var text strings.Builder
	for _, block := range blocksOf(result) {
		text.WriteString(block.Text + "\n")
	}
	return text.String()
}

func TestHeadersAndFootersAreRemoved(t *testing.T) {
	chapters := []string{"The Harbour", "The Bay", "The Long Way Home"}
	tests := []struct {
		name string
		// header returns the header of a page, which counts from 0.
		header func(page int) string
	}{
		{"same on all pages", func(int) string { return "A Book of Boats" }},
		{"other on left and right pages", func(page int) string {
			if page%2 == 0 {
				return fmt.Sprintf("%d A Book of Boats", page+1)
			}
			return fmt.Sprintf("Old Harbours %d", page+1)
		}},
		{"new for each chapter", func(page int) string { return chapters[page/6] }},
		{"new on one page", func(page int) string {
			if page == 9 {
				return "A Title of One Page"
			}
			return "A Book of Boats"
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var sheets []*sheet
			for page := range 18 {
				sheets = append(sheets, fullPage().text("Serif", 9, 50, 570, test.header(page)).text("Serif", 10, 195, 30, fmt.Sprint(page+1)))
			}
			text := textOf(t, sheets...)
			for page := range 18 {
				if header := test.header(page); strings.Contains(text, header) {
					t.Errorf("%q is in the text", header)
				}
			}
			if strings.ContainsAny(text, "0123456789") {
				t.Error("a page number is in the text")
			}
		})
	}
}

func TestTextAtTheEdgeOfAPageStays(t *testing.T) {
	var sheets []*sheet
	for page := range 40 {
		sheets = append(sheets, fullPage().text("Serif", 9, 50, 570, "A Book of Boats").text("Serif", 10, 195, 30, fmt.Sprint(page+1)))
	}
	// Seven pages end with the same words at the same height, so the place looks like a footer.
	for page := range 7 {
		sheets[page].text("Serif", 10, 50, 60, "Exercises")
	}
	sheets[20].text("Serif", 10, 50, 60, "You should see something like this:")
	sheets[25].text("Serif", 10, 50, 60, "1984")
	text := textOf(t, sheets...)
	if count := strings.Count(text, "Exercises"); count != 7 {
		t.Errorf("%d of 7 lines stay", count)
	}
	for _, line := range []string{"You should see something like this:", "1984"} {
		if !strings.Contains(text, line) {
			t.Errorf("%q is lost", line)
		}
	}
}
