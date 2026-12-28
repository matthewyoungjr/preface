package book

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Passage is a piece of text in one section, such as a highlight.
type Passage struct {
	SectionID   string `json:"sectionId"`
	StartBlock  int    `json:"startBlock"`
	StartOffset int    `json:"startOffset"`
	EndBlock    int    `json:"endBlock"`
	EndOffset   int    `json:"endOffset"`
	// Quote is the text of the passage, with a line break between two blocks.
	Quote string `json:"quote"`
}

// NewPassage takes the quote from the section and leaves out the spaces around it.
// It returns false when the passage has no text.
func NewPassage(section Section, p Passage) (Passage, bool) {
	pieces := section.pieces(p)
	if len(pieces) == 0 {
		return Passage{SectionID: section.ID}, false
	}
	var quotes []string
	for _, piece := range pieces {
		quotes = append(quotes, string(piece.text[piece.from:piece.to]))
	}
	first, last := pieces[0], pieces[len(pieces)-1]
	return Passage{
		SectionID: section.ID, StartBlock: first.block, StartOffset: first.from, EndBlock: last.block, EndOffset: last.to,
		Quote: strings.Join(quotes, "\n"),
	}, true
}

// piece is the part of a passage in one block, without the spaces around it.
type piece struct {
	block, from, to int
	text            []rune
}

func (s Section) pieces(p Passage) []piece {
	var pieces []piece
	for i := max(p.StartBlock, 0); i <= min(p.EndBlock, len(s.Blocks)-1); i++ {
		if s.Blocks[i].Kind == Note {
			continue
		}
		text := []rune(s.Blocks[i].Text)
		from, to := p.within(i, len(text))
		if from, to = trimSpace(text, from, to); from < to {
			pieces = append(pieces, piece{block: i, from: from, to: to, text: text})
		}
	}
	return pieces
}

// within returns the part of a block that belongs to the passage.
func (p Passage) within(block, length int) (from, to int) {
	to = length
	if block == p.EndBlock {
		to = min(max(p.EndOffset, 0), length)
	}
	if block == p.StartBlock {
		from = min(max(p.StartOffset, 0), to)
	}
	return from, to
}

func trimSpace(text []rune, from, to int) (int, int) {
	for from < to && unicode.IsSpace(text[from]) {
		from++
	}
	for to > from && unicode.IsSpace(text[to-1]) {
		to--
	}
	return from, to
}

// FindPassage returns where a saved passage is now. It tries the same place,
// then the quote in the same section, then the quote in the book.
func (b Book) FindPassage(p Passage) (Passage, bool) {
	index := b.sectionIndex(p.SectionID)
	if index >= 0 {
		if same, ok := NewPassage(b.Sections[index], p); ok && same.Quote == p.Quote {
			return same, true
		}
		if found, ok := b.Sections[index].findPassage(p); ok {
			return found, true
		}
	}
	for i, section := range b.Sections {
		if found, ok := section.findPassage(p); ok && i != index {
			return found, true
		}
	}
	return p, false
}

// findPassage compares only letters and signs. A new conversion can change spaces, hyphens and blocks.
func (s Section) findPassage(p Passage) (Passage, bool) {
	quote, _ := squeeze([]Block{{Text: p.Quote}})
	if quote == "" {
		return Passage{}, false
	}
	text, places := squeeze(s.Blocks)
	best, found := -1, false
	start := 0
	for {
		next := strings.Index(text[start:], quote)
		if next < 0 {
			break
		}
		start += next
		at := utf8.RuneCountInString(text[:start])
		if !found || distance(places[at].block, p.StartBlock) < distance(places[best].block, p.StartBlock) {
			best, found = at, true
		}
		start += len(quote)
	}
	if !found {
		return Passage{}, false
	}
	first, last := places[best], places[best+utf8.RuneCountInString(quote)-1]
	return NewPassage(s, Passage{StartBlock: first.block, StartOffset: first.offset, EndBlock: last.block, EndOffset: last.offset + 1})
}

type place struct{ block, offset int }

// squeeze joins the text of the blocks without spaces and hyphens. It also returns the place of each character.
func squeeze(blocks []Block) (string, []place) {
	var text strings.Builder
	var places []place
	for i, block := range blocks {
		if block.Kind == Note {
			continue
		}
		offset := 0
		for _, r := range block.Text {
			if !unicode.IsSpace(r) && !unicode.Is(unicode.Pd, r) {
				text.WriteRune(r)
				places = append(places, place{block: i, offset: offset})
			}
			offset++
		}
	}
	return text.String(), places
}
