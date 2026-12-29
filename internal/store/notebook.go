package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
)

// NotebookEntry is a highlight with the book that it comes from. The book can be removed.
type NotebookEntry struct {
	ID      string      `json:"id"`
	Color   string      `json:"color"`
	Note    string      `json:"note"`
	Parts   []book.Part `json:"parts"`
	Chapter string      `json:"chapter"`
	// BookID stays the same when the book is removed.
	BookID  string `json:"bookId"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Removed bool   `json:"removed"`
	// Section, Block and Offset give the reading order.
	Section int `json:"-"`
	Block   int `json:"-"`
	Offset  int `json:"-"`
}

// Notebook returns the highlights of all books, the newest first.
func (s *Store) Notebook(ctx context.Context) ([]NotebookEntry, error) {
	entries, err := queryAll(ctx, s.db, scanEntry, `
		SELECT h.id, h.color, h.note, h.section_title, h.section_id, h.start_block, h.start_offset, h.quote, h.parts,
			coalesce(b.title, h.book_title), coalesce(b.author, h.book_author), b.id IS NULL
		FROM highlights h LEFT JOIN books b ON b.id = h.book_id
		ORDER BY h.created_at DESC, h.rowid DESC`)
	if err != nil {
		return nil, fmt.Errorf("load notebook: %w", err)
	}
	return entries, nil
}

func scanEntry(rows *sql.Rows, e *NotebookEntry) error {
	var sectionID, quote, parts string
	err := rows.Scan(&e.ID, &e.Color, &e.Note, &e.Chapter, &sectionID, &e.Block, &e.Offset, &quote, &parts, &e.Title, &e.Author, &e.Removed)
	if err != nil {
		return err
	}
	if e.BookID, e.Section, err = splitSectionID(sectionID); err != nil {
		return err
	}
	// The book was removed before the app kept the parts.
	if parts == "" {
		e.Parts = []book.Part{{Text: quote}}
		return nil
	}
	return json.Unmarshal([]byte(parts), &e.Parts)
}

// splitSectionID is the opposite of SectionID.
func splitSectionID(id string) (bookID string, ordinal int, err error) {
	at := strings.LastIndex(id, "-")
	if at < 0 {
		return "", 0, fmt.Errorf("section id %q has no number", id)
	}
	ordinal, err = strconv.Atoi(id[at+1:])
	if err != nil {
		return "", 0, fmt.Errorf("section id %q: %w", id, err)
	}
	return id[:at], ordinal, nil
}

// FindUndescribed returns the books with highlights that have no parts yet.
func (s *Store) FindUndescribed(ctx context.Context) ([]string, error) {
	ids, err := queryAll(ctx, s.db, scanText,
		"SELECT DISTINCT book_id FROM highlights WHERE parts = '' AND book_id IS NOT NULL")
	if err != nil {
		return nil, fmt.Errorf("find new highlights: %w", err)
	}
	return ids, nil
}

// Description is what the text of the book tells about a highlight. An empty chapter keeps the old one.
type Description struct {
	HighlightID string
	Passage     book.Passage
	Chapter     string
	Parts       []book.Part
}

func (s *Store) DescribeHighlights(ctx context.Context, descriptions []Description) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, d := range descriptions {
			parts, err := json.Marshal(d.Parts)
			if err != nil {
				return fmt.Errorf("write parts: %w", err)
			}
			p := d.Passage
			_, err = tx.ExecContext(ctx, `
				UPDATE highlights SET section_title = coalesce(nullif(?, ''), section_title), parts = ?,
					section_id = ?, start_block = ?, start_offset = ?, end_block = ?, end_offset = ?
				WHERE id = ?`,
				d.Chapter, string(parts), p.SectionID, p.StartBlock, p.StartOffset, p.EndBlock, p.EndOffset, d.HighlightID)
			if err != nil {
				return fmt.Errorf("describe highlight: %w", err)
			}
		}
		return nil
	})
}
