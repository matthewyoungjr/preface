package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
)

// Source is the original file of a book, and the version of the converter that read it.
type Source struct {
	Format    string
	Path      string
	Converter int
	// Title is the one in the library.
	Title string
}

func (s *Store) Source(ctx context.Context, bookID string) (Source, error) {
	var source Source
	err := s.db.QueryRowContext(ctx, "SELECT source_format, source_path, converter, title FROM books WHERE id = ?", bookID).
		Scan(&source.Format, &source.Path, &source.Converter, &source.Title)
	if err := checkFound(err, "find book file", ErrNoBook); err != nil {
		return Source{}, err
	}
	return source, nil
}

// FindOutdated returns the ids of the books of one format with an older converter, the last opened first.
// It leaves out the books that already failed with the new converter.
func (s *Store) FindOutdated(ctx context.Context, format string, converter int) ([]string, error) {
	ids, err := queryAll(ctx, s.db, scanText, `
		SELECT id FROM books
		WHERE source_format = ? AND converter < ? AND failed_converter < ?
		ORDER BY opened_at DESC, added_at DESC`, format, converter, converter)
	if err != nil {
		return nil, fmt.Errorf("find old books: %w", err)
	}
	return ids, nil
}

// MarkFailed remembers that a converter can't read a book, so the app does not try again at each start.
func (s *Store) MarkFailed(ctx context.Context, bookID string, converter int) error {
	result, err := s.db.ExecContext(ctx, "UPDATE books SET failed_converter = ? WHERE id = ?", converter, bookID)
	return checkChanged(result, err, "remember failed book", ErrNoBook)
}

// NewContent replaces the text of a book. The title, the author and the choices of the reader stay.
type NewContent struct {
	BookID    string
	CoverPath string
	Converter int
	// LanguageRules is the version of the rules that found the code languages.
	LanguageRules int
	Content       book.Book
	// Position is where the reader was, in the new text. It is nil for a book that was never read.
	Position *book.Position
	// Bookmarks are the ones of the book, with their places in the new text.
	Bookmarks []Bookmark
	// Highlights are the ones that are in the new text, with their new places and quotes.
	Highlights []Highlight
	// Lost are the ids of the highlights that are not in the new text. They stay as they are.
	Lost []string
	// Choices are the code languages that the reader chose, with their places in the new text.
	Choices LanguageChoices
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
		if err := moveHighlights(ctx, tx, n); err != nil {
			return err
		}
		if err := replaceChoices(ctx, tx, n.BookID, n.Choices); err != nil {
			return err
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

// moveHighlights also empties the parts, because the Notebook must look them up again.
func moveHighlights(ctx context.Context, tx *sql.Tx, n NewContent) error {
	if _, err := tx.ExecContext(ctx, "UPDATE highlights SET parts = '', lost = 0 WHERE book_id = ?", n.BookID); err != nil {
		return fmt.Errorf("reset highlights: %w", err)
	}
	for _, h := range n.Highlights {
		_, err := tx.ExecContext(ctx, `
			UPDATE highlights SET section_id = ?, start_block = ?, start_offset = ?, end_block = ?, end_offset = ?, quote = ? WHERE id = ?`,
			h.SectionID, h.StartBlock, h.StartOffset, h.EndBlock, h.EndOffset, h.Quote, h.ID)
		if err != nil {
			return fmt.Errorf("move highlight: %w", err)
		}
	}
	for _, id := range n.Lost {
		if _, err := tx.ExecContext(ctx, "UPDATE highlights SET lost = 1 WHERE id = ?", id); err != nil {
			return fmt.Errorf("mark lost highlight: %w", err)
		}
	}
	return nil
}

// clearContent also removes the position, because it belongs to a section.
func clearContent(ctx context.Context, tx *sql.Tx, n NewContent) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE books SET language = ?, cover_path = ?, converter = ?, char_count = ?, printed_reason = ?,
			subjects = ?, language_rules = ? WHERE id = ?`,
		n.Content.Language, n.CoverPath, n.Converter, n.Content.CharCount(), n.Content.Printed,
		strings.Join(n.Content.Subjects, "\n"), n.LanguageRules, n.BookID)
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
