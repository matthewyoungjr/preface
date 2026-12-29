package library

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/store"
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
	err := l.convertIfOutdated(ctx, bookID)
	if err != nil && !errors.Is(err, store.ErrNoBook) && ctx.Err() == nil {
		slog.Error("convert book again", "book", bookID, "error", err)
	}
}

func (l *Library) convertIfOutdated(ctx context.Context, bookID string) error {
	source, err := l.store.Source(ctx, bookID)
	if err != nil || !isOutdated(source) {
		return err
	}
	l.importing.Lock()
	defer l.importing.Unlock()
	// Another call can finish the same book while this one waits.
	source, err = l.store.Source(ctx, bookID)
	if err != nil || !isOutdated(source) {
		return err
	}
	return l.convertAgain(ctx, bookID, source)
}

func isOutdated(source store.Source) bool {
	return source.Converter < versions[importer.Format(source.Format)]
}

func (l *Library) convertAgain(ctx context.Context, bookID string, source store.Source) (err error) {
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
	return l.replaceBook(ctx, bookID, workDir, versions[format], content)
}

func (l *Library) replaceBook(ctx context.Context, bookID, workDir string, version int, content book.Book) error {
	for i := range content.Sections {
		content.Sections[i].ID = store.SectionID(bookID, i)
	}
	folder := filepath.Join("books", bookID)
	next := store.NewContent{BookID: bookID, Converter: version, Content: content}
	if content.Cover != "" {
		next.CoverPath = filepath.Join(folder, "images", content.Cover)
	}
	if err := l.movePlaces(ctx, &next); err != nil {
		return err
	}
	images := imageSwap{
		current: filepath.Join(l.dataDir, folder, "images"),
		next:    filepath.Join(workDir, "images"),
		old:     filepath.Join(workDir, "old"),
	}
	if err := l.store.ReplaceContent(ctx, next, images.do); err != nil {
		return errors.Join(err, images.undo())
	}
	return nil
}

// movePlaces finds the reading place and the bookmarks in the new text.
// Highlights need no move, because OpenBook finds each of them by its whole quote.
func (l *Library) movePlaces(ctx context.Context, next *store.NewContent) error {
	if err := l.SavePending(ctx); err != nil {
		return err
	}
	saved, isRead, err := l.store.Position(ctx, next.BookID)
	if err != nil {
		return err
	}
	bookmarks, err := l.store.Bookmarks(ctx, next.BookID)
	if err != nil {
		return err
	}
	old, err := l.store.LoadText(ctx, next.BookID)
	if err != nil {
		return err
	}
	if isRead {
		place := next.Content.FindFrom(old, saved)
		next.Position = &place
	}
	for _, b := range bookmarks {
		b.Position = next.Content.FindFrom(old, b.Position)
		next.Bookmarks = append(next.Bookmarks, b)
	}
	return nil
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
