package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewyoungjr/preface/internal/book"
)

var (
	ErrNoBook = errors.New("no such book")
	ErrNoPage = errors.New("no such page")
)

// NewBook is a converted book with the details of its files. Paths are relative to the data folder.
type NewBook struct {
	ID           string
	SHA256       string
	SourceFormat string
	SourcePath   string
	CoverPath    string
	Converter    int
	// LanguageRules is the version of the rules that found the code languages.
	LanguageRules int
	AddedAt       time.Time
	Content       book.Book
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
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := insertBook(ctx, tx, b); err != nil {
			return fmt.Errorf("add book: %w", err)
		}
		return insertContent(ctx, tx, b.ID, b.Content)
	})
}

func insertContent(ctx context.Context, tx *sql.Tx, bookID string, b book.Book) error {
	if err := insertSections(ctx, tx, bookID, b.Sections); err != nil {
		return fmt.Errorf("add sections: %w", err)
	}
	if err := insertSearchText(ctx, tx, bookID); err != nil {
		return fmt.Errorf("add search text: %w", err)
	}
	if err := insertPages(ctx, tx, bookID, b.Pages); err != nil {
		return fmt.Errorf("add pages: %w", err)
	}
	if err := insertContents(ctx, tx, bookID, b.Contents); err != nil {
		return fmt.Errorf("add contents: %w", err)
	}
	return nil
}

func insertBook(ctx context.Context, tx *sql.Tx, b NewBook) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO books (id, sha256, title, author, language, source_format, source_path, cover_path, converter, char_count, printed_reason, added_at,
			subjects, language_rules)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.SHA256, b.Content.Title, b.Content.Author, b.Content.Language, b.SourceFormat, b.SourcePath,
		b.CoverPath, b.Converter, b.Content.CharCount(), b.Content.Printed, timestamp(b.AddedAt),
		strings.Join(b.Content.Subjects, "\n"), b.LanguageRules)
	return err
}

func insertSections(ctx context.Context, tx *sql.Tx, bookID string, sections []book.Section) error {
	insertBlock, err := tx.PrepareContext(ctx, `
		INSERT INTO blocks (section_id, ordinal, kind, html, text, given_language, found_language, language, note_key, page, page_starts)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, nullif(?, 0), ?)`)
	if err != nil {
		return err
	}
	defer insertBlock.Close()

	for i, section := range sections {
		id := SectionID(bookID, i)
		_, err := tx.ExecContext(ctx,
			"INSERT INTO sections (id, book_id, ordinal, title, char_count, page) VALUES (?, ?, ?, ?, ?, nullif(?, 0))",
			id, bookID, i, section.Title, section.CharCount(), section.Page)
		if err != nil {
			return err
		}
		for j, block := range section.Blocks {
			starts, err := json.Marshal(append([]int{}, block.PageStarts...))
			if err != nil {
				return err
			}
			_, err = insertBlock.ExecContext(ctx, id, j, block.Kind, block.HTML, block.Text,
				block.GivenLanguage, block.FoundLanguage, block.Language, block.NoteKey, block.Page, string(starts))
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// insertSearchText keeps the reading order, because a search returns the rows in the order of their insertion.
func insertSearchText(ctx context.Context, tx *sql.Tx, bookID string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO blocks_fts (text, book_id, section_id, ordinal)
		SELECT search_text(b.text), s.book_id, s.id, b.ordinal
		FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ? AND b.text != ''
		ORDER BY s.ordinal, b.ordinal`, bookID)
	return err
}

func insertPages(ctx context.Context, tx *sql.Tx, bookID string, pages []book.PageSize) error {
	for i, page := range pages {
		_, err := tx.ExecContext(ctx, "INSERT INTO pages (book_id, number, width, height) VALUES (?, ?, ?, ?)",
			bookID, i+1, page.Width, page.Height)
		if err != nil {
			return err
		}
	}
	return nil
}

func insertContents(ctx context.Context, tx *sql.Tx, bookID string, contents []book.ContentsEntry) error {
	for i, entry := range contents {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO toc_entries (book_id, ordinal, depth, title, section_id, block_ordinal)
			VALUES (?, ?, ?, ?, ?, ?)`,
			bookID, i, entry.Depth, entry.Title, SectionID(bookID, entry.Section), entry.Block)
		if err != nil {
			return err
		}
	}
	return nil
}

// SectionID stays the same when a book is converted again, so saved positions still find their section.
func SectionID(bookID string, ordinal int) string {
	return fmt.Sprintf("%s-%d", bookID, ordinal)
}

// Status is where the reader is with a book.
type Status string

const (
	Unread   Status = "unread"
	Reading  Status = "reading"
	Finished Status = "finished"
)

// SetStatus keeps the saved position, also for a book that is unread again.
func (s *Store) SetStatus(ctx context.Context, bookID string, status Status) error {
	result, err := s.db.ExecContext(ctx, "UPDATE books SET status = ? WHERE id = ?", status, bookID)
	return checkChanged(result, err, "save status", ErrNoBook)
}

// BookSummary is one book in the library.
type BookSummary struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	// Cover is the name of the cover file. It changes when the cover does, and is empty for a book without one.
	Cover  string `json:"cover"`
	Status Status `json:"status"`
	// OpenedAt is empty for a book that was never opened.
	OpenedAt string `json:"openedAt"`
	// Collections are the ids of the collections with this book.
	Collections []string `json:"collections"`
	// Started is true when the book has a saved position. The fields below need one.
	Started bool   `json:"started"`
	Percent int    `json:"percent"`
	Quote   string `json:"quote"`
	Chapter string `json:"chapter"`
}

