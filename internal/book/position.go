package book

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const quoteLength = 80

// Position is a place in a book that survives changes of font, window and converter.
type Position struct {
	SectionID string `json:"sectionId"`
	Block     int    `json:"block"`
	// Offset counts Unicode code points in Block.Text.
	Offset int `json:"offset"`
	// Quote is the text at the position. It finds the place again after a new conversion.
	Quote string `json:"quote"`
}

// NewPosition makes a position with its quote. A block or offset outside the section moves to the nearest valid one.
func NewPosition(section Section, block, offset int) Position {
	if len(section.Blocks) == 0 {
		return Position{SectionID: section.ID}
	}
	block = min(max(block, 0), len(section.Blocks)-1)
	text := []rune(section.Blocks[block].Text)
	offset = min(max(offset, 0), len(text))
	end := min(offset+quoteLength, len(text))
	return Position{SectionID: section.ID, Block: block, Offset: offset, Quote: string(text[offset:end])}
}

// Find returns where a saved position is now. It tries the same place, then the quote
// in the same section, then the quote in the book, then the start of the section.
func (b Book) Find(p Position) Position {
	if found, ok := b.find(p); ok {
		return found
	}
	return b.start(b.sectionIndex(p.SectionID))
}

// FindListing returns where the code block that starts with the quote is now.
func (b Book) FindListing(p Position) (Position, bool) {
	found, ok := b.find(p)
	if !ok || b.Sections[b.sectionIndex(found.SectionID)].Blocks[found.Block].Kind != Code {
		return Position{}, false
	}
	return found, true
}

func (b Book) find(p Position) (Position, bool) {
	index := b.sectionIndex(p.SectionID)
	if index >= 0 && b.Sections[index].matches(p) {
		return p, true
	}
	if index >= 0 {
		if found, ok := b.Sections[index].findQuote(p); ok {
			return found, true
		}
	}
	for _, section := range b.Sections {
		if found, ok := section.findQuote(p); ok {
			return found, true
		}
	}
	// A new conversion can split the block of the quote.
	passage, ok := b.FindPassage(Passage{SectionID: p.SectionID, StartBlock: p.Block, Quote: p.Quote})
	if !ok {
		return Position{}, false
	}
	return NewPosition(b.Sections[b.sectionIndex(passage.SectionID)], passage.StartBlock, passage.StartOffset), true
}

// start returns the start of a section, or of the book when the section is gone.
func (b Book) start(index int) Position {
	if len(b.Sections) == 0 {
		return Position{}
	}
	return NewPosition(b.Sections[max(index, 0)], 0, 0)
}

func (s Section) matches(p Position) bool {
	if p.Block < 0 || p.Block >= len(s.Blocks) {
		return false
	}
	text := []rune(s.Blocks[p.Block].Text)
	if p.Offset < 0 || p.Offset > len(text) {
		return false
	}
	return strings.HasPrefix(string(text[p.Offset:]), p.Quote)
}

// findQuote returns the match closest to the old block, because short quotes can repeat.
func (s Section) findQuote(p Position) (Position, bool) {
	if p.Quote == "" {
		return Position{}, false
	}
	found, ok := Position{}, false
	for i, block := range s.Blocks {
		at := strings.Index(block.Text, p.Quote)
		if at < 0 || ok && distance(i, p.Block) >= distance(found.Block, p.Block) {
			continue
		}
		offset := utf8.RuneCountInString(block.Text[:at])
		found, ok = Position{SectionID: s.ID, Block: i, Offset: offset, Quote: p.Quote}, true
	}
	return found, ok
}

func distance(a, b int) int {
	return max(a-b, b-a)
}

// FindFrom returns where a position of an older conversion is in this one.
// When the quote is not there, the printed page is closer than the start of the section.
func (b Book) FindFrom(old Book, p Position) Position {
	page := old.pageAt(p)
	if page == 0 {
		return b.Find(p)
	}
	if p.Quote == "" {
		return b.findPage(page)
	}
	index := b.sectionIndex(p.SectionID)
	if index >= 0 && b.Sections[index].matches(p) && b.pageAt(p) == page {
		return p
	}
	if found, ok := b.findNear(p, page); ok {
		return found
	}
	if found, ok := b.find(p); ok {
		return found
	}
	return b.findPage(page)
}

// findNear returns the match closest to a printed page. A new conversion can move the blocks far,
// so the old block only decides between matches on pages that are equally close.
func (b Book) findNear(p Position, page int) (best Position, ok bool) {
	var nearest [2]int
	for _, section := range b.Sections {
		for i, block := range section.Blocks {
			at := strings.Index(block.Text, p.Quote)
			if at < 0 {
				continue
			}
			offset := utf8.RuneCountInString(block.Text[:at])
			away := [2]int{distance(block.pageAt(offset), page), distance(i, p.Block)}
			if !ok || slices.Compare(away[:], nearest[:]) < 0 {
				best, nearest, ok = Position{SectionID: section.ID, Block: i, Offset: offset, Quote: p.Quote}, away, true
			}
		}
	}
	return best, ok
}

// pageAt returns the printed page of a position, or 0.
func (b Book) pageAt(p Position) int {
	index := b.sectionIndex(p.SectionID)
	if index < 0 || p.Block < 0 || p.Block >= len(b.Sections[index].Blocks) {
		return 0
	}
	return b.Sections[index].Blocks[p.Block].pageAt(p.Offset)
}

func (b Block) pageAt(offset int) int {
	page := b.Page
	for _, start := range b.PageStarts {
		if start <= offset {
			page++
		}
	}
	return page
}

// findPage returns the first text of a printed page. When the page has no text, it uses the next one.
func (b Book) findPage(page int) Position {
	last := Position{}
	for _, section := range b.Sections {
		for i, block := range section.Blocks {
			switch {
			case block.Page >= page:
				return NewPosition(section, i, 0)
			case page <= block.Page+len(block.PageStarts):
				return NewPosition(section, i, block.PageStarts[page-block.Page-1])
			}
			last = NewPosition(section, i, 0)
		}
	}
	return last
}
