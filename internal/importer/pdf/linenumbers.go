package pdf

import (
	"math"
	"strconv"
	"strings"
)

// leadingNumber is a small number at the start of a row. It can be the printed line number of a listing.
type leadingNumber struct {
	value int
	// length counts the glyphs of the number, without the spaces around it.
	length int
	size   float64
	right  float64
	// code is the text after the number. It is empty for an empty line of a listing.
	code line
}

// numberedLine is the place of a leading number in the book.
type numberedLine struct {
	leadingNumber
	page, index int
	baseline    float64
}

// leadingNumberOf returns nil when the row does not start with a number in a font or size of its own.
func leadingNumberOf(r row) *leadingNumber {
	visible := inked(r.glyphs)
	first := visible[0]
	var text strings.Builder
	length := 0
	for length < len(visible) && visible[length].font == first.font && visible[length].size == first.size {
		text.WriteString(visible[length].text)
		length++
	}
	value, err := strconv.Atoi(text.String())
	if err != nil || value < 1 {
		return nil
	}
	number := &leadingNumber{value: value, length: length, size: first.size, right: visible[length-1].box.x1}
	if length < len(visible) {
		number.code = newRow(visible[length:], r.column).line
	}
	return number
}

func (n leadingNumber) isAlone() bool { return n.code.text == "" }

// canBeLineNumber is false for a number in the size of the text, because it can be part of the code or of a table.
func (n leadingNumber) canBeLineNumber() bool {
	return n.isAlone() || n.code.isFixed() && n.size < 0.85*n.code.size
}

// findLineNumbers finds the printed line numbers of listings. For each page it returns the number of each row that has one.
func (s *survey) findLineNumbers() []map[int]int {
	found := make([]map[int]int, len(s.pages))
	for i := range found {
		found[i] = map[int]int{}
	}
	var run []numberedLine
	keep := func() {
		if isNumbering(run) {
			for _, n := range run {
				found[n.page][n.index] = n.value
			}
		}
		run = nil
	}
	for _, n := range s.leadingNumbers() {
		if len(run) > 0 && !n.follows(run[len(run)-1]) {
			keep()
		}
		run = append(run, n)
	}
	keep()
	return found
}

func (s *survey) leadingNumbers() []numberedLine {
	var numbers []numberedLine
	for i, p := range s.pages {
		for j, l := range p.lines {
			if n := p.numbers[j]; n != nil && n.canBeLineNumber() && !s.furniture[i][j] {
				numbers = append(numbers, numberedLine{leadingNumber: *n, page: i, index: j, baseline: l.baseline})
			}
		}
	}
	return numbers
}

// follows is true for the number of the next line, in the same column.
// Some books count the empty lines but do not print their numbers.
func (n numberedLine) follows(previous numberedLine) bool {
	step := n.value - previous.value
	if step < 1 || math.Abs(n.size-previous.size) > 0.1 || n.page > previous.page+1 {
		return false
	}
	if n.page != previous.page {
		return step == 1
	}
	isAligned := math.Abs(n.right-previous.right) < 1
	return isAligned && (step == 1 || n.baseline-previous.baseline > float64(step)*n.code.size)
}

// isNumbering needs two lines of code, so the numbers beside a drawing do not count.
func isNumbering(run []numberedLine) bool {
	withCode := 0
	for _, n := range run {
		if !n.isAlone() {
			withCode++
		}
	}
	return withCode >= 2
}

// withoutNumber takes the line number off a row. It returns false for an empty line.
func (r row) withoutNumber(value int) (row, bool) {
	number := leadingNumberOf(r)
	if number.isAlone() {
		return row{}, false
	}
	visible := 0
	for i, g := range r.glyphs {
		if isBlank(g) {
			continue
		}
		if visible == number.length {
			code := newRow(r.glyphs[i:], r.column)
			code.number = value
			return code, true
		}
		visible++
	}
	return row{}, false
}
