package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"bookreader/internal/book"
)

var (
	ErrNoSection = errors.New("no such section")
	ErrNoNote    = errors.New("no such note")
)

// LoadText returns the book with all its text, but without HTML and images.
func (s *Store) LoadText(ctx context.Context, bookID string) (book.Book, error) {
	var b book.Book
	err := s.db.QueryRowContext(ctx, "SELECT title, author, language, printed_reason FROM books WHERE id = ?", bookID).
		Scan(&b.Title, &b.Author, &b.Language, &b.Printed)
	if errors.Is(err, sql.ErrNoRows) {
		return book.Book{}, ErrNoBook
	}
	if err != nil {
		return book.Book{}, fmt.Errorf("load book: %w", err)
	}
	if b.Sections, err = s.loadSections(ctx, bookID); err != nil {
		return book.Book{}, fmt.Errorf("load sections: %w", err)
	}
	if err := s.loadBlockText(ctx, bookID, b.Sections); err != nil {
		return book.Book{}, fmt.Errorf("load text: %w", err)
	}
	if b.Contents, err = s.loadContents(ctx, bookID); err != nil {
		return book.Book{}, fmt.Errorf("load contents: %w", err)
	}
	if b.Pages, err = s.loadPages(ctx, bookID); err != nil {
		return book.Book{}, fmt.Errorf("load pages: %w", err)
	}
	return b, nil
}

func (s *Store) loadPages(ctx context.Context, bookID string) ([]book.PageSize, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT width, height FROM pages WHERE book_id = ? ORDER BY number", bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages []book.PageSize
	for rows.Next() {
		var page book.PageSize
		if err := rows.Scan(&page.Width, &page.Height); err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func (s *Store) loadSections(ctx context.Context, bookID string) ([]book.Section, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, title, coalesce(page, 0) FROM sections WHERE book_id = ? ORDER BY ordinal", bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sections []book.Section
	for rows.Next() {
		var section book.Section
		if err := rows.Scan(&section.ID, &section.Title, &section.Page); err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}
	return sections, rows.Err()
}

func (s *Store) loadBlockText(ctx context.Context, bookID string, sections []book.Section) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.ordinal, b.kind, b.text, coalesce(b.page, 0), b.page_starts
		FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ?
		ORDER BY s.ordinal, b.ordinal`, bookID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var section int
		var block book.Block
		var starts []byte
		if err := rows.Scan(&section, &block.Kind, &block.Text, &block.Page, &starts); err != nil {
			return err
		}
		if err := json.Unmarshal(starts, &block.PageStarts); err != nil {
			return fmt.Errorf("read page starts: %w", err)
		}
		sections[section].Blocks = append(sections[section].Blocks, block)
	}
	return rows.Err()
}

func (s *Store) loadContents(ctx context.Context, bookID string) ([]book.ContentsEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.title, t.depth, s.ordinal, t.block_ordinal
		FROM toc_entries t JOIN sections s ON s.id = t.section_id
		WHERE t.book_id = ?
		ORDER BY t.ordinal`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var contents []book.ContentsEntry
	for rows.Next() {
		var entry book.ContentsEntry
		if err := rows.Scan(&entry.Title, &entry.Depth, &entry.Section, &entry.Block); err != nil {
			return nil, err
		}
		contents = append(contents, entry)
	}
	return contents, rows.Err()
}

// LoadSection returns one section with its HTML, and the id of its book.
func (s *Store) LoadSection(ctx context.Context, id string) (bookID string, section book.Section, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT book_id, id, title FROM sections WHERE id = ?", id).
		Scan(&bookID, &section.ID, &section.Title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", book.Section{}, ErrNoSection
	}
	if err != nil {
		return "", book.Section{}, fmt.Errorf("load section: %w", err)
	}
	if section.Blocks, err = s.loadBlocks(ctx, id); err != nil {
		return "", book.Section{}, fmt.Errorf("load blocks: %w", err)
	}
	return bookID, section, nil
}

// Note returns the HTML of a footnote.
func (s *Store) Note(ctx context.Context, bookID, key string) (string, error) {
	var html string
	err := s.db.QueryRowContext(ctx, `
		SELECT b.html FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ? AND b.note_key = ? AND b.note_key != ''`, bookID, key).Scan(&html)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoNote
	}
	if err != nil {
		return "", fmt.Errorf("load note: %w", err)
	}
	return html, nil
}

