package library

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var errBookOpen = errors.New("the book is open")

// openBook knows which book is on screen. Its text must not change until the reader closes it.
type openBook struct {
	mutex  sync.Mutex
	bookID string
	// changed gets a value when another book is open, or none.
	changed chan struct{}
}

// CloseBook does nothing when another book is open.
func (l *Library) CloseBook(bookID string) {
	if l.open.is(bookID) {
		l.open.set("")
	}
}

func (o *openBook) set(bookID string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.bookID = bookID
	select {
	case o.changed <- struct{}{}:
	default:
	}
}

func (o *openBook) is(bookID string) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.bookID == bookID
}

// whileClosed runs change and lets no book open until it is done.
func (o *openBook) whileClosed(bookID string, change func() error) error {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.bookID == bookID {
		return errBookOpen
	}
	return change()
}

// waitForClosed returns the first of the books that is not open. It waits when there is none.
func (o *openBook) waitForClosed(ctx context.Context, bookIDs []string) (string, error) {
	for {
		first := slices.IndexFunc(bookIDs, func(id string) bool { return !o.is(id) })
		if first >= 0 {
			return bookIDs[first], nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-o.changed:
		}
	}
}
