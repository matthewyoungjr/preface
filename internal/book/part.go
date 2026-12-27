package book

import "slices"

// Part is the text of a passage in one block.
type Part struct {
	Text   string `json:"text"`
	IsCode bool   `json:"isCode"`
	// Language is the name of the code language. It is empty when it is not known.
	Language string `json:"language"`
}

// PartsOf returns the text of a passage that is in the book, block by block.
func (b Book) PartsOf(p Passage) []Part {
	section := b.Sections[b.sectionIndex(p.SectionID)]
	var parts []Part
	for _, piece := range section.pieces(p) {
		block := section.Blocks[piece.block]
		part := Part{Text: string(piece.text[piece.from:piece.to])}
		if block.Kind == Code {
			part = Part{Text: string(piece.text[lineIndent(piece.text, piece.from):piece.to]), IsCode: true, Language: block.Language}
		}
		parts = append(parts, part)
	}
	return parts
}

// lineIndent moves the start of a piece of code to the start of its line, when only spaces are in between.
func lineIndent(text []rune, from int) int {
	start := from
	for start > 0 && (text[start-1] == ' ' || text[start-1] == '\t') {
		start--
	}
	if start > 0 && text[start-1] != '\n' {
		return from
	}
	return start
}

// ChapterOf returns the title in the contents that is closest before a passage of the book, or the title of its section.
func (b Book) ChapterOf(p Passage) string {
	index := b.sectionIndex(p.SectionID)
	for _, entry := range slices.Backward(b.Contents) {
		if entry.Section < index || entry.Section == index && entry.Block <= p.StartBlock {
			return entry.Title
		}
	}
	return b.Sections[index].Title
}
