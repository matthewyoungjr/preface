package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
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
	now := timestamp(at)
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
		color, note, timestamp(at), id)
	return checkChanged(result, err, "change highlight", ErrNoMark)
}

func (s *Store) RemoveHighlight(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM highlights WHERE id = ?", id)
	return checkChanged(result, err, "remove highlight", ErrNoMark)
}

func (s *Store) Highlights(ctx context.Context, bookID string) ([]Highlight, error) {
	highlights, err := queryAll(ctx, s.db, func(rows *sql.Rows, h *Highlight) error {
		return rows.Scan(&h.ID, &h.Color, &h.Note, &h.SectionID, &h.StartBlock, &h.StartOffset, &h.EndBlock, &h.EndOffset, &h.Quote)
	}, `
		SELECT id, color, note, section_id, start_block, start_offset, end_block, end_offset, quote
		FROM highlights WHERE book_id = ? ORDER BY created_at, rowid`, bookID)
	if err != nil {
		return nil, fmt.Errorf("load highlights: %w", err)
	}
	return highlights, nil
}

func (s *Store) AddBookmark(ctx context.Context, bookID string, b Bookmark, at time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO bookmarks (id, book_id, section_id, block_ordinal, char_offset, quote, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		b.ID, bookID, b.SectionID, b.Block, b.Offset, b.Quote, timestamp(at))
	return checkChanged(result, err, "add bookmark", ErrNoBook)
}

func (s *Store) RemoveBookmark(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM bookmarks WHERE id = ?", id)
	return checkChanged(result, err, "remove bookmark", ErrNoMark)
}

func (s *Store) Bookmarks(ctx context.Context, bookID string) ([]Bookmark, error) {
	bookmarks, err := queryAll(ctx, s.db, func(rows *sql.Rows, b *Bookmark) error {
		return rows.Scan(&b.ID, &b.SectionID, &b.Block, &b.Offset, &b.Quote)
	}, "SELECT id, section_id, block_ordinal, char_offset, quote FROM bookmarks WHERE book_id = ? ORDER BY created_at, rowid", bookID)
	if err != nil {
		return nil, fmt.Errorf("load bookmarks: %w", err)
	}
	return bookmarks, nil
}
