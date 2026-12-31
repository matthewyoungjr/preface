package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Details are what the reader can change about a book. The original file never changes.
type Details struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Series string `json:"series"`
	// Language is a language tag. It is empty when the reader keeps the language of the book.
	Language string `json:"language"`
	// Rating is from 1 to 5, or 0.
	Rating int `json:"rating"`
	// Line is what the reader wants to remember the book by.
	Line string `json:"line"`
}

// BookInfo is what the details screen shows, next to the summary of the book.
type BookInfo struct {
	Details Details `json:"details"`
	// Language is the one that the book itself gives. It can be empty.
	Language    string `json:"language"`
	HasOwnCover bool   `json:"hasOwnCover"`
	// CharCount is the length of the text, or 0 for a book of page images.
	CharCount int `json:"charCount"`
}

func (s *Store) BookInfo(ctx context.Context, bookID string) (BookInfo, error) {
	var info BookInfo
	d := &info.Details
	err := s.db.QueryRowContext(ctx, `
		SELECT title, author, series, own_language, rating, line, language, own_cover_path != '',
			iif(EXISTS (
				SELECT 1 FROM blocks b JOIN sections s ON s.id = b.section_id WHERE s.book_id = books.id AND b.text != ''
			), char_count, 0)
		FROM books WHERE id = ?`, bookID).
		Scan(&d.Title, &d.Author, &d.Series, &d.Language, &d.Rating, &d.Line, &info.Language, &info.HasOwnCover, &info.CharCount)
	if err := checkFound(err, "load book details", ErrNoBook); err != nil {
		return BookInfo{}, err
	}
	return info, nil
}

func (s *Store) SaveDetails(ctx context.Context, bookID string, d Details) error {
	result, err := s.db.ExecContext(ctx,
		"UPDATE books SET title = ?, author = ?, series = ?, own_language = ?, rating = ?, line = ? WHERE id = ?",
		d.Title, d.Author, d.Series, d.Language, d.Rating, d.Line, bookID)
	return checkChanged(result, err, "save book details", ErrNoBook)
}

// TakeFinishing returns true only the first time for a book, and remembers it in the same step.
func (s *Store) TakeFinishing(ctx context.Context, bookID string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE books SET finishing_shown = 1 WHERE id = ? AND finishing_shown = 0", bookID)
	if err != nil {
		return false, fmt.Errorf("remember finishing screen: %w", err)
	}
	changed, err := result.RowsAffected()
	return changed == 1, err
}

// SetOwnCover returns the cover that the reader had before. Both paths are relative to the data folder, and can be empty.
func (s *Store) SetOwnCover(ctx context.Context, bookID, path string) (old string, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT own_cover_path FROM books WHERE id = ?", bookID).Scan(&old)
		if err := checkFound(err, "find old cover", ErrNoBook); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE books SET own_cover_path = ? WHERE id = ?", path, bookID); err != nil {
			return fmt.Errorf("save cover: %w", err)
		}
		return nil
	})
	return old, err
}
