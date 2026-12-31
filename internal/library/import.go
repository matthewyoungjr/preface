package library

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/highlight"
	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/importer/epub"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/store"
)

type ImportStatus string

const (
	Added       ImportStatus = "added"
	Duplicate   ImportStatus = "duplicate"
	Damaged     ImportStatus = "damaged"
	Protected   ImportStatus = "protected"
	Password    ImportStatus = "password"
	TooLarge    ImportStatus = "too-large"
	Unsupported ImportStatus = "unsupported"
	Failed      ImportStatus = "failed"
)

var messages = map[ImportStatus]string{
	Added:       "Added",
	Duplicate:   "You already have this book",
	Damaged:     "The file is damaged and can't be opened",
	Protected:   "Protected by the store it came from, so it can't be read here",
	Password:    "Needs a password, so it can't be read here",
	TooLarge:    "This file is too large to import",
	Unsupported: "This type of file isn't supported yet",
	Failed:      "This file couldn't be added",
}

var versions = map[importer.Format]int{importer.EPUB: epub.Version, importer.PDF: pdf.Version}

// ImportResult tells what happened to one file. BookID is set when the book is in the library.
type ImportResult struct {
	Path    string       `json:"path"`
	Status  ImportStatus `json:"status"`
	Message string       `json:"message"`
	BookID  string       `json:"bookId"`
}

// ImportProgress counts the parts of the file that is being converted.
type ImportProgress struct {
	Path string `json:"path"`
	// Unit is "chapter" or "page".
	Unit  string `json:"unit"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// ImportBooks adds the files one by one. A bad file does not stop the others.
// When ctx ends, it returns the results so far and the reason.
func (l *Library) ImportBooks(ctx context.Context, paths []string, report func(ImportProgress)) ([]ImportResult, error) {
	var results []ImportResult
	for _, path := range paths {
		id, status, err := l.importBook(ctx, path, report)
		if ctx.Err() != nil && status != Added {
			return results, ctx.Err()
		}
		if status == Failed {
			slog.Error("import failed", "path", path, "error", err)
		}
		results = append(results, ImportResult{Path: path, Status: status, Message: messages[status], BookID: id})
	}
	return results, nil
}

func (l *Library) importBook(ctx context.Context, path string, report func(ImportProgress)) (string, ImportStatus, error) {
	l.importing.Lock()
	defer l.importing.Unlock()
	id, isNew, err := l.addFile(ctx, path, report)
	switch {
	case err != nil:
		return "", failureStatus(err), err
	case !isNew:
		return id, Duplicate, nil
	}
	return id, Added, nil
}

func failureStatus(err error) ImportStatus {
	switch {
	case errors.Is(err, importer.ErrDamaged):
		return Damaged
	case errors.Is(err, importer.ErrProtected):
		return Protected
	case errors.Is(err, importer.ErrPassword):
		return Password
	case errors.Is(err, importer.ErrTooLarge):
		return TooLarge
	case errors.Is(err, importer.ErrUnsupported):
		return Unsupported
	}
	return Failed
}

// addFile works in a temporary folder until the book is complete.
func (l *Library) addFile(ctx context.Context, path string, report func(ImportProgress)) (id string, isNew bool, err error) {
	format, err := importer.Check(path, l.limits)
	if err != nil {
		return "", false, err
	}
	workDir, err := os.MkdirTemp(l.importingDir(), "")
	if err != nil {
		return "", false, fmt.Errorf("create work folder: %w", err)
	}
	// After a successful import the folder has moved, and this does nothing.
	defer func() { err = errors.Join(err, os.RemoveAll(workDir)) }()

	original := filepath.Join(workDir, "original."+string(format))
	hash, err := copyAndHash(original, path, l.limits.SourceBytes)
	if err != nil {
		return "", false, err
	}
	existing, found, err := l.store.FindByHash(ctx, hash)
	if err != nil || found {
		return existing, false, err
	}
	content, err := l.convert(ctx, format, original, workDir, func(unit string, done, total int) {
		report(ImportProgress{Path: path, Unit: unit, Done: done, Total: total})
	})
	if err != nil {
		return "", false, err
	}
	if content.Title == "" {
		content.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	highlight.Color(&content)
	id, err = l.storeBook(ctx, workDir, hash, format, content)
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

// convert puts the images in a new folder "images" in workDir.
func (l *Library) convert(ctx context.Context, format importer.Format, original, workDir string, report func(unit string, done, total int)) (book.Book, error) {
	imageDir := filepath.Join(workDir, "images")
	if err := os.Mkdir(imageDir, 0o700); err != nil {
		return book.Book{}, fmt.Errorf("create image folder: %w", err)
	}
	var content book.Book
	var err error
	if format == importer.PDF {
		content, err = pdf.Convert(ctx, l.pdf, original, imageDir, l.limits, func(done, total int) { report("page", done, total) })
	} else {
		content, err = epub.Convert(ctx, original, imageDir, l.limits, func(done, total int) { report("chapter", done, total) })
	}
	if err != nil {
		return book.Book{}, err
	}
	return content, nil
}

// storeBook moves the finished folder into place and stores the book. It undoes the move when the store fails.
func (l *Library) storeBook(ctx context.Context, workDir, hash string, format importer.Format, content book.Book) (string, error) {
	id := rand.Text()
	bookPath := filepath.Join("books", id)
	bookDir := filepath.Join(l.dataDir, bookPath)
	if err := os.Rename(workDir, bookDir); err != nil {
		return "", fmt.Errorf("move book into place: %w", err)
	}
	newBook := store.NewBook{
		ID:            id,
		SHA256:        hash,
		SourceFormat:  string(format),
		SourcePath:    filepath.Join(bookPath, "original."+string(format)),
		Converter:     versions[format],
		LanguageRules: highlight.Version,
		AddedAt:       time.Now(),
		Content:       content,
	}
	if content.Cover != "" {
		newBook.CoverPath = filepath.Join(bookPath, "images", content.Cover)
	}
	if err := l.store.AddBook(ctx, newBook); err != nil {
		return "", errors.Join(err, os.RemoveAll(bookDir))
	}
	return id, nil
}

// copyAndHash copies the file and returns its SHA-256. The copy cannot change during the conversion.
func copyAndHash(to, from string, limit int64) (hash string, err error) {
	source, err := os.Open(from)
	if err != nil {
		return "", fmt.Errorf("open book: %w", err)
	}
	defer source.Close()
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create copy: %w", err)
	}
	defer func() { err = errors.Join(err, target.Close()) }()

	digest := sha256.New()
	written, err := io.Copy(io.MultiWriter(target, digest), io.LimitReader(source, limit+1))
	if err != nil {
		return "", fmt.Errorf("copy book: %w", err)
	}
	if written > limit {
		return "", importer.ErrTooLarge
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
