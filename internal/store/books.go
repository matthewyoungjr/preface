package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"bookreader/internal/book"
)

// NewBook is a converted book with the details of its files. Paths are relative to the data folder.
type NewBook struct {
	ID           string
	SHA256       string
	SourceFormat string
	SourcePath   string
	CoverPath    string
	Converter    int
	AddedAt      time.Time
	Content      book.Book
}

// FindByHash returns the id of the book that was made from the same file.
func (s *Store) FindByHash(ctx context.Context, sha256 string) (id string, found bool, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT id FROM books WHERE sha256 = ?", sha256).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("find book by hash: %w", err)
	}
	return id, true, nil
}

// AddBook stores the whole book, or nothing.
func (s *Store) AddBook(ctx context.Context, b NewBook) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	// After a commit, this does nothing.
	defer tx.Rollback()

	if err := insertBook(ctx, tx, b); err != nil {
		return fmt.Errorf("add book: %w", err)
	}
	if err := insertSections(ctx, tx, b); err != nil {
		return fmt.Errorf("add sections: %w", err)
	}
	if err := insertContents(ctx, tx, b); err != nil {
		return fmt.Errorf("add contents: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit book: %w", err)
	}
	return nil
}

func insertBook(ctx context.Context, tx *sql.Tx, b NewBook) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO books (id, sha256, title, author, language, source_format, source_path, cover_path, converter, char_count, added_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.SHA256, b.Content.Title, b.Content.Author, b.Content.Language, b.SourceFormat, b.SourcePath,
		b.CoverPath, b.Converter, b.Content.CharCount(), b.AddedAt.UTC().Format(time.RFC3339))
	return err
}

func insertSections(ctx context.Context, tx *sql.Tx, b NewBook) error {
	insertBlock, err := tx.PrepareContext(ctx, `
		INSERT INTO blocks (section_id, ordinal, kind, html, text, language, note_key)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer insertBlock.Close()

	for i, section := range b.Content.Sections {
		id := sectionID(b.ID, i)
		_, err := tx.ExecContext(ctx,
			"INSERT INTO sections (id, book_id, ordinal, title, char_count) VALUES (?, ?, ?, ?, ?)",
			id, b.ID, i, section.Title, section.CharCount())
		if err != nil {
			return err
		}
		for j, block := range section.Blocks {
			_, err := insertBlock.ExecContext(ctx, id, j, block.Kind, block.HTML, block.Text, block.Language, block.NoteKey)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func insertContents(ctx context.Context, tx *sql.Tx, b NewBook) error {
	for i, entry := range b.Content.Contents {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO toc_entries (book_id, ordinal, depth, title, section_id, block_ordinal)
			VALUES (?, ?, ?, ?, ?, ?)`,
			b.ID, i, entry.Depth, entry.Title, sectionID(b.ID, entry.Section), entry.Block)
		if err != nil {
			return err
		}
	}
	return nil
}

// sectionID stays the same when a book is converted again, so saved positions still find their section.
func sectionID(bookID string, ordinal int) string {
	return fmt.Sprintf("%s-%d", bookID, ordinal)
}
