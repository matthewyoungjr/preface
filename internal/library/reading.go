package library

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"
	"unicode/utf8"

	"bookreader/internal/book"
)

// OpenedBook is what the reader needs before it loads the first section.
// Every Start counts the characters of the book before that place.
type OpenedBook struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Author   string          `json:"author"`
	Language string          `json:"language"`
	Sections []OpenedSection `json:"sections"`
	Contents []OpenedEntry   `json:"contents"`
	Position book.Position   `json:"position"`
	// CharCount is the length of the whole book.
	CharCount int `json:"charCount"`
}

type OpenedSection struct {
	ID    string `json:"id"`
	Start int    `json:"start"`
}

// OpenedEntry is one line of the contents. Section is an index in OpenedBook.Sections.
type OpenedEntry struct {
	Title   string `json:"title"`
	Depth   int    `json:"depth"`
	Section int    `json:"section"`
	Block   int    `json:"block"`
	Start   int    `json:"start"`
}

func (l *Library) OpenBook(ctx context.Context, bookID string) (OpenedBook, error) {
	content, err := l.store.LoadText(ctx, bookID)
	if err != nil {
		return OpenedBook{}, err
	}
	if err := l.store.MarkOpened(ctx, bookID, time.Now()); err != nil {
		return OpenedBook{}, err
	}
	opened := describe(content)
	opened.ID = bookID
	opened.Position = content.Find(book.Position{})
	return opened, nil
}

func describe(content book.Book) OpenedBook {
	opened := OpenedBook{Title: content.Title, Author: content.Author, Language: content.Language}
	starts := make([][]int, len(content.Sections))
	for i, section := range content.Sections {
		opened.Sections = append(opened.Sections, OpenedSection{ID: section.ID, Start: opened.CharCount})
		for _, block := range section.Blocks {
			starts[i] = append(starts[i], opened.CharCount)
			opened.CharCount += flowLength(block)
		}
	}
	for _, entry := range content.Contents {
		start := opened.Sections[entry.Section].Start
		if entry.Block < len(starts[entry.Section]) {
			start = starts[entry.Section][entry.Block]
		}
		opened.Contents = append(opened.Contents, OpenedEntry{
			Title: entry.Title, Depth: entry.Depth, Section: entry.Section, Block: entry.Block, Start: start,
		})
	}
	return opened
}

// flowLength is zero for a note, because notes are not in the page flow.
func flowLength(b book.Block) int {
	if b.Kind == book.Note {
		return 0
	}
	return utf8.RuneCountInString(b.Text)
}

type SectionContent struct {
	ID     string      `json:"id"`
	Blocks []PageBlock `json:"blocks"`
}

// PageBlock is a block in the page flow. Start counts the characters of the section before it.
type PageBlock struct {
	Number int       `json:"number"`
	Kind   book.Kind `json:"kind"`
	HTML   string    `json:"html"`
	Start  int       `json:"start"`
}

var imageSource = regexp.MustCompile(`(<img [^>]*\bsrc=")(images/)`)

// GetSection leaves notes out. The numbers of the other blocks do not change.
func (l *Library) GetSection(ctx context.Context, sectionID string) (SectionContent, error) {
	bookID, section, err := l.store.LoadSection(ctx, sectionID)
	if err != nil {
		return SectionContent{}, err
	}
	content := SectionContent{ID: section.ID, Blocks: []PageBlock{}}
	start := 0
	for i, block := range section.Blocks {
		if block.Kind == book.Note {
			continue
		}
		html := imageSource.ReplaceAllString(block.HTML, "${1}/books/"+bookID+"/${2}")
		content.Blocks = append(content.Blocks, PageBlock{Number: i, Kind: block.Kind, HTML: html, Start: start})
		start += flowLength(block)
	}
	return content, nil
}

// Images holds the images of all books, as "<book id>/images/<name>". Its paths cannot leave the books folder.
func (l *Library) Images() fs.FS {
	return os.DirFS(filepath.Join(l.dataDir, "books"))
}
