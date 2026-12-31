package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/highlight"
	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/store"
)

// convertAgain reads the original file of a book again. The old version stays until the new one is complete.
func (l *Library) convertAgain(ctx context.Context, bookID string) (err error) {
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
	content.Title = source.Title
	highlight.Color(&content)
	return l.open.whileClosed(bookID, func() error {
		return l.replaceBook(ctx, bookID, workDir, source.Converter, versions[format], content)
	})
}

func (l *Library) replaceBook(ctx context.Context, bookID, workDir string, oldVersion, version int, content book.Book) error {
	for i := range content.Sections {
		content.Sections[i].ID = store.SectionID(bookID, i)
	}
	folder := filepath.Join("books", bookID)
	next := store.NewContent{BookID: bookID, Converter: version, LanguageRules: highlight.Version, Content: content}
	if content.Cover != "" {
		next.CoverPath = filepath.Join(folder, "images", content.Cover)
	}
	if err := l.movePlaces(ctx, &next); err != nil {
		return err
	}
	applyChoices(&next.Content, next.Choices)
	images := imageSwap{
		current: filepath.Join(l.dataDir, folder, "images"),
		next:    filepath.Join(workDir, "images"),
		old:     filepath.Join(l.dataDir, folder, oldImages+strconv.Itoa(oldVersion)),
	}
	if err := l.store.ReplaceContent(ctx, next, images.do); err != nil {
		return errors.Join(err, images.undo())
	}
	// The next start tries again.
	if err := os.RemoveAll(images.old); err != nil {
		slog.Warn("remove old images", "book", bookID, "error", err)
	}
	return nil
}

// movePlaces finds the reading place, the bookmarks, the highlights and the corrected listings in the new text.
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
	highlights, err := l.store.Highlights(ctx, next.BookID)
	if err != nil {
		return err
	}
	choices, err := l.store.LanguageChoices(ctx, next.BookID)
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
	moveHighlights(next, old, highlights)
	next.Choices = moveChoices(next.Content, choices)
	return nil
}

func moveHighlights(next *store.NewContent, old book.Book, highlights []store.Highlight) {
	if len(highlights) == 0 {
		return
	}
	finder := book.NewFinder(old, next.Content)
	for _, h := range highlights {
		passage, found := finder.Find(h.Passage)
		if !found {
			next.Lost = append(next.Lost, h.ID)
			continue
		}
		h.Passage = passage
		next.Highlights = append(next.Highlights, h)
	}
}

// oldImages starts the name of the folder that keeps the images of an older version during the swap. The version follows.
const oldImages = "old-images-"

// finishSwaps puts the images of a book right when the app stopped in the middle of a swap.
func (l *Library) finishSwaps(ctx context.Context) error {
	left, err := fs.Glob(os.DirFS(l.dataDir), "books/*/"+oldImages+"*")
	if err != nil {
		return fmt.Errorf("look for old images: %w", err)
	}
	for _, path := range left {
		if err := l.finishSwap(ctx, path); err != nil {
			return fmt.Errorf("finish the swap of images: %w", err)
		}
	}
	return nil
}

func (l *Library) finishSwap(ctx context.Context, path string) error {
	folder, name := filepath.Split(path)
	old := filepath.Join(l.dataDir, path)
	source, err := l.store.Source(ctx, filepath.Base(folder))
	if err != nil && !errors.Is(err, store.ErrNoBook) {
		return err
	}
	if name != oldImages+strconv.Itoa(source.Converter) {
		return os.RemoveAll(old)
	}
	// The database still has the old text, so the old images belong to it.
	images := filepath.Join(l.dataDir, folder, "images")
	return errors.Join(os.RemoveAll(images), os.Rename(old, images))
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
