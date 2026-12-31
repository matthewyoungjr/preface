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
	// Subjects are the topics and keywords that the file gives.
	Subjects []string
	// Cover is the name of an image file. It is empty when the book has no cover.
	Cover string
	// Pages are the printed pages. It is empty when the book has no page images.
	Pages []PageSize
	// Printed tells why the book opens as printed. It is empty when the text is good to read.
	Printed  PrintedReason
	Sections []Section
	Contents []ContentsEntry
}

// PageSize is in points. Only the shape matters.
type PageSize struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// PrintedReason is a problem with the text of a book that has page images.
type PrintedReason string

const (
	TextMissing    PrintedReason = "text-missing"
	UnknownSymbols PrintedReason = "unknown-symbols"
	ManyFormulas   PrintedReason = "many-formulas"
	CopyForbidden  PrintedReason = "copy-forbidden"
)

type Section struct {
	ID    string
	Title string
	// Page is the first printed page of the section. It is 0 when there is none.
	Page   int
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
	// GivenLanguage is the name that the file gives to the code language, as it is written there.
	GivenLanguage string
	// FoundLanguage is the code language that the app finds. The reader can choose another one.
	FoundLanguage string
	// Language is the name of the code language that the reader shows. It is empty for plain text.
	Language string
	// NoteKey links a note to its marker in the text.
	NoteKey string
	// Page is the printed page where the block starts. It is 0 when there is none.
	Page int
	// PageStarts holds the offsets in Text where the block continues on the next printed pages.
	PageStarts []int
}

// ContentsEntry is one line of the table of contents. Section and Block are indexes.
type ContentsEntry struct {
	Title   string
	Depth   int
	Section int
	Block   int
}

// Length is the space that the block takes in the page flow, in code points. A note takes none.
// A block without text, such as an image, takes one. So a book of images also has a length.
func (b Block) Length() int {
	if b.Kind == Note {
		return 0
	}
	return max(utf8.RuneCountInString(b.Text), 1)
}

// CharCount is the length of all blocks.
func (s Section) CharCount() int {
	count := 0
	for _, block := range s.Blocks {
		count += block.Length()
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
