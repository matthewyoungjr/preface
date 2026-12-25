// Package book holds the internal book: sections, blocks and positions. It does no I/O.
package book

import (
	"slices"
	"unicode/utf8"
)

// Book is the result of every importer. The reader knows no other format.
type Book struct {
	Title    string
	Author   string
	Language string
	// Cover is the name of an image file. It is empty when the book has no cover.
	Cover    string
	Sections []Section
	Contents []ContentsEntry
}

type Section struct {
	ID     string
	Title  string
	Blocks []Block
}

type Kind string

const (
	Heading Kind = "heading"
	Text    Kind = "text"
	Code    Kind = "code"
	Image   Kind = "image"
	Table   Kind = "table"
	Note    Kind = "note"
)

// Block is one numbered piece of a section. Its number is its index in Section.Blocks.
type Block struct {
	Kind Kind
	// HTML is clean and safe to show.
	HTML string
	// Text is the text content of HTML, character for character. Positions count in it.
	Text string
	// Language is the code language, for code blocks only.
	Language string
	// NoteKey links a note to its marker in the text.
	NoteKey string
}

// ContentsEntry is one line of the table of contents. Section and Block are indexes.
type ContentsEntry struct {
	Title   string
	Depth   int
	Section int
	Block   int
}

// CharCount is the length of the text in the page flow, in code points.
func (s Section) CharCount() int {
	count := 0
	for _, block := range s.Blocks {
		if block.Kind != Note {
			count += utf8.RuneCountInString(block.Text)
		}
	}
	return count
}

func (b Book) CharCount() int {
	count := 0
	for _, section := range b.Sections {
		count += section.CharCount()
	}
	return count
}

func (b Book) sectionIndex(id string) int {
	return slices.IndexFunc(b.Sections, func(s Section) bool { return s.ID == id })
}
