package pdf

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer"
)

// sheet is the content of one test page, 400 by 600 points. Its fonts are Serif, Bold and Code.
type sheet struct{ strings.Builder }

func (s *sheet) text(font string, size, x, y float64, text string) *sheet {
	text = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(text)
	fmt.Fprintf(s, "BT /%s %g Tf %g %g Td (%s) Tj ET\n", font, size, x, y, text)
	return s
}

// lines writes prose in 10 points, one line every 14 points.
func (s *sheet) lines(y float64, lines ...string) *sheet {
	for i, line := range lines {
		s.text("Serif", 10, 50, y-14*float64(i), line)
	}
	return s
}

func (s *sheet) rule(y float64) *sheet {
	fmt.Fprintf(s, "50 %g 300 1 re f\n", y)
	return s
}

func writePDF(t *testing.T, sheets ...*sheet) string {
	t.Helper()
	var out bytes.Buffer
	var offsets []int
	object := func(content string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), content)
	}
	out.WriteString("%PDF-1.7\n")
	var kids strings.Builder
	for i := range sheets {
		fmt.Fprintf(&kids, "%d 0 R ", 6+2*i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(sheets), kids.String()))
	for _, name := range []string{"Times-Roman", "Times-Bold", "Courier"} {
		object("<< /Type /Font /Subtype /Type1 /BaseFont /" + name + " /Encoding /WinAnsiEncoding >>")
	}
	for i, s := range sheets {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents %d 0 R "+
			"/Resources << /Font << /Serif 3 0 R /Bold 4 0 R /Code 5 0 R >> >> >>", 7+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", s.Len(), s.String()))
	}
	start := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, start)
	path := filepath.Join(t.TempDir(), "test.pdf")
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func convertFile(t *testing.T, path string) (book.Book, string) {
	t.Helper()
	images := t.TempDir()
	result, err := Convert(t.Context(), engine, path, images, importer.DefaultLimits, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	return result, images
}

func blocksOf(b book.Book) []book.Block {
	var blocks []book.Block
	for _, section := range b.Sections {
		blocks = append(blocks, section.Blocks...)
	}
	return blocks
}

func findText(t *testing.T, blocks []book.Block, start string) book.Block {
	t.Helper()
	for _, block := range blocks {
		if strings.HasPrefix(block.Text, start) {
			return block
		}
	}
	t.Fatalf("no block starts with %q in %+v", start, blocks)
	return book.Block{}
}

// prose is a full paragraph, so the converter can learn the size and the margins of the text.
var prose = []string{
	"The harbour was quiet in the early morning, and the boats lay still in the",
	"grey water while the first light came slowly over the hills behind the old",
	"town where all the people were still asleep.",
}

func TestParagraphContinuesOnTheNextPage(t *testing.T) {
	path := writePDF(t,
		new(sheet).lines(500, prose...).lines(100,
			"She walked down to the pier with the letter in her hand and she looked for",
			"the boat that would take her over the bay before the weath-"),
		new(sheet).lines(500, "er turned, as it always did in that season of the year when the wind came", "from the north.").lines(400, prose...))
	result, _ := convertFile(t, path)
	block := findText(t, blocksOf(result), "She walked")
	if !strings.Contains(block.Text, "before the weather turned, as it") {
		t.Errorf("text = %q", block.Text)
	}
	if block.Page != 1 || len(block.PageStarts) != 1 {
		t.Fatalf("page %d, page starts %v", block.Page, block.PageStarts)
	}
	if rest := block.Text[block.PageStarts[0]:]; !strings.HasPrefix(rest, "er turned") {
		t.Errorf("the second page starts at %q", rest)
	}
}

func TestFootnotes(t *testing.T) {
	page := new(sheet).lines(500, prose...).lines(300, "Harbours are older than most towns")
	page.text("Serif", 6, 205, 304, "1").text("Serif", 10, 212, 300, "and it shows.")
	page.text("Serif", 8, 50, 80, "1 See the chapter on towns.").text("Serif", 8, 50, 66, "2 Nothing leads to this one.")
	result, _ := convertFile(t, writePDF(t, page, new(sheet).lines(500, prose...)))
	blocks := blocksOf(result)
	if text := findText(t, blocks, "Harbours"); !strings.Contains(text.HTML, `<sup><a data-note="n1-0" href="#n1-0">1</a></sup>`) {
		t.Errorf("mark = %s", text.HTML)
	}
	note := findText(t, blocks, "See the chapter")
	if note.Kind != book.Note || note.NoteKey != "n1-0" || note.HTML != "<p>See the chapter on towns.</p>" {
		t.Errorf("note = %+v", note)
	}
	if rest := findText(t, blocks, "2 Nothing"); rest.Kind != book.Text || rest.HTML != "<p><small>2 Nothing leads to this one.</small></p>" {
		t.Errorf("a note without a mark must stay in the text: %+v", rest)
	}
}

func TestListing(t *testing.T) {
	page := new(sheet).lines(500, prose...)
	for i, line := range []string{"func main() {", "    if ok {", "        run(1, 2)", "    }", "", "    stop()", "}"} {
		if line != "" {
			page.text("Code", 9, 50, 420-12*float64(i), line)
		}
	}
	page.lines(300, prose...)
	result, _ := convertFile(t, writePDF(t, page))
	block := findText(t, blocksOf(result), "func main")
	want := "func main() {\n    if ok {\n        run(1, 2)\n    }\n\n    stop()\n}"
	if block.Kind != book.Code || block.Text != want {
		t.Errorf("got %s %q", block.Kind, block.Text)
	}
}

func TestHeadingAndPageNumbers(t *testing.T) {
	var sheets []*sheet
	for i := range 6 {
		s := new(sheet).lines(470, prose...).lines(400, prose...).text("Serif", 10, 195, 30, fmt.Sprint(i+1))
		if i == 2 {
			s.text("Bold", 18, 50, 520, "The Harbour")
		}
		sheets = append(sheets, s)
	}
	result, _ := convertFile(t, writePDF(t, sheets...))
	heading := findText(t, blocksOf(result), "The Harbour")
	if heading.Kind != book.Heading || heading.Page != 3 {
		t.Errorf("got %+v", heading)
	}
	for _, block := range blocksOf(result) {
		if len(block.Text) < 3 {
			t.Errorf("a page number is in the text: %+v", block)
		}
	}
}

func TestTableIsAnImageWithItsCaption(t *testing.T) {
	page := new(sheet).lines(500, prose...).text("Serif", 9, 50, 430, "Table 1-1. The boats of the harbour").
		rule(420).text("Bold", 9, 55, 408, "Boat").text("Bold", 9, 200, 408, "Length").rule(400).
		text("Serif", 9, 55, 388, "Gull").text("Serif", 9, 200, 388, "9 metres").
		text("Serif", 9, 55, 374, "Heron").text("Serif", 9, 200, 374, "12 metres").rule(366).
		lines(330, prose...)
	result, images := convertFile(t, writePDF(t, page))
	table := findText(t, blocksOf(result), "Table 1-1.")
	if table.Kind != book.Image || !strings.Contains(table.HTML, "<figcaption>Table 1-1. The boats of the harbour</figcaption>") {
		t.Errorf("got %+v", table)
	}
	if strings.Contains(fmt.Sprint(blocksOf(result)), "metres") {
		t.Error("the cells are also in the text")
	}
	if files, err := filepath.Glob(filepath.Join(images, "0*.png")); err != nil || len(files) != 1 {
		t.Errorf("images = %v, %v", files, err)
	}
}

func TestTextIsEscaped(t *testing.T) {
	page := new(sheet).lines(500, prose...).lines(400, `A tag such as <script>alert("x")</script> must stay text in a good book.`)
	result, _ := convertFile(t, writePDF(t, page))
	block := findText(t, blocksOf(result), "A tag")
	if strings.Contains(block.HTML, "<script") || !strings.Contains(block.Text, "<script>") {
		t.Errorf("got %+v", block)
	}
}

func TestForbiddenCopyingGivesNoText(t *testing.T) {
	result, _ := convertFile(t, books+"no-copy.pdf")
	if result.Printed != book.CopyForbidden || len(blocksOf(result)) != 5 {
		t.Fatalf("got %+v", result)
	}
	for i, block := range blocksOf(result) {
		if block.Text != "" || block.HTML != "" || block.Kind != book.Image || block.Page != i+1 {
			t.Errorf("block %d = %+v", i, block)
		}
	}
}

func TestSplit(t *testing.T) {
	block := func(page int) book.Block { return book.Block{Kind: book.Text, Page: page} }
	c := content{anchors: map[int]int{2: 3}, blocks: []book.Block{block(1), block(3), block(4), block(4), block(6)}}
	tests := []struct {
		name    string
		outline []outlineEntry
		pages   []int
	}{
		{"no outline", nil, []int{1}},
		{"chapters", []outlineEntry{{title: "A", page: 3}, {title: "a", page: 4, depth: 1}, {title: "B", page: 6}}, []int{1, 3, 6}},
		{"parts", []outlineEntry{{title: "Part I", page: 3}, {title: "A", page: 4, depth: 1}, {title: "B", page: 6}}, []int{1, 3, 4, 6}},
		{"chapter without text", []outlineEntry{{title: "A", page: 2}, {title: "B", page: 3}}, []int{1, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sections, contents := c.split(6, test.outline)
			var pages []int
			count := 0
			for _, section := range sections {
				pages = append(pages, section.Page)
				count += len(section.Blocks)
			}
			if fmt.Sprint(pages) != fmt.Sprint(test.pages) || count != len(c.blocks) || len(contents) != len(test.outline) {
				t.Errorf("sections start on %v with %d blocks, contents %+v", pages, count, contents)
			}
		})
	}
}
