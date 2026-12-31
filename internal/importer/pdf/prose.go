package pdf

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/matthewyoungjr/preface/internal/book"
)

// caption converts the caption of a listing. The captions of figures are already gone.
func (c *pageConverter) caption(rows []row) int {
	if !c.isCaption(rows[0]) || rows[0].isFixed() || c.titles.has(rows[0].text) {
		return 0
	}
	c.start(draft{kind: book.Text, tag: "div"}, rows[0])
	used := 1
	for used < len(rows) && continuesCaption(rows[used-1], rows[used]) && !rows[used].isFixed() {
		c.appendRow(c.last(), rows[used])
		used++
	}
	c.last().open = false
	return used
}

func (c *pageConverter) prose(r row) {
	item, content := itemOf(r)
	if previous := c.last(); item == nil && previous != nil && c.continuesParagraph(*previous, r) {
		c.appendRow(previous, r)
		return
	}
	c.start(draft{kind: book.Text, tag: "p", item: item}, content)
}

func (c *pageConverter) continuesParagraph(previous draft, r row) bool {
	if previous.kind != book.Text || previous.tag != "p" {
		return false
	}
	// Inline code is often smaller than the text around it.
	if math.Abs(previous.size-r.size) > 0.6 && !r.isInlineCode() {
		return false
	}
	last := previous.lastRow()
	gap := r.baseline - last.baseline
	if gap <= 0 || gap >= 1.3*c.book.lineSpacing {
		return false
	}
	return !c.startsParagraph(previous, r) && (previous.open || !endsSentence(last.text))
}

// startsParagraph checks the left edge: an indent, or the end of an indented block.
func (c *pageConverter) startsParagraph(previous draft, r row) bool {
	edge := previous.lastRow().box.x0
	indented := r.box.x0 > edge+0.8*r.size && r.box.x0 > c.margins.left+0.8*r.size
	outdented := r.box.x0 < edge-0.8*r.size
	if previous.item != nil {
		return indented || outdented
	}
	// The second row of a paragraph is often left of its first one. A short first row with an indent below it is a term.
	return indented && (len(previous.rows) > 1 || !previous.open) || outdented && len(previous.rows) > 1
}

func endsSentence(text string) bool {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text, `”"’')]»0123456789`))
	return strings.ContainsRune(".:?!", last)
}

const bullets = "•◦▪‣∙●○■□–"

var numbered = regexp.MustCompile(`^(\d{1,3})([.)]?)$`)

// itemOf returns the text of a list item without its bullet or number.
func itemOf(r row) (*listItem, row) {
	first := slices.IndexFunc(r.glyphs, func(g glyph) bool { return !isBlank(g) })
	end := first
	for end < len(r.glyphs) && !isBlank(r.glyphs[end]) {
		end++
	}
	mark := plainText(r.glyphs[first:end])
	rest := r.glyphs[end:]
	if len(inked(rest)) == 0 {
		return nil, r
	}
	next := inked(rest)[0]
	// Some books print the number in another font instead of a full stop after it.
	if match := numbered.FindStringSubmatch(mark); match != nil && (match[2] != "" || r.glyphs[first].font != next.font) {
		// The pattern allows only a few digits, so this cannot fail.
		number, _ := strconv.Atoi(match[1])
		return &listItem{number: number}, newRow(rest, r.column)
	}
	if isBullet(r.glyphs[first:end], next) {
		return &listItem{}, newRow(rest, r.column)
	}
	return nil, r
}

// isBullet also accepts a sign from a font of its own. Many files store their bullets as another character.
func isBullet(mark []glyph, next glyph) bool {
	if len(mark) != 1 {
		return false
	}
	sign, _ := utf8.DecodeRuneInString(mark[0].text)
	isSign := !unicode.IsLetter(sign) && !unicode.IsDigit(sign) && !isMath(mark[0])
	return strings.ContainsRune(bullets, sign) || isSign && mark[0].font != next.font
}
