package library

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"bookreader/internal/book"
	"bookreader/internal/store"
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
	// Pages are the sizes of the printed pages. It is empty when the book has no page images.
	Pages []book.PageSize `json:"pages"`
	// Layouts are the ways that this book can be shown.
	Layouts []Layout `json:"layouts"`
	Layout  Layout   `json:"layout"`
	HasCode bool     `json:"hasCode"`
	// CanCopy is false when the text has wrong characters. Then there are no highlights, no search and no copy.
	CanCopy    bool             `json:"canCopy"`
	Highlights []Highlight      `json:"highlights"`
	Bookmarks  []store.Bookmark `json:"bookmarks"`
	// Notice tells why the book opens as printed. It is empty after the first time.
	Notice string `json:"notice"`
}

type OpenedSection struct {
	ID    string `json:"id"`
	Start int    `json:"start"`
	// FirstPage and LastPage are printed pages. They are 0 when the book has no page images.
	FirstPage int `json:"firstPage"`
	LastPage  int `json:"lastPage"`
}

// OpenedEntry is one line of the contents. Section is an index in OpenedBook.Sections.
type OpenedEntry struct {
	Title   string `json:"title"`
	Depth   int    `json:"depth"`
	Section int    `json:"section"`
	Block   int    `json:"block"`
	Start   int    `json:"start"`
}

// OpenBook returns the saved position, or the start of a book that was never read.
func (l *Library) OpenBook(ctx context.Context, bookID string) (OpenedBook, error) {
	if err := l.SavePending(ctx); err != nil {
		return OpenedBook{}, err
	}
	if err := l.drawer.closeUnless(bookID); err != nil {
		return OpenedBook{}, err
	}
	l.upgrade(ctx, bookID)
	content, err := l.store.LoadText(ctx, bookID)
	if err != nil {
		return OpenedBook{}, err
	}
	saved, _, err := l.store.Position(ctx, bookID)
	if err != nil {
		return OpenedBook{}, err
	}
	if err := l.store.MarkOpened(ctx, bookID, time.Now()); err != nil {
		return OpenedBook{}, err
	}
	opened := describe(content)
	opened.ID = bookID
	opened.Position = content.Find(saved)
	if err := l.loadMarks(ctx, &opened, content); err != nil {
		return OpenedBook{}, err
	}
	if err := l.setLayout(ctx, &opened, content.Printed); err != nil {
		return OpenedBook{}, err
	}
	return opened, nil
}

func describe(content book.Book) OpenedBook {
	opened := OpenedBook{
		Title: content.Title, Author: content.Author, Language: content.Language,
		Pages: content.Pages, Layouts: layoutsOf(content), CanCopy: canCopy(content),
	}
	starts := make([][]int, len(content.Sections))
	for i, section := range content.Sections {
		opened.Sections = append(opened.Sections, OpenedSection{
			ID: section.ID, Start: opened.CharCount, FirstPage: section.Page, LastPage: lastPage(content, i),
		})
		for _, block := range section.Blocks {
			starts[i] = append(starts[i], opened.CharCount)
			opened.CharCount += block.Length()
			opened.HasCode = opened.HasCode || block.Kind == book.Code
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

// lastPage is the page before the next section, because every section starts on a new page.
func lastPage(b book.Book, section int) int {
	if section+1 < len(b.Sections) {
		return max(b.Sections[section+1].Page-1, 0)
	}
	return len(b.Pages)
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
	// Page is the printed page, or 0.
	Page int `json:"page"`
	// PageStarts are the offsets where the block continues on the next printed pages.
	PageStarts []int `json:"pageStarts"`
	// Language is the name of the code language. It is empty when it is not known.
	Language string `json:"language"`
}

var (
	imageSource = regexp.MustCompile(`(<img [^>]*\bsrc=")(images/)`)
	pageSource  = regexp.MustCompile(`(<img [^>]*\bsrc=")(pages/\d+)"`)
)

// addressImages makes the image names of a block into addresses that the app serves.
func addressImages(html, bookID string) string {
	folder := "/books/" + bookID + "/"
	html = imageSource.ReplaceAllString(html, "${1}"+folder+"${2}")
	return pageSource.ReplaceAllString(html, `${1}`+folder+`${2}?width=1200"`)
}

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
		content.Blocks = append(content.Blocks, PageBlock{
			Number: i, Kind: block.Kind, HTML: addressImages(block.HTML, bookID), Start: start,
			Page: block.Page, PageStarts: append([]int{}, block.PageStarts...), Language: block.Language,
		})
		start += block.Length()
	}
	return content, nil
}

// GetNote returns the HTML of a footnote for its pop-up.
func (l *Library) GetNote(ctx context.Context, bookID, key string) (string, error) {
	note, err := l.store.Note(ctx, bookID, key)
	return addressImages(note, bookID), err
}

// Images holds the images of all books, as "<book id>/images/<name>". Its paths cannot leave the books folder.
func (l *Library) Images() fs.FS {
	return os.DirFS(filepath.Join(l.dataDir, "books"))
}

const saveDelay = time.Second

// pendingPosition is the last place that is not in the database yet.
type pendingPosition struct {
	mutex  sync.Mutex
	timer  *time.Timer
	bookID string
	place  book.Position
}

// SavePosition saves one second after the last call, so quick page turns write only once.
// It takes the quote from the stored text.
func (l *Library) SavePosition(bookID string, place book.Position) {
	l.pending.mutex.Lock()
	defer l.pending.mutex.Unlock()
	if l.pending.timer != nil {
		l.pending.timer.Stop()
	}
	l.pending.bookID, l.pending.place = bookID, place
	l.pending.timer = time.AfterFunc(saveDelay, func() {
		if err := l.SavePending(context.Background()); err != nil {
			slog.Error("save position", "error", err)
		}
	})
}

// SavePending saves a waiting position now. Call it before the store closes.
func (l *Library) SavePending(ctx context.Context) error {
	l.pending.mutex.Lock()
	defer l.pending.mutex.Unlock()
	if l.pending.bookID == "" {
		return nil
	}
	l.pending.timer.Stop()
	bookID, place := l.pending.bookID, l.pending.place
	l.pending.bookID = ""

	section, err := l.sectionOf(ctx, bookID, place.SectionID)
	if err != nil {
		return fmt.Errorf("save position: %w", err)
	}
	return l.store.SavePosition(ctx, bookID, book.NewPosition(section, place.Block, place.Offset), time.Now())
}
