package library

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"github.com/matthewyoungjr/preface/internal/store"
)

func (l *Library) Collections(ctx context.Context) ([]store.Collection, error) {
	return l.store.Collections(ctx)
}

func (l *Library) AddCollection(ctx context.Context, name string) error {
	return l.store.AddCollection(ctx, store.Collection{ID: rand.Text(), Name: strings.TrimSpace(name)}, time.Now())
}

func (l *Library) RenameCollection(ctx context.Context, id, name string) error {
	return l.store.RenameCollection(ctx, id, strings.TrimSpace(name))
}

func (l *Library) RemoveCollection(ctx context.Context, id string) error {
	return l.store.RemoveCollection(ctx, id)
}

func (l *Library) PutInCollection(ctx context.Context, collectionID, bookID string, isIn bool) error {
	return l.store.PutInCollection(ctx, collectionID, bookID, isIn)
}

// SetStatus changes only what the library shows. The place, the highlights and the notes stay.
func (l *Library) SetStatus(ctx context.Context, bookID string, status store.Status) error {
	return l.store.SetStatus(ctx, bookID, status)
}
