package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/matthewyoungjr/quire/internal/book"
)

// Source is the original file of a book, and the version of the converter that read it.
type Source struct {
	Format    string
	Path      string
	Converter int
}

func (s *Store) Source(ctx context.Context, bookID string) (Source, error) {
	var source Source
	err := s.db.QueryRowContext(ctx, "SELECT source_format, source_path, converter FROM books WHERE id = ?", bookID).
		Scan(&source.Format, &source.Path, &source.Converter)
	if errors.Is(err, sql.ErrNoRows) {
		return Source{}, ErrNoBook
	}
	if err != nil {
		return Source{}, fmt.Errorf("find book file: %w", err)
	}
	return source, nil
}

// FindOutdated returns the ids of the books of one format with an older converter, the last opened first.
func (s *Store) FindOutdated(ctx context.Context, format string, converter int) ([]string, error) {
	ids, err := queryAll(ctx, s.db, func(rows *sql.Rows, id *string) error { return rows.Scan(id) }, `
		SELECT id FROM books
		WHERE source_format = ? AND converter < ?
		ORDER BY opened_at DESC, added_at DESC`, format, converter)
	if err != nil {
		return nil, fmt.Errorf("find old books: %w", err)
	}
	return ids, nil
}

// NewContent replaces the text of a book. The title, the author and the choices of the reader stay.
type NewContent struct {
	BookID    string
	CoverPath string
	Converter int
	Content   book.Book
	// Position is where the reader was, in the new text. It is nil for a book that was never read.
	Position *book.Position
	// Bookmarks are the ones of the book, with their places in the new text.
	Bookmarks []Bookmark
}

// ReplaceContent stores the new text, or changes nothing. It calls moveFiles just before it commits.
func (s *Store) ReplaceContent(ctx context.Context, n NewContent, moveFiles func() error) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := clearContent(ctx, tx, n); err != nil {
			return err
		}
		if err := insertContent(ctx, tx, n.BookID, n.Content); err != nil {
			return err
		}
		if n.Position != nil {
			if err := savePosition(ctx, tx, n.BookID, *n.Position, time.Now()); err != nil {
				return err
			}
		}
		if err := moveBookmarks(ctx, tx, n.Bookmarks); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE highlights SET parts = '' WHERE book_id = ?", n.BookID); err != nil {
			return fmt.Errorf("reset highlights: %w", err)
		}
		return moveFiles()
	})
}

func moveBookmarks(ctx context.Context, tx *sql.Tx, bookmarks []Bookmark) error {
	for _, b := range bookmarks {
		_, err := tx.ExecContext(ctx, "UPDATE bookmarks SET section_id = ?, block_ordinal = ?, char_offset = ?, quote = ? WHERE id = ?",
			b.SectionID, b.Block, b.Offset, b.Quote, b.ID)
		if err != nil {
			return fmt.Errorf("move bookmark: %w", err)
		}
	}
	return nil
}

// clearContent also removes the position, because it belongs to a section.
func clearContent(ctx context.Context, tx *sql.Tx, n NewContent) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE books SET language = ?, cover_path = ?, converter = ?, char_count = ?, printed_reason = ? WHERE id = ?`,
		n.Content.Language, n.CoverPath, n.Converter, n.Content.CharCount(), n.Content.Printed, n.BookID)
	if err := checkChanged(result, err, "update book", ErrNoBook); err != nil {
		return err
	}
	for _, table := range []string{"blocks_fts", "sections", "pages"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE book_id = ?", n.BookID); err != nil {
			return fmt.Errorf("remove old %s: %w", table, err)
		}
	}
	return nil
}
