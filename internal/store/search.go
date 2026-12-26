package store

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FoundBlock is a block with matches. Matched has a MatchStart and a MatchEnd around each match.
type FoundBlock struct {
	SectionID string
	Block     int
	NoteKey   string
	Matched   string
}

// Control characters are never in the text of a book.
const (
	MatchStart = "\x02"
	MatchEnd   = "\x03"
)

// Search returns the blocks of a book that contain the words next to each other, in reading order.
func (s *Store) Search(ctx context.Context, bookID, words string, limit int) ([]FoundBlock, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT f.section_id, f.ordinal, b.note_key, highlight(blocks_fts, 0, ?, ?)
		FROM blocks_fts f JOIN blocks b ON b.section_id = f.section_id AND b.ordinal = f.ordinal
		WHERE blocks_fts MATCH ? AND f.book_id = ?
		ORDER BY f.rowid LIMIT ?`, MatchStart, MatchEnd, phrase(words), bookID, limit)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()
	var found []FoundBlock
	for rows.Next() {
		var f FoundBlock
		if err := rows.Scan(&f.SectionID, &f.Block, &f.NoteKey, &f.Matched); err != nil {
			return nil, fmt.Errorf("read match: %w", err)
		}
		found = append(found, f)
	}
	return found, rows.Err()
}

// phrase makes a query of any text. The reader can still be typing the last word, so its start is enough.
func phrase(words string) string {
	quoted := `"` + strings.ReplaceAll(words, `"`, `""`) + `"`
	last, _ := utf8.DecodeLastRuneInString(words)
	if unicode.IsLetter(last) || unicode.IsDigit(last) {
		return quoted + " *"
	}
	return quoted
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
