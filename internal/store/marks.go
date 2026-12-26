package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bookreader/internal/book"
)

var ErrNoMark = errors.New("no such highlight or bookmark")

// Highlight is a passage that the reader marked. The database refuses a colour that is not blue, amber or rose.
type Highlight struct {
	ID    string `json:"id"`
	Color string `json:"color"`
	Note  string `json:"note"`
	book.Passage
}

type Bookmark struct {
	ID string `json:"id"`
	book.Position
}

func (s *Store) AddHighlight(ctx context.Context, bookID, sectionTitle string, h Highlight, at time.Time) error {
	now := at.UTC().Format(time.RFC3339)
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO highlights (id, book_id, book_title, book_author, section_title, section_id,
			start_block, start_offset, end_block, end_offset, quote, color, note, created_at, updated_at)
		SELECT ?, id, title, author, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? FROM books WHERE id = ?`,
		h.ID, sectionTitle, h.SectionID, h.StartBlock, h.StartOffset, h.EndBlock, h.EndOffset, h.Quote, h.Color, h.Note, now, now, bookID)
	return checkChanged(result, err, "add highlight", ErrNoBook)
}

// ChangeHighlight changes the colour and the note.
func (s *Store) ChangeHighlight(ctx context.Context, id, color, note string, at time.Time) error {
	result, err := s.db.ExecContext(ctx, "UPDATE highlights SET color = ?, note = ?, updated_at = ? WHERE id = ?",
		color, note, at.UTC().Format(time.RFC3339), id)
	return checkChanged(result, err, "change highlight", ErrNoMark)
}

func (s *Store) RemoveHighlight(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM highlights WHERE id = ?", id)
	return checkChanged(result, err, "remove highlight", ErrNoMark)
}

func (s *Store) Highlights(ctx context.Context, bookID string) ([]Highlight, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, color, note, section_id, start_block, start_offset, end_block, end_offset, quote
		FROM highlights WHERE book_id = ? ORDER BY created_at, rowid`, bookID)
	if err != nil {
		return nil, fmt.Errorf("load highlights: %w", err)
	}
	defer rows.Close()
	highlights := []Highlight{}
	for rows.Next() {
		var h Highlight
		err := rows.Scan(&h.ID, &h.Color, &h.Note, &h.SectionID, &h.StartBlock, &h.StartOffset, &h.EndBlock, &h.EndOffset, &h.Quote)
		if err != nil {
			return nil, fmt.Errorf("read highlight: %w", err)
		}
		highlights = append(highlights, h)
	}
	return highlights, rows.Err()
}

func (s *Store) AddBookmark(ctx context.Context, bookID string, b Bookmark, at time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO bookmarks (id, book_id, section_id, block_ordinal, char_offset, quote, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		b.ID, bookID, b.SectionID, b.Block, b.Offset, b.Quote, at.UTC().Format(time.RFC3339))
	return checkChanged(result, err, "add bookmark", ErrNoBook)
}

func (s *Store) RemoveBookmark(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM bookmarks WHERE id = ?", id)
	return checkChanged(result, err, "remove bookmark", ErrNoMark)
}

func (s *Store) Bookmarks(ctx context.Context, bookID string) ([]Bookmark, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, section_id, block_ordinal, char_offset, quote FROM bookmarks WHERE book_id = ? ORDER BY created_at, rowid`, bookID)
	if err != nil {
		return nil, fmt.Errorf("load bookmarks: %w", err)
	}
	defer rows.Close()
	bookmarks := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.SectionID, &b.Block, &b.Offset, &b.Quote); err != nil {
			return nil, fmt.Errorf("read bookmark: %w", err)
		}
		bookmarks = append(bookmarks, b)
	}
	return bookmarks, rows.Err()
}
