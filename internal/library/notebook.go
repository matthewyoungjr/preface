package library

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

// Notebook holds the highlights of all books, also of removed ones.
type Notebook struct {
	// Books are all books with highlights, by title.
	Books []NotebookBook `json:"books"`
	// Entries are the highlights that match the search, the newest first.
	Entries []store.NotebookEntry `json:"entries"`
}

type NotebookBook struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Removed bool   `json:"removed"`
	// FileName is a name for the exported file.
	FileName string `json:"fileName"`
}

// Notebook searches in the text, the notes, the chapters and the titles. An empty query matches everything.
func (l *Library) Notebook(ctx context.Context, query string) (Notebook, error) {
	entries, err := l.notebookEntries(ctx)
	if err != nil {
		return Notebook{}, err
	}
	notebook := Notebook{Books: []NotebookBook{}, Entries: []store.NotebookEntry{}}
	for _, entries := range byBook(entries) {
		first := entries[0]
		notebook.Books = append(notebook.Books, NotebookBook{
			ID: first.BookID, Title: first.Title, Removed: first.Removed, FileName: exportName(first.Title) + ".md",
		})
	}
	words := book.Fold(strings.TrimSpace(query))
	for _, entry := range entries {
		if strings.Contains(searchText(entry), words) {
			notebook.Entries = append(notebook.Entries, entry)
		}
	}
	return notebook, nil
}

// byBook groups the highlights by book. The books are in the order of their titles.
func byBook(entries []store.NotebookEntry) [][]store.NotebookEntry {
	groups := map[string][]store.NotebookEntry{}
	for _, entry := range entries {
		groups[entry.BookID] = append(groups[entry.BookID], entry)
	}
	return slices.SortedFunc(maps.Values(groups), func(a, b []store.NotebookEntry) int {
		return cmp.Or(cmp.Compare(book.Fold(a[0].Title), book.Fold(b[0].Title)), cmp.Compare(a[0].BookID, b[0].BookID))
	})
}

func searchText(entry store.NotebookEntry) string {
	texts := []string{entry.Note, entry.Chapter, entry.Title}
	for _, part := range entry.Parts {
		texts = append(texts, part.Text)
	}
	return book.Fold(strings.Join(texts, "\n"))
}

func (l *Library) notebookEntries(ctx context.Context) ([]store.NotebookEntry, error) {
	if err := l.describeHighlights(ctx); err != nil {
		return nil, err
	}
	return l.store.Notebook(ctx)
}

// describeHighlights looks up new highlights in their books. Highlights are also new after a book is converted again.
func (l *Library) describeHighlights(ctx context.Context) error {
	// A repair must not change the text between the search and the save.
	l.open.mutex.Lock()
	defer l.open.mutex.Unlock()
	books, err := l.store.FindUndescribed(ctx)
	if err != nil {
		return err
	}
	for _, id := range books {
		if err := l.describeHighlightsOf(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) describeHighlightsOf(ctx context.Context, bookID string) error {
	content, err := l.store.LoadText(ctx, bookID)
	if err != nil {
		return err
	}
	highlights, err := l.store.Highlights(ctx, bookID)
	if err != nil {
		return err
	}
	var descriptions []store.Description
	for _, h := range highlights {
		passage, found := content.FindPassage(h.Passage)
		description := store.Description{HighlightID: h.ID, Passage: passage, Parts: []book.Part{{Text: h.Quote}}}
		if found {
			description.Chapter, description.Parts = content.ChapterOf(passage), content.PartsOf(passage)
		}
		descriptions = append(descriptions, description)
	}
	return l.store.DescribeHighlights(ctx, descriptions)
}