func (s *Store) loadBlocks(ctx context.Context, sectionID string) ([]book.Block, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT kind, html, text, language, note_key, coalesce(page, 0), page_starts FROM blocks WHERE section_id = ? ORDER BY ordinal", sectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var blocks []book.Block
	for rows.Next() {
		var b book.Block
		var starts []byte
		if err := rows.Scan(&b.Kind, &b.HTML, &b.Text, &b.Language, &b.NoteKey, &b.Page, &starts); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(starts, &b.PageStarts); err != nil {
			return nil, fmt.Errorf("read page starts: %w", err)
		}
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
}

// Layout holds how a book opens. Choice is "book", "printed", or empty when the reader never chose.
type Layout struct {
	Choice string
	// Told is true when the reader knows why the book opens as printed.
	Told bool
}

func (s *Store) Layout(ctx context.Context, bookID string) (Layout, error) {
	var l Layout
	err := s.db.QueryRowContext(ctx, "SELECT layout, printed_told FROM books WHERE id = ?", bookID).Scan(&l.Choice, &l.Told)
	if errors.Is(err, sql.ErrNoRows) {
		return Layout{}, ErrNoBook
	}
	if err != nil {
		return Layout{}, fmt.Errorf("load layout: %w", err)
	}
	return l, nil
}

func (s *Store) SaveLayout(ctx context.Context, bookID, choice string) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE books SET layout = ? WHERE id = ?", choice, bookID); err != nil {
		return fmt.Errorf("save layout: %w", err)
	}
	return nil
}

// MarkTold remembers that the reader has seen why the book opens as printed.
func (s *Store) MarkTold(ctx context.Context, bookID string) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE books SET printed_told = 1 WHERE id = ?", bookID); err != nil {
		return fmt.Errorf("mark reason as told: %w", err)
	}
	return nil
}

func (s *Store) MarkOpened(ctx context.Context, bookID string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE books SET opened_at = ? WHERE id = ?", at.UTC().Format(time.RFC3339), bookID)
	if err != nil {
		return fmt.Errorf("mark book as opened: %w", err)
	}
	return nil
}

// Position returns the saved position. A book that was never read has none.
func (s *Store) Position(ctx context.Context, bookID string) (p book.Position, found bool, err error) {
	err = s.db.QueryRowContext(ctx,
		"SELECT section_id, block_ordinal, char_offset, quote FROM positions WHERE book_id = ?", bookID).
		Scan(&p.SectionID, &p.Block, &p.Offset, &p.Quote)
	if errors.Is(err, sql.ErrNoRows) {
		return book.Position{}, false, nil
	}
	if err != nil {
		return book.Position{}, false, fmt.Errorf("load position: %w", err)
	}
	return p, true, nil
}

func (s *Store) SavePosition(ctx context.Context, bookID string, p book.Position, at time.Time) error {
	return savePosition(ctx, s.db, bookID, p, at)
}

// execer is the database or a transaction.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func savePosition(ctx context.Context, db execer, bookID string, p book.Position, at time.Time) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO positions (book_id, section_id, block_ordinal, char_offset, quote, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (book_id) DO UPDATE SET
			section_id = excluded.section_id, block_ordinal = excluded.block_ordinal,
			char_offset = excluded.char_offset, quote = excluded.quote, updated_at = excluded.updated_at`,
		bookID, p.SectionID, p.Block, p.Offset, p.Quote, at.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save position: %w", err)
	}
	return nil
}
