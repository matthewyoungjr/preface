package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
)

// PrepareMove puts everything into the one database file, so its folder can be copied and moved.
// It fails when the file is missing or when another program has it open.
func PrepareMove(ctx context.Context, path string) (err error) {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("find database: %w", err)
	}
	address := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout(1000)"}
	db, err := sql.Open("sqlite", address.String())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	// SQLite can leave WAL mode only when nothing else uses the database.
	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode = DELETE").Scan(&mode); err != nil {
		return fmt.Errorf("leave WAL mode: %w", err)
	}
	if mode != "delete" {
		return errors.New("the database is in use")
	}
	return nil
}
