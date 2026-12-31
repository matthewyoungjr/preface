package pdf

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/matthewyoungjr/preface/internal/book"
)

// survey is the result of the first pass: what is normal in this book. Everything else is judged against it.
type survey struct {
	pages []surveyPage
	words map[string]int
	// body is the font of the running text.
	body                  *font
	bodySize, lineSpacing float64
	// textBottom is the usual height of the last line of a page.
	textBottom float64
	// codeTop is the usual height of the first line of a page that starts with code, or 0.
	codeTop float64
	// usual holds the margins of left and right pages, for pages without prose.
	usual map[pageSide]margins
	// furniture holds the row numbers of headers, footers and page numbers, for each page.
	furniture []map[int]bool
	// lineNumbers holds the printed line numbers of listings, for each page by row number.
	lineNumbers []map[int]int
	// characters and unknown count the visible characters of the book.
	characters, unknown int
}

type surveyPage struct {
	box   rect
	lines []line
	// numbers holds the leading number of each line that has one.
	numbers map[int]*leadingNumber
	// textless is true for a scan, or a page with pictures and no text.
	textless bool
}

type pageSide struct {
	odd    bool
	column int
}

type margins struct{ left, right float64 }

func (r *pageReader) survey(ctx context.Context, count int, progress func(done int)) (*survey, error) {
	s := &survey{words: map[string]int{}}
	for number := 1; number <= count; number++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p, err := r.read(number)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", number, err)
		}
		study(p.glyphs)
		s.add(p)
		progress(number)
	}
	for _, f := range r.fonts {
		f.decide()
		s.characters += f.glyphs
		s.unknown += f.unknown
	}
	s.furniture = findFurniture(s.pages)
	s.lineNumbers = s.findLineNumbers()
	s.measure()
	return s, nil
}

func (s *survey) add(p *page) {
	kept := surveyPage{box: p.box, numbers: map[int]*leadingNumber{}, textless: p.isPicture()}
	isSplit := false
	for i, r := range p.rows {
		kept.lines = append(kept.lines, r.line)
		if number := leadingNumberOf(r); number != nil {
			kept.numbers[i] = number
		}
		words := strings.Fields(r.text)
		// The two halves of a split word are not words.
		if isSplit {
			words = words[1:]
		}
		isSplit = len(words) > 0 && strings.HasSuffix(words[len(words)-1], "-")
		if isSplit {
			words = words[:len(words)-1]
		}
		for _, word := range words {
			s.words[bareWord(word)]++
		}
	}
	s.pages = append(s.pages, kept)
}

func bareWord(word string) string {
	return strings.ToLower(strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }))
}

func (s *survey) measure() {
	sizes, spacings, fonts := map[float64]int{}, map[float64]int{}, map[*font]int{}
	for i, p := range s.pages {
		var previous *line
		for j := range p.lines {
			l := &p.lines[j]
			if s.furniture[i][j] || l.isFixed() {
				previous = nil
				continue
			}
			sizes[l.size] += len(l.text)
			for _, f := range l.fonts {
				fonts[f.font] += f.count
			}
			if previous != nil && previous.column == l.column && previous.size == l.size {
				spacings[math.Round((l.baseline-previous.baseline)*2)/2]++
			}
			previous = l
		}
	}
	s.bodySize, s.lineSpacing = mostCommon(sizes), mostCommon(spacings)
	s.body = mostUsed(fonts)
	s.usual = s.usualMargins()
	s.textBottom = s.usualBottom()
	s.codeTop = s.usualCodeTop()
}

// usualCodeTop is the highest place where the code of several pages starts. Code below it starts with an empty line.
func (s *survey) usualCodeTop() float64 {
	const fewest = 3
	pages := map[float64]int{}
	for i, p := range s.pages {
		first := slices.IndexFunc(p.lines, func(l line) bool { return l.isFixed() })
		if first >= 0 && !s.hasTextAbove(i, first) {
			pages[math.Round(p.lines[first].baseline)]++
		}
	}
	top := 0.0
	for height, count := range pages {
		if count >= fewest && (top == 0 || height < top) {
			top = height
		}
	}
	return top
}

func (s *survey) hasTextAbove(page, index int) bool {
	for i := range index {
		if !s.furniture[page][i] {
			return true
		}
	}
	return false
}

func (s *survey) usualBottom() float64 {
	var bottoms []float64
	for i, p := range s.pages {
		bottom := 0.0
		for j, l := range p.lines {
			if !s.furniture[i][j] {
				bottom = max(bottom, l.baseline)
			}
		}
		if bottom > 0 {
			bottoms = append(bottoms, bottom)
		}
	}
	if len(bottoms) == 0 {
		return 0
	}
	return median(bottoms)
}

func mostUsed(fonts map[*font]int) *font {
	var most *font
	for f, count := range fonts {
		if most == nil || count > fonts[most] {
			most = f
		}
	}
	return most
}

func (s *survey) usualMargins() map[pageSide]margins {
	lines := map[pageSide][]line{}
	for i, p := range s.pages {
		for _, l := range p.lines {
			side := pageSide{odd: i%2 == 0, column: l.column}
			lines[side] = append(lines[side], l)
		}
	}
	usual := map[pageSide]margins{}
	for side, all := range lines {
		usual[side], _ = s.proseMargins(all)
	}
	return usual
}

// marginsOf uses the prose of a column, or else what is usual for this side of the book.
func (s *survey) marginsOf(rows []row, side pageSide) margins {
	lines := make([]line, len(rows))
	for i, r := range rows {
		lines[i] = r.line
	}
	if found, ok := s.proseMargins(lines); ok {
		return found
	}
	return s.usual[side]
}

func (s *survey) proseMargins(lines []line) (margins, bool) {
	left, right := map[float64]int{}, map[float64]int{}
	edges := margins{math.Inf(1), math.Inf(-1)}
	for _, l := range lines {
		edges = margins{min(edges.left, l.box.x0), max(edges.right, l.box.x1)}
		if s.isProse(l) {
			left[math.Round(l.left*2)/2]++
			right[math.Round(l.box.x1/2)*2]++
		}
	}
	if len(left) == 0 {
		return edges, false
	}
	return margins{mostCommon(left), mostCommon(right)}, true
}

// isProse is true for a line of running text. A label or a heading is too short, or has another size.
func (s *survey) isProse(l line) bool {
	return math.Abs(l.size-s.bodySize) <= 1 && !l.isFixed() && wordCount(l.text, 3) >= 5
}

func (s *survey) textlessShare() float64 {
	textless := 0
	for _, p := range s.pages {
		if p.textless {
			textless++
		}
	}
	return float64(textless) / float64(len(s.pages))
}

// printedReason tells why a book should open as printed. The limits come from a trial with real books.
func (s *survey) printedReason(formulas int) book.PrintedReason {
	switch {
	case s.textlessShare() > 0.1:
		return book.TextMissing
	case s.unknown*1000 > s.characters:
		return book.UnknownSymbols
	case formulas*4 > len(s.pages):
		return book.ManyFormulas
	}
	return ""
}

// textRows returns the rows without headers, footers, page numbers and line numbers.
func (s *survey) textRows(p *page) []row {
	var kept []row
	for i, r := range p.rows {
		if s.furniture[p.number-1][i] {
			continue
		}
		if number, ok := s.lineNumbers[p.number-1][i]; ok {
			code, hasCode := r.withoutNumber(number)
			if !hasCode {
				continue
			}
			r = code
		}
		kept = append(kept, r)
	}
	return kept
}
