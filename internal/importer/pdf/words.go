package pdf

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/matthewyoungjr/preface/internal/book"
)

// Word is a piece of the converted text, and where the printed page shows it.
// The position and the size are parts of the page, from 0 to 1.
type Word struct {
	Block int `json:"block"`
	// Start is the offset in the text of the block, in code points.
	Start  int     `json:"start"`
	Text   string  `json:"text"`
	Left   float64 `json:"left"`
	Top    float64 `json:"top"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// FindWords finds the text of the blocks on a printed page. Text that the page shows in another way has no words.
func (f *File) FindWords(number int, blocks []book.Block) ([]Word, error) {
	// A PDF that forbids copying has no text in its blocks. Then the page must stay unread.
	if !slices.ContainsFunc(blocks, func(b book.Block) bool { return b.Text != "" }) {
		return []Word{}, nil
	}
	reader := &pageReader{file: f, fonts: map[string]*font{}}
	p, err := reader.read(number)
	if err != nil {
		return nil, err
	}
	printed := printedText(p)
	words := []Word{}
	from := 0
	for i, block := range blocks {
		text, first := textOnPage(block, number)
		letters := lettersOf(text)
		at := printed.find(letters, from)
		if at < 0 {
			continue
		}
		from = at + len(letters)
		words = append(words, joinWords(wordsOf(i, first, text, letters, printed.glyphs[at:from]), p.box)...)
	}
	return words, nil
}

// textOnPage returns the part of a block on one page, and its offset in the block.
func textOnPage(block book.Block, page int) (text []rune, first int) {
	turned := page - block.Page
	if block.Kind == book.Note || block.Page == 0 || turned < 0 || turned > len(block.PageStarts) {
		return nil, 0
	}
	text = []rune(block.Text)
	end := len(text)
	if turned < len(block.PageStarts) {
		end = block.PageStarts[turned]
	}
	if turned > 0 {
		first = block.PageStarts[turned-1]
	}
	return text[first:end], first
}

// isLetter leaves out what the converter changes: spaces, hyphens and the dots of a contents page.
func isLetter(r rune) bool {
	return !unicode.IsSpace(r) && !unicode.IsControl(r) && !unicode.Is(unicode.Pd, r) && r != '.' && r != '…'
}

// lettersOf returns the indexes of the characters that must be on the page.
func lettersOf(text []rune) []letter {
	var letters []letter
	for i, r := range text {
		if isLetter(r) {
			letters = append(letters, letter{index: i, text: r})
		}
	}
	return letters
}

type letter struct {
	index int
	text  rune
}

// printedLetters is the text of a page, with only its letters, and the glyph of each character.
type printedLetters struct {
	text   string
	glyphs []glyph
}

func printedText(p *page) printedLetters {
	var text strings.Builder
	var glyphs []glyph
	for _, r := range p.rows {
		for _, g := range r.glyphs {
			if isUnknown(g) {
				continue
			}
			for _, letter := range g.text {
				if isLetter(letter) {
					text.WriteRune(letter)
					glyphs = append(glyphs, g)
				}
			}
		}
	}
	return printedLetters{text: text.String(), glyphs: glyphs}
}

// find returns the first match from an index on. A figure can move its caption up, so it then looks from the start.
func (p printedLetters) find(letters []letter, from int) int {
	if len(letters) == 0 {
		return -1
	}
	var wanted strings.Builder
	for _, l := range letters {
		wanted.WriteRune(l.text)
	}
	runes := []rune(p.text)
	for _, start := range []int{min(from, len(runes)), 0} {
		rest := string(runes[start:])
		if at := strings.Index(rest, wanted.String()); at >= 0 {
			return start + utf8.RuneCountInString(rest[:at])
		}
	}
	return -1
}

// placedWord is a word with its box on the page, in points.
type placedWord struct {
	Word
	box      rect
	baseline float64
}

// wordsOf cuts the text at spaces, and where the printed line ends.
func wordsOf(block, first int, text []rune, letters []letter, glyphs []glyph) []placedWord {
	var words []placedWord
	for i, l := range letters {
		g := glyphs[i]
		box := rect{g.box.x0, g.baseline - 0.9*g.size, g.box.x1, g.baseline + 0.3*g.size}
		if i == 0 || startsWord(text, letters[i-1], l, glyphs[i-1], g) {
			words = append(words, placedWord{Word: Word{Block: block, Start: first + l.index}, box: box, baseline: g.baseline})
			continue
		}
		last := &words[len(words)-1]
		last.box = last.box.union(box)
	}
	// A word also gets the spaces after it, so a copy of the words has every character.
	for i := range words {
		end := first + len(text)
		if i+1 < len(words) {
			end = words[i+1].Start
		}
		words[i].Text = string(text[words[i].Start-first : end-first])
	}
	return words
}

func startsWord(text []rune, previous, next letter, a, b glyph) bool {
	hasSpace := strings.ContainsFunc(string(text[previous.index:next.index]), unicode.IsSpace)
	return hasSpace || b.box.x0 < a.box.x0-a.size || math.Abs(a.baseline-b.baseline) > 0.7*max(a.size, b.size)
}

// joinWords makes a word as wide as the space to the next one on its line. Then a highlight has no holes.
func joinWords(words []placedWord, page rect) []Word {
	joined := make([]Word, len(words))
	for i, w := range words {
		right := w.box.x1
		if i+1 < len(words) {
			next := words[i+1]
			gap := next.box.x0 - w.box.x1
			if gap > 0 && gap < w.box.height() && math.Abs(next.baseline-w.baseline) < 0.5*w.box.height() {
				right = next.box.x0
			}
		}
		w.Left, w.Width = w.box.x0/page.width(), (right-w.box.x0)/page.width()
		w.Top, w.Height = w.box.y0/page.height(), w.box.height()/page.height()
		joined[i] = w.Word
	}
	return joined
}
