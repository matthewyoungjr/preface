package store

import (
	"context"
	"database/sql/driver"
	"fmt"
	"strings"
	"unicode/utf8"

	"modernc.org/sqlite"

	"bookreader/internal/book"
)

// The migrations also use this function.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("search_text", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		text, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("search_text needs text, not %T", args[0])
		}
		return book.Fold(text), nil
	})
}

// FoundBlock is a block with at least one match.
type FoundBlock struct {
	SectionID string
	Block     int
	NoteKey   string
	Text      string
}

// The index holds groups of three letters, so it cannot find fewer.
const indexedLetters = 3

// Search returns the blocks of a book that contain the words, in reading order.
func (s *Store) Search(ctx context.Context, bookID, words string, limit int) ([]FoundBlock, error) {
	words = book.Fold(words)
	condition := "instr(f.text, ?) > 0"
	if utf8.RuneCountInString(words) >= indexedLetters {
		condition = "blocks_fts MATCH ?"
		words = `"` + strings.ReplaceAll(words, `"`, `""`) + `"`
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT f.section_id, f.ordinal, b.note_key, b.text
		FROM blocks_fts f JOIN blocks b ON b.section_id = f.section_id AND b.ordinal = f.ordinal
		WHERE f.book_id = ? AND `+condition+`
		ORDER BY f.rowid LIMIT ?`, bookID, words, limit)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()
	var found []FoundBlock
	for rows.Next() {
		var f FoundBlock
		if err := rows.Scan(&f.SectionID, &f.Block, &f.NoteKey, &f.Text); err != nil {
			return nil, fmt.Errorf("read match: %w", err)
		}
		found = append(found, f)
	}
	return found, rows.Err()
}

// NoteMarks returns the HTML of the blocks that have a mark of a footnote.
func (s *Store) NoteMarks(ctx context.Context, bookID string) ([]NoteMark, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id, b.ordinal, b.html FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ? AND instr(b.html, 'data-note="') > 0`, bookID)
	if err != nil {
		return nil, fmt.Errorf("load note marks: %w", err)
	}
	defer rows.Close()
	var marks []NoteMark
	for rows.Next() {
		var m NoteMark
		if err := rows.Scan(&m.SectionID, &m.Block, &m.HTML); err != nil {
			return nil, fmt.Errorf("read note mark: %w", err)
		}
		marks = append(marks, m)
	}
	return marks, rows.Err()
}

type NoteMark struct {
	SectionID string
	Block     int
	HTML      string
}
