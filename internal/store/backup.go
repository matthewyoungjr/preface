package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source"
)

// keptBackups counts the new one too.
const keptBackups = 2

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
	if err := copyDatabase(db, backupPath(path, version)); err != nil {
		return err
	}
	// An old backup that stays does no harm, so the library still opens.
	if err := removeOldBackups(path, version); err != nil {
		slog.Warn("remove old backups", "error", err)
	}
	return nil
}

// backupPath is next to the database. The number is the last migration that the copy has.
func backupPath(path string, version uint) string {
	extension := filepath.Ext(path)
	return fmt.Sprintf("%s-backup-%d%s", strings.TrimSuffix(path, extension), version, extension)
}

// copyDatabase gives the copy its name only when it is complete and checked.
func copyDatabase(db *sql.DB, path string) error {
	unfinished := path + ".part"
	if err := os.Remove(unfinished); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove unfinished backup: %w", err)
	}
	if _, err := db.Exec("VACUUM INTO ?", unfinished); err != nil {
		return fmt.Errorf("back up database: %w", err)
	}
	if err := checkCopy(db, unfinished); err != nil {
		return fmt.Errorf("check backup: %w", err)
	}
	if err := os.Rename(unfinished, path); err != nil {
		return fmt.Errorf("name backup: %w", err)
	}
	return nil
}

// CheckCopy compares the database at path with the original. It can change files next to both of them.
func CheckCopy(original, path string) (err error) {
	db, err := sql.Open("sqlite", dataSource(original))
	if err != nil {
		return fmt.Errorf("open original: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	return checkCopy(db, path)
}

// checkCopy reads the whole copy, and compares the number of rows in each table.
func checkCopy(db *sql.DB, path string) (err error) {
	address := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	backup, err := sql.Open("sqlite", address.String())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, backup.Close()) }()

	var result string
	if err := backup.QueryRow("PRAGMA integrity_check(1)").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New(result)
	}
	want, err := countRows(db)
	if err != nil {
		return err
	}
	got, err := countRows(backup)
	if err != nil {
		return err
	}
	if !maps.Equal(got, want) {
		return fmt.Errorf("the copy has rows %v, want %v", got, want)
	}
	return nil
}

func countRows(db *sql.DB) (map[string]int, error) {
	ctx := context.Background()
	tables, err := queryAll(ctx, db, scanText,
		"SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	counts := map[string]int{}
	for _, table := range tables {
		var count int
		// The names come from the migrations.
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM "`+table+`"`).Scan(&count); err != nil {
			return nil, fmt.Errorf("count %s: %w", table, err)
		}
		counts[table] = count
	}
	return counts, nil
}

// removeOldBackups keeps the new backup and the newest of the others. It touches only files that have the exact name of a backup.
func removeOldBackups(path string, newest uint) error {
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("look for old backups: %w", err)
	}
	var others []uint
	for _, file := range files {
		version, isBackup := backupVersion(path, file.Name())
		if isBackup && file.Type().IsRegular() && version != newest {
			others = append(others, version)
		}
	}
	slices.Sort(others)
	old := others[:max(len(others)-(keptBackups-1), 0)]
	for _, version := range old {
		if err := os.Remove(backupPath(path, version)); err != nil {
			return fmt.Errorf("remove old backup: %w", err)
		}
	}
	return nil
}

// backupVersion is the opposite of backupPath.
func backupVersion(path, name string) (version uint, isBackup bool) {
	_, after, _ := strings.Cut(name, "-backup-")
	number, err := strconv.ParseUint(strings.TrimSuffix(after, filepath.Ext(path)), 10, 32)
	version = uint(number)
	return version, err == nil && name == filepath.Base(backupPath(path, version))
}
