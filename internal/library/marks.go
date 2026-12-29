package library

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

var errNoText = errors.New("the selection has no text")

// Highlight is a marked passage of the open book.
type Highlight struct {
	store.Highlight
	// Missing is true when the text is not in the book any more.
	Missing bool `json:"missing"`
}

// loadMarks finds the highlights and bookmarks in the text of today.
func (l *Library) loadMarks(ctx context.Context, opened *OpenedBook, content book.Book) error {
	highlights, err := l.store.Highlights(ctx, opened.ID)
	if err != nil {
		return err
	}
	opened.Highlights = []Highlight{}
	for _, h := range highlights {
		passage, found := content.FindPassage(h.Passage)
		h.Passage = passage
		opened.Highlights = append(opened.Highlights, Highlight{Highlight: h, Missing: !found})
	}
	opened.Bookmarks, err = l.store.Bookmarks(ctx, opened.ID)
	if err != nil {
		return err
	}
	for i, b := range opened.Bookmarks {
		opened.Bookmarks[i].Position = content.Find(b.Position)
	}
	return nil
}

// AddHighlight takes the quote from the stored text. The result can be shorter than the selection, because it has no spaces around it.
func (l *Library) AddHighlight(ctx context.Context, bookID string, selected book.Passage, color, note string) (added Highlight, err error) {
	err = l.replaceDraft(func() error {
		added, err = l.addHighlight(ctx, bookID, selected, color, note)
		return err
	})
	return added, err
}

func (l *Library) addHighlight(ctx context.Context, bookID string, selected book.Passage, color, note string) (Highlight, error) {
	section, err := l.sectionOf(ctx, bookID, selected.SectionID)
	if err != nil {
		return Highlight{}, err
	}
	passage, ok := book.NewPassage(section, selected)
	if !ok {
		return Highlight{}, errNoText
	}
	added := store.Highlight{ID: rand.Text(), Color: color, Note: note, Passage: passage}
	return Highlight{Highlight: added}, l.store.AddHighlight(ctx, bookID, section.Title, added, time.Now())
}

func (l *Library) ChangeHighlight(ctx context.Context, id, color, note string) error {
	return l.replaceDraft(func() error { return l.changeHighlight(ctx, id, color, note) })
}

func (l *Library) changeHighlight(ctx context.Context, id, color, note string) error {
	return l.store.ChangeHighlight(ctx, id, color, note, time.Now())
}

func (l *Library) RemoveHighlight(ctx context.Context, id string) error {
	return l.replaceDraft(func() error { return l.store.RemoveHighlight(ctx, id) })
}

func (l *Library) AddBookmark(ctx context.Context, bookID string, place book.Position) (store.Bookmark, error) {
	section, err := l.sectionOf(ctx, bookID, place.SectionID)
	if err != nil {
		return store.Bookmark{}, err
	}
	added := store.Bookmark{ID: rand.Text(), Position: book.NewPosition(section, place.Block, place.Offset)}
	return added, l.store.AddBookmark(ctx, bookID, added, time.Now())
}

func (l *Library) RemoveBookmark(ctx context.Context, id string) error {
	return l.store.RemoveBookmark(ctx, id)
}

func (l *Library) sectionOf(ctx context.Context, bookID, sectionID string) (book.Section, error) {
	owner, section, err := l.store.LoadSection(ctx, sectionID)
	if err != nil {
		return book.Section{}, err
	}
	if owner != bookID {
		return book.Section{}, fmt.Errorf("%w in this book", store.ErrNoSection)
	}
	return section, nil
}
