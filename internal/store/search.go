package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"unicode/utf8"

	"modernc.org/sqlite"

	"github.com/matthewyoungjr/preface/internal/book"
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
	found, err := queryAll(ctx, s.db, func(rows *sql.Rows, f *FoundBlock) error {
		return rows.Scan(&f.SectionID, &f.Block, &f.NoteKey, &f.Text)
	}, `
		SELECT f.section_id, f.ordinal, b.note_key, b.text
		FROM blocks_fts f JOIN blocks b ON b.section_id = f.section_id AND b.ordinal = f.ordinal
		WHERE f.book_id = ? AND `+condition+`
		ORDER BY f.rowid LIMIT ?`, bookID, words, limit)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return found, nil
}

// NoteMark is a block that has at least one mark of a footnote.
type NoteMark struct {
	SectionID string
	Block     int
	HTML      string
}

func (s *Store) NoteMarks(ctx context.Context, bookID string) ([]NoteMark, error) {
	marks, err := queryAll(ctx, s.db, func(rows *sql.Rows, m *NoteMark) error {
		return rows.Scan(&m.SectionID, &m.Block, &m.HTML)
	}, `
		SELECT s.id, b.ordinal, b.html FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ? AND instr(b.html, 'data-note="') > 0`, bookID)
	if err != nil {
		return nil, fmt.Errorf("load note marks: %w", err)
	}
	return marks, nil
}
