package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
)

// LanguageChoices are the code languages that the reader corrected in one book. An empty language is plain text.
type LanguageChoices struct {
	// Labels has the new language for all listings with a label.
	Labels map[string]string
	// Listings are choices for one listing each. They win over Labels.
	Listings []ListingChoice
}

type ListingChoice struct {
	ID       int64
	Position book.Position
	Language string
}

func (s *Store) LanguageChoices(ctx context.Context, bookID string) (LanguageChoices, error) {
	type labelChoice struct{ label, language string }
	labels, err := queryAll(ctx, s.db, func(rows *sql.Rows, c *labelChoice) error { return rows.Scan(&c.label, &c.language) },
		"SELECT label, language FROM label_choices WHERE book_id = ?", bookID)
	if err != nil {
		return LanguageChoices{}, fmt.Errorf("load choices for labels: %w", err)
	}
	listings, err := queryAll(ctx, s.db, func(rows *sql.Rows, c *ListingChoice) error {
		return rows.Scan(&c.ID, &c.Position.SectionID, &c.Position.Block, &c.Position.Quote, &c.Language)
	}, "SELECT id, section_id, block_ordinal, quote, language FROM listing_choices WHERE book_id = ? ORDER BY id", bookID)
	if err != nil {
		return LanguageChoices{}, fmt.Errorf("load choices for listings: %w", err)
	}
	choices := LanguageChoices{Labels: map[string]string{}, Listings: listings}
	for _, c := range labels {
		choices.Labels[c.label] = c.language
	}
	return choices, nil
}

// SaveChoices stores the choices of a book, and the listings that they change.
func (s *Store) SaveChoices(ctx context.Context, bookID string, choices LanguageChoices, changed []Listing) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := replaceChoices(ctx, tx, bookID, choices); err != nil {
			return err
		}
		return saveListings(ctx, tx, changed)
	})
}

func replaceChoices(ctx context.Context, tx *sql.Tx, bookID string, choices LanguageChoices) error {
	for _, table := range []string{"label_choices", "listing_choices"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE book_id = ?", bookID); err != nil {
			return fmt.Errorf("remove old %s: %w", table, err)
		}
	}
	for label, language := range choices.Labels {
		_, err := tx.ExecContext(ctx, "INSERT INTO label_choices (book_id, label, language) VALUES (?, ?, ?)", bookID, label, language)
		if err != nil {
			return fmt.Errorf("save choice for a label: %w", err)
		}
	}
	for _, c := range choices.Listings {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO listing_choices (book_id, section_id, block_ordinal, quote, language) VALUES (?, ?, ?, ?, ?)",
			bookID, c.Position.SectionID, c.Position.Block, c.Position.Quote, c.Language)
		if err != nil {
			return fmt.Errorf("save choice for a listing: %w", err)
		}
	}
	return nil
}

// Listing is a code block with its place.
type Listing struct {
	SectionID string
	Number    int
	book.Block
}

// CodeOf is what the app needs to find the languages of a book.
type CodeOf struct {
	Title    string
	Subjects []string
	// Rules is the version of the rules that coloured the listings. It is 0 when the original file was not read for names.
	Rules    int
	Listings []Listing
}

func (s *Store) CodeOf(ctx context.Context, bookID string) (CodeOf, error) {
	var code CodeOf
	var subjects string
	err := s.db.QueryRowContext(ctx, "SELECT title, subjects, language_rules FROM books WHERE id = ?", bookID).
		Scan(&code.Title, &subjects, &code.Rules)
	if err := checkFound(err, "load book", ErrNoBook); err != nil {
		return CodeOf{}, err
	}
	if subjects != "" {
		code.Subjects = strings.Split(subjects, "\n")
	}
	code.Listings, err = queryAll(ctx, s.db, func(rows *sql.Rows, l *Listing) error {
		return rows.Scan(&l.SectionID, &l.Number, &l.Kind, &l.HTML, &l.Text, &l.GivenLanguage, &l.FoundLanguage, &l.Language)
	}, `
		SELECT s.id, b.ordinal, b.kind, b.html, b.text, b.given_language, b.found_language, b.language
		FROM blocks b JOIN sections s ON s.id = b.section_id
		WHERE s.book_id = ? AND b.kind = 'code'
		ORDER BY s.ordinal, b.ordinal`, bookID)
	if err != nil {
		return CodeOf{}, fmt.Errorf("load listings: %w", err)
	}
	return code, nil
}

// FindOldColors returns the ids of the books that older rules coloured, the last opened first.
func (s *Store) FindOldColors(ctx context.Context, rules int) ([]string, error) {
	ids, err := queryAll(ctx, s.db, scanText,
		"SELECT id FROM books WHERE language_rules < ? ORDER BY opened_at DESC, added_at DESC", rules)
	if err != nil {
		return nil, fmt.Errorf("find books with old colours: %w", err)
	}
	return ids, nil
}

// SaveColors stores the languages of the listings of a book. The text of the book does not change.
func (s *Store) SaveColors(ctx context.Context, bookID string, code CodeOf) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE books SET subjects = ?, language_rules = ? WHERE id = ?",
			strings.Join(code.Subjects, "\n"), code.Rules, bookID)
		if err := checkChanged(result, err, "save subjects", ErrNoBook); err != nil {
			return err
		}
		return saveListings(ctx, tx, code.Listings)
	})
}

// saveListings empties the parts of the highlights in a listing with a new language, because they hold its name.
func saveListings(ctx context.Context, tx *sql.Tx, listings []Listing) error {
	for _, l := range listings {
		_, err := tx.ExecContext(ctx, `
			UPDATE highlights SET parts = '' WHERE section_id = ? AND ? BETWEEN start_block AND end_block
				AND (SELECT language FROM blocks WHERE section_id = ? AND ordinal = ?) != ?`,
			l.SectionID, l.Number, l.SectionID, l.Number, l.Language)
		if err != nil {
			return fmt.Errorf("reset highlight: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE blocks SET html = ?, given_language = ?, found_language = ?, language = ? WHERE section_id = ? AND ordinal = ?`,
			l.HTML, l.GivenLanguage, l.FoundLanguage, l.Language, l.SectionID, l.Number)
		if err != nil {
			return fmt.Errorf("save listing: %w", err)
		}
	}
	return nil
}
