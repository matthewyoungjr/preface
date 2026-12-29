package library

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/store"
)

// draft is the text that the reader is still writing. Closing the window gives the page no time to save it.
type draft struct {
	mutex sync.Mutex
	// save is nil when no text waits.
	save func(context.Context) error
}

// KeepDetails remembers details with an unfinished text. SaveDraft saves them if the app quits first.
func (l *Library) KeepDetails(bookID string, d store.Details) {
	l.keepDraft(func(ctx context.Context) error { return l.saveDetails(ctx, bookID, d) })
}

// KeepNote remembers an unfinished note of a highlight. SaveDraft saves it if the app quits first.
func (l *Library) KeepNote(id, color, note string) {
	l.keepDraft(func(ctx context.Context) error { return l.changeHighlight(ctx, id, color, note) })
}

// KeepHighlight remembers the note of a new highlight. An empty note forgets it, because the highlight has no other text to lose.
func (l *Library) KeepHighlight(bookID string, selected book.Passage, color, note string) {
	if note == "" {
		l.keepDraft(nil)
		return
	}
	l.keepDraft(func(ctx context.Context) error {
		_, err := l.addHighlight(ctx, bookID, selected, color, note)
		return err
	})
}

func (l *Library) keepDraft(save func(context.Context) error) {
	l.draft.mutex.Lock()
	defer l.draft.mutex.Unlock()
	l.draft.save = save
}

// SaveDraft saves the unfinished text. Call it before the store closes.
func (l *Library) SaveDraft(ctx context.Context) error {
	l.draft.mutex.Lock()
	defer l.draft.mutex.Unlock()
	if l.draft.save == nil {
		return nil
	}
	save := l.draft.save
	l.draft.save = nil
	// Without a title, the old one stays.
	if err := save(ctx); err != nil && !errors.Is(err, ErrNoTitle) {
		return fmt.Errorf("save draft: %w", err)
	}
	return nil
}

// replaceDraft saves a finished change, so the draft is not needed any more. SaveDraft waits until it is done.
func (l *Library) replaceDraft(save func() error) error {
	l.draft.mutex.Lock()
	defer l.draft.mutex.Unlock()
	l.draft.save = nil
	return save()
}
