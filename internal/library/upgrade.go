package library

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"bookreader/internal/book"
	"bookreader/internal/importer"
	"bookreader/internal/store"
)

// UpgradeBooks converts every book again that an older version of the app made. It can take minutes.
// A book that fails keeps its old text.
func (l *Library) UpgradeBooks(ctx context.Context) error {
	for format, version := range versions {
		books, err := l.store.FindOutdated(ctx, string(format), version)
		if err != nil {
			return err
		}
		for _, id := range books {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			l.upgrade(ctx, id)
		}
	}
	return nil
}

// upgrade does nothing for a book that is up to date.
func (l *Library) upgrade(ctx context.Context, bookID string) {
	isOld, err := l.isOutdated(ctx, bookID)
	if err == nil && !isOld {
		return
	}
	if err == nil {
		err = l.convertAgain(ctx, bookID)
	}
	if err != nil && !errors.Is(err, store.ErrNoBook) && ctx.Err() == nil {
		slog.Error("convert book again", "book", bookID, "error", err)
	}
}

func (l *Library) isOutdated(ctx context.Context, bookID string) (bool, error) {
	source, err := l.store.Source(ctx, bookID)
	return err == nil && source.Converter < versions[importer.Format(source.Format)], err
}

func (l *Library) convertAgain(ctx context.Context, bookID string) (err error) {
	l.importing.Lock()
	defer l.importing.Unlock()
	// Another call can finish the same book while this one waits.
	if isOld, err := l.isOutdated(ctx, bookID); err != nil || !isOld {
		return err
	}
	source, err := l.store.Source(ctx, bookID)
	if err != nil {
		return err
	}
	workDir, err := os.MkdirTemp(l.importingDir(), "")
	if err != nil {
		return fmt.Errorf("create work folder: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(workDir)) }()

	format := importer.Format(source.Format)
	content, err := l.convert(ctx, format, filepath.Join(l.dataDir, source.Path), workDir, func(string, int, int) {})
	if err != nil {
		return err
	}
	return l.replace(ctx, bookID, workDir, versions[format], content)
}

func (l *Library) replace(ctx context.Context, bookID, workDir string, version int, content book.Book) error {
	place, err := l.placeIn(ctx, bookID, &content)
	if err != nil {
		return err
	}
	folder := filepath.Join("books", bookID)
	next := store.NewContent{BookID: bookID, Converter: version, Content: content, Position: place}
	if content.Cover != "" {
		next.CoverPath = filepath.Join(folder, "images", content.Cover)
	}
	images := imageSwap{current: filepath.Join(l.dataDir, folder, "images"), next: filepath.Join(workDir, "images"), old: filepath.Join(workDir, "old")}
	if err := l.store.ReplaceContent(ctx, next, images.do); err != nil {
		return errors.Join(err, images.undo())
	}
	return nil
}

// placeIn returns where the reader is in the new text, or nil for a book that was never read.
func (l *Library) placeIn(ctx context.Context, bookID string, content *book.Book) (*book.Position, error) {
	if err := l.SavePending(ctx); err != nil {
		return nil, err
	}
	saved, isRead, err := l.store.Position(ctx, bookID)
	if err != nil || !isRead {
		return nil, err
	}
	old, err := l.store.LoadText(ctx, bookID)
	if err != nil {
		return nil, err
	}
	for i := range content.Sections {
		content.Sections[i].ID = store.SectionID(bookID, i)
	}
	place := content.FindFrom(old, saved)
	return &place, nil
}

// imageSwap puts the new images of a book in the place of the old ones.
type imageSwap struct {
	current, next, old string
	done               bool
}

func (s *imageSwap) do() error {
	if err := os.Rename(s.current, s.old); err != nil {
		return fmt.Errorf("move old images away: %w", err)
	}
	if err := os.Rename(s.next, s.current); err != nil {
		return errors.Join(fmt.Errorf("move new images into place: %w", err), os.Rename(s.old, s.current))
	}
	s.done = true
	return nil
}

func (s *imageSwap) undo() error {
	if !s.done {
		return nil
	}
	return errors.Join(os.Rename(s.current, s.next), os.Rename(s.old, s.current))
}
