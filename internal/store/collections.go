package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrNoCollection = errors.New("no such collection")

// Collection is a named group of books. A book can be in several.
type Collection struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Collections returns the oldest one first.
func (s *Store) Collections(ctx context.Context) ([]Collection, error) {
	collections, err := queryAll(ctx, s.db, func(rows *sql.Rows, c *Collection) error {
		return rows.Scan(&c.ID, &c.Name)
	}, "SELECT id, name FROM collections ORDER BY created_at, rowid")
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return collections, nil
}

// AddCollection refuses an empty name, and a name that another collection has.
func (s *Store) AddCollection(ctx context.Context, c Collection, at time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO collections (id, name, created_at) VALUES (?, ?, ?)", c.ID, c.Name, timestamp(at))
	if err != nil {
		return fmt.Errorf("add collection: %w", err)
	}
	return nil
}

func (s *Store) RenameCollection(ctx context.Context, id, name string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE collections SET name = ? WHERE id = ?", name, id)
	return checkChanged(result, err, "rename collection", ErrNoCollection)
}

// RemoveCollection keeps the books.
func (s *Store) RemoveCollection(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM collections WHERE id = ?", id)
	return checkChanged(result, err, "remove collection", ErrNoCollection)
}

// PutInCollection adds the book to a collection, or takes it out when isIn is false.
func (s *Store) PutInCollection(ctx context.Context, collectionID, bookID string, isIn bool) error {
	query := "DELETE FROM collection_books WHERE collection_id = ? AND book_id = ?"
	if isIn {
		query = "INSERT INTO collection_books (collection_id, book_id) VALUES (?, ?) ON CONFLICT DO NOTHING"
	}
	if _, err := s.db.ExecContext(ctx, query, collectionID, bookID); err != nil {
		return fmt.Errorf("change collection of book: %w", err)
	}
	return nil
}
