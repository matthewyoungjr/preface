package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"bookreader/internal/book"
)

var ErrNoSection = errors.New("no such section")

// LoadText returns the book with all its text, but without HTML and images.
func (s *Store) LoadText(ctx context.Context, bookID string) (book.Book, error) {
	var b book.Book
	err := s.db.QueryRowContext(ctx, "SELECT title, author, language FROM books WHERE id = ?", bookID).
		Scan(&b.Title, &b.Author, &b.Language)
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
	rows, err := s.db.QueryContext(ctx, "SELECT id, title FROM sections WHERE book_id = ? ORDER BY ordinal", bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sections []book.Section
	for rows.Next() {
		var section book.Section
		if err := rows.Scan(&section.ID, &section.Title); err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}
	return sections, rows.Err()
}

func (s *Store) loadBlockText(ctx context.Context, bookID string, sections []book.Section) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.ordinal, b.kind, b.text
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
		if err := rows.Scan(&section, &block.Kind, &block.Text); err != nil {
			return err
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

func (s *Store) loadBlocks(ctx context.Context, sectionID string) ([]book.Block, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT kind, html, text, language, note_key, coalesce(page, 0) FROM blocks WHERE section_id = ? ORDER BY ordinal", sectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var blocks []book.Block
	for rows.Next() {
		var b book.Block
		if err := rows.Scan(&b.Kind, &b.HTML, &b.Text, &b.Language, &b.NoteKey, &b.Page); err != nil {
			return nil, err
		}
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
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
	_, err := s.db.ExecContext(ctx, `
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