// ListBooks returns the last opened book first, then the newest.
func (s *Store) ListBooks(ctx context.Context) ([]BookSummary, error) {
	books, err := queryAll(ctx, s.db, func(rows *sql.Rows, b *BookSummary) error {
		var cover string
		var collections []byte
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &cover, &b.Status, &b.OpenedAt, &collections,
			&b.Started, &b.Quote, &b.Chapter, &b.Percent); err != nil {
			return err
		}
		if cover != "" {
			b.Cover = filepath.Base(cover)
		}
		return json.Unmarshal(collections, &b.Collections)
	}, `
		SELECT b.id, b.title, b.author, coalesce(nullif(b.own_cover_path, ''), b.cover_path), b.status, coalesce(b.opened_at, ''),
			(SELECT json_group_array(collection_id) FROM collection_books WHERE book_id = b.id),
			p.book_id IS NOT NULL, coalesce(p.quote, ''), coalesce(s.title, ''),
			coalesce(100 * (
				p.char_offset
				+ (SELECT coalesce(sum(char_count), 0) FROM sections WHERE book_id = b.id AND ordinal < s.ordinal)
				+ (SELECT coalesce(sum(max(length(text), 1)), 0) FROM blocks
					WHERE section_id = s.id AND ordinal < p.block_ordinal AND kind != 'note')
			) / nullif(b.char_count, 0), 0)
		FROM books b
		LEFT JOIN positions p ON p.book_id = b.id
		LEFT JOIN sections s ON s.id = p.section_id
		ORDER BY b.opened_at DESC, b.added_at DESC, b.rowid DESC`)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	return books, nil
}

// CoverPath returns the cover file, relative to the data folder. It is empty for a book without a cover.
func (s *Store) CoverPath(ctx context.Context, id string) (string, error) {
	var path string
	err := s.db.QueryRowContext(ctx, "SELECT coalesce(nullif(own_cover_path, ''), cover_path) FROM books WHERE id = ?", id).Scan(&path)
	if err := checkFound(err, "find cover", ErrNoBook); err != nil {
		return "", err
	}
	return path, nil
}

// PageSource returns the PDF that a page image comes from, relative to the data folder.
func (s *Store) PageSource(ctx context.Context, bookID string, page int) (string, error) {
	var path string
	err := s.db.QueryRowContext(ctx,
		"SELECT b.source_path FROM books b JOIN pages p ON p.book_id = b.id WHERE b.id = ? AND p.number = ?", bookID, page).Scan(&path)
	if err := checkFound(err, "find page", ErrNoPage); err != nil {
		return "", err
	}
	return path, nil
}

// RemoveBook deletes the book with its sections, contents, position and bookmarks. Highlights stay unless withHighlights is true.
func (s *Store) RemoveBook(ctx context.Context, id string, withHighlights bool) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// A highlight that stays takes the last title and author with it.
		change := `UPDATE highlights SET (book_title, book_author) = (SELECT title, author FROM books WHERE id = book_id) WHERE book_id = ?`
		if withHighlights {
			change = "DELETE FROM highlights WHERE book_id = ?"
		}
		if _, err := tx.ExecContext(ctx, change, id); err != nil {
			return fmt.Errorf("part highlights from book: %w", err)
		}
		// Foreign keys do not reach this table.
		if _, err := tx.ExecContext(ctx, "DELETE FROM blocks_fts WHERE book_id = ?", id); err != nil {
			return fmt.Errorf("remove search text: %w", err)
		}
		result, err := tx.ExecContext(ctx, "DELETE FROM books WHERE id = ?", id)
		return checkChanged(result, err, "remove book", ErrNoBook)
	})
}

// checkChanged returns missing when a statement found no row to change.
func checkChanged(result sql.Result, err error, action string, missing error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if count == 0 {
		return missing
	}
	return nil
}

// checkFound returns missing when a query found no row.
func checkFound(err error, action string, missing error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}
