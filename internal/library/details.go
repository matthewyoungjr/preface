package library

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewyoungjr/preface/internal/store"
)

const (
	maxCoverSize   = 20 << 20
	maxCoverPixels = 50_000_000
)

var (
	ErrNoTitle     = errors.New("a book needs a title")
	ErrCoverTooBig = errors.New("the image is too big")
	ErrNoImage     = errors.New("the file is not a complete PNG or JPEG image")
)

func (l *Library) BookInfo(ctx context.Context, bookID string) (store.BookInfo, error) {
	return l.store.BookInfo(ctx, bookID)
}

func (l *Library) SaveDetails(ctx context.Context, bookID string, d store.Details) error {
	return l.replaceDraft(func() error { return l.saveDetails(ctx, bookID, d) })
}

func (l *Library) saveDetails(ctx context.Context, bookID string, d store.Details) error {
	d.Title, d.Author, d.Series = strings.TrimSpace(d.Title), strings.TrimSpace(d.Author), strings.TrimSpace(d.Series)
	d.Line = strings.TrimSpace(d.Line)
	if d.Title == "" {
		return ErrNoTitle
	}
	return l.store.SaveDetails(ctx, bookID, d)
}

// TakeFinishing is true when the Finishing screen of a book is due. Each book shows it once.
func (l *Library) TakeFinishing(ctx context.Context, bookID string) (bool, error) {
	return l.store.TakeFinishing(ctx, bookID)
}

// SetCover keeps a copy of the image next to the book. The cover of the book itself stays.
func (l *Library) SetCover(ctx context.Context, bookID, imagePath string) error {
	// An id that the store knows is safe in a path.
	if _, err := l.store.BookInfo(ctx, bookID); err != nil {
		return err
	}
	content, format, err := readCover(imagePath)
	if err != nil {
		return err
	}
	// A new name also makes the window load the new image.
	cover := filepath.Join("books", bookID, "cover-"+rand.Text()+"."+format)
	if err := os.WriteFile(filepath.Join(l.dataDir, cover), content, 0o600); err != nil {
		return fmt.Errorf("copy cover: %w", err)
	}
	if err := l.replaceCover(ctx, bookID, cover); err != nil {
		return errors.Join(err, os.Remove(filepath.Join(l.dataDir, cover)))
	}
	return nil
}

// RemoveCover brings back the cover of the book itself.
func (l *Library) RemoveCover(ctx context.Context, bookID string) error {
	return l.replaceCover(ctx, bookID, "")
}

func (l *Library) replaceCover(ctx context.Context, bookID, cover string) error {
	old, err := l.store.SetOwnCover(ctx, bookID, cover)
	if err != nil || old == "" {
		return err
	}
	// The new cover is saved, so a file that stays only takes space.
	if err := os.Remove(filepath.Join(l.dataDir, old)); err != nil {
		slog.Warn("remove old cover", "error", err)
	}
	return nil
}

// readCover returns the file as it is, and "png" or "jpeg".
func readCover(path string) (content []byte, format string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("open cover: %w", err)
	}
	defer file.Close()
	content, err = io.ReadAll(io.LimitReader(file, maxCoverSize+1))
	if err != nil {
		return nil, "", fmt.Errorf("read cover: %w", err)
	}
	if len(content) > maxCoverSize {
		return nil, "", ErrCoverTooBig
	}
	format, err = checkImage(content)
	if err != nil {
		return nil, "", err
	}
	return content, format, nil
}

// checkImage reads the size first, because a small file can hold a huge image.
func checkImage(content []byte) (format string, err error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoImage, err)
	}
	if config.Width*config.Height > maxCoverPixels {
		return "", ErrCoverTooBig
	}
	if _, _, err := image.Decode(bytes.NewReader(content)); err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoImage, err)
	}
	return format, nil
}
