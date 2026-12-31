package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source"
)

// lastSchema is the last migration of version 0.2.0. A copy with it opens in that version and in every later one.
const lastSchema = 13

// CopyTo writes a checked copy of the database for the reader to go back to.
func (s *Store) CopyTo(ctx context.Context, path string) error {
	// The transaction stops other changes, so the copy and the original have the same rows.
	err := s.inTx(ctx, func(*sql.Tx) error { return copyDatabase(s.db, path) })
	if err != nil {
		return err
	}
	return withMigrator(path, func(_ *sql.DB, migrator *migrate.Migrate, _ source.Driver) error {
		if err := migrator.Migrate(lastSchema); err != nil {
			return fmt.Errorf("prepare the copy for older versions: %w", err)
		}
		return nil
	})
}

// Size returns the size of the database in bytes.
func (s *Store) Size(ctx context.Context) (int64, error) {
	var size int64
	err := s.db.QueryRowContext(ctx, "SELECT page_count * page_size FROM pragma_page_count, pragma_page_size").Scan(&size)
	if err != nil {
		return 0, fmt.Errorf("measure database: %w", err)
	}
	return size, nil
}

// HasRepairBackup is true when the app has made its backup for this converter.
func (s *Store) HasRepairBackup(ctx context.Context, converter int) (bool, error) {
	var has bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM repairs WHERE converter = ?)", converter).Scan(&has)
	if err != nil {
		return false, fmt.Errorf("look for the repair backup: %w", err)
	}
	return has, nil
}

func (s *Store) SaveRepairBackup(ctx context.Context, converter int) error {
	if _, err := s.db.ExecContext(ctx, "INSERT INTO repairs (converter) VALUES (?)", converter); err != nil {
		return fmt.Errorf("remember the repair backup: %w", err)
	}
	return nil
}

// LostHighlight is a highlight that a new conversion did not find.
type LostHighlight struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Quote string `json:"quote"`
}

// LostHighlights returns the ones that the reader has not seen in the list yet.
func (s *Store) LostHighlights(ctx context.Context) ([]LostHighlight, error) {
	lost, err := queryAll(ctx, s.db, func(rows *sql.Rows, h *LostHighlight) error {
		return rows.Scan(&h.ID, &h.Title, &h.Quote)
	}, `
		SELECT h.id, coalesce(b.title, h.book_title), h.quote
		FROM highlights h LEFT JOIN books b ON b.id = h.book_id
		WHERE h.lost = 1 ORDER BY 2, h.created_at, h.rowid`)
	if err != nil {
		return nil, fmt.Errorf("load lost highlights: %w", err)
	}
	return lost, nil
}

// ForgetLost keeps the highlights. Only the list becomes empty.
func (s *Store) ForgetLost(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE highlights SET lost = 0"); err != nil {
		return fmt.Errorf("forget lost highlights: %w", err)
	}
	return nil
}
