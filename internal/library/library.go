// Package library holds the use cases that the UI calls.
package library

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/store"
)

// Library keeps book files in its data folder and everything else in the store.
//
//	books/<id>/original.epub or original.pdf
//	books/<id>/images/
//	importing/            books that are not complete yet
type Library struct {
	store   *store.Store
	dataDir string
	limits  importer.Limits
	// importing lets one conversion run at a time, so two copies of a file cannot both be new.
	importing sync.Mutex
	pending   pendingPosition
	draft     draft
	pdf       *pdf.Engine
	drawer    pageDrawer
	open      openBook
	repair    repairState
}

// New prepares the data folder and removes what an interrupted import left behind.
// Everything in cacheDir can be made again.
func New(ctx context.Context, s *store.Store, dataDir, cacheDir string) (*Library, error) {
	engine := pdf.NewEngine(filepath.Join(cacheDir, "pdfium"))
	l := &Library{store: s, dataDir: dataDir, limits: importer.DefaultLimits, pdf: engine, drawer: pageDrawer{engine: engine},
		open: openBook{changed: make(chan struct{}, 1)}}
	err := errors.Join(
		os.RemoveAll(l.importingDir()),
		os.MkdirAll(l.importingDir(), 0o700),
		os.MkdirAll(filepath.Join(dataDir, "books"), 0o700),
	)
	if err != nil {
		return nil, fmt.Errorf("prepare data folder: %w", err)
	}
	if err := l.finishSwaps(ctx); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Library) importingDir() string {
	return filepath.Join(l.dataDir, "importing")
}

func (l *Library) ListBooks(ctx context.Context) ([]store.BookSummary, error) {
	if err := l.SavePending(ctx); err != nil {
		return nil, err
	}
	return l.store.ListBooks(ctx)
}

// CoverFile returns the full path of the cover. It is empty for a book without a cover.
func (l *Library) CoverFile(ctx context.Context, bookID string) (string, error) {
	path, err := l.store.CoverPath(ctx, bookID)
	if err != nil || path == "" {
		return "", err
	}
	return filepath.Join(l.dataDir, path), nil
}

// RemoveBook deletes the app's copy only. The store refuses an unknown id, so the id is safe in a path.
func (l *Library) RemoveBook(ctx context.Context, bookID string, withHighlights bool) error {
	if err := l.SavePending(ctx); err != nil {
		return err
	}
	// The highlights can stay, and later there is no text to look them up in.
	if err := l.describeHighlights(ctx); err != nil {
		return err
	}
	if err := l.store.RemoveBook(ctx, bookID, withHighlights); err != nil {
		return err
	}
	if err := l.drawer.release(bookID); err != nil {
		return fmt.Errorf("close book file: %w", err)
	}
	if err := os.RemoveAll(filepath.Join(l.dataDir, "books", bookID)); err != nil {
		return fmt.Errorf("delete book files: %w", err)
	}
	return nil
}
