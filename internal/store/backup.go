package store

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source"
)

// backUp copies an existing database before new migrations change it. It does nothing when there are none.
func backUp(db *sql.DB, path string, migrator *migrate.Migrate, migrations source.Driver) error {
	version, isBroken, err := migrator.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read database version: %w", err)
	}
	// After a failed migration, the copy from before it is the good one.
	if isBroken {
		return nil
	}
	if _, err := migrations.Next(version); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return copyDatabase(db, backupPath(path, version))
}

// backupPath is next to the database. The number is the last migration that the copy has.
func backupPath(path string, version uint) string {
	extension := filepath.Ext(path)
	return fmt.Sprintf("%s-backup-%d%s", strings.TrimSuffix(path, extension), version, extension)
}

// copyDatabase gives the copy its name only when it is complete.
func copyDatabase(db *sql.DB, path string) error {
	unfinished := path + ".part"
	if err := os.Remove(unfinished); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove unfinished backup: %w", err)
	}
	if _, err := db.Exec("VACUUM INTO ?", unfinished); err != nil {
		return fmt.Errorf("back up database: %w", err)
	}
	if err := os.Rename(unfinished, path); err != nil {
		return fmt.Errorf("name backup: %w", err)
	}
	return nil
}
