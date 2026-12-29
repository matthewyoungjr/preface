package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/matthewyoungjr/preface/internal/store"
)

// ErrNoHighlights means that a book has nothing to export.
var ErrNoHighlights = errors.New("no highlights in this book")

// ExportBook writes the highlights of one book to a Markdown file. It replaces the file, because the save dialog asked.
func (l *Library) ExportBook(ctx context.Context, bookID, path string) error {
	entries, err := l.notebookEntries(ctx)
	if err != nil {
		return err
	}
	entries = slices.DeleteFunc(entries, func(e store.NotebookEntry) bool { return e.BookID != bookID })
	if len(entries) == 0 {
		return ErrNoHighlights
	}
	if err := os.WriteFile(path, []byte(markdownOf(entries)), 0o644); err != nil {
		return fmt.Errorf("export book: %w", err)
	}
	return nil
}

// ExportAll writes one Markdown file for each book with highlights, and returns the number of files.
func (l *Library) ExportAll(ctx context.Context, folder string) (int, error) {
	entries, err := l.notebookEntries(ctx)
	if err != nil {
		return 0, err
	}
	books := byBook(entries)
	for i, entries := range books {
		if err := writeNewFile(folder, exportName(entries[0].Title), markdownOf(entries)); err != nil {
			return i, fmt.Errorf("export all books: %w", err)
		}
	}
	return len(books), nil
}

// writeNewFile never replaces a file. It adds a number to the name instead.
func writeNewFile(folder, name, content string) error {
	for number := 1; ; number++ {
		numbered := name
		if number > 1 {
			numbered = fmt.Sprintf("%s %d", name, number)
		}
		file, err := os.OpenFile(filepath.Join(folder, numbered+".md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = file.WriteString(content)
		return errors.Join(err, file.Close())
	}
}

const longestName = 100

// exportName makes a file name from a title, without the ending. The title comes from the book, so it can hold anything.
func exportName(title string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`/\:*?"<>|`, r):
			return ' '
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r):
			return -1
		}
		return r
	}, title)
	letters := []rune(strings.Join(strings.Fields(name), " "))
	// A dot at the start hides the file.
	name = strings.Trim(string(letters[:min(len(letters), longestName)]), ". ")
	if name == "" {
		return "Untitled"
	}
	return name
}
