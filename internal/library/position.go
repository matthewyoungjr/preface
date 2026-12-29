package library

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
)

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
