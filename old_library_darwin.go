package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/matthewyoungjr/preface/internal/store"
)

// The app had this name before.
const (
	oldName     = "Quire"
	oldBundleID = "dev.matthewyoung.quire"
)

// databaseFiles are the database and the files that SQLite can leave next to it.
var databaseFiles = []string{libraryFile, libraryFile + "-wal", libraryFile + "-shm"}

// errStopped means that the reader chose to quit.
var errStopped = errors.New("the reader stopped the start")

// needsCopy is true when only the old app has a library.
func needsCopy(old, dir string) (bool, error) {
	hasNew, err := hasLibrary(dir)
	if err != nil || hasNew {
		return false, err
	}
	return hasLibrary(old)
}

func hasLibrary(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, libraryFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("look for the library: %w", err)
	}
	return true, nil
}

// copyLibrary only reads the old folder. The copy moves to dir after all checks, so a library there is always complete.
func copyLibrary(old, dir string) error {
	work := dir + ".unfinished"
	err := makeCopy(old, work, dir)
	cleanUp := os.RemoveAll(work)
	if err != nil {
		return fmt.Errorf("%s couldn’t copy your library from %s. Your %s library has not changed. Open %s to try again.\n\nThe problem: %w",
			appName, oldName, oldName, appName, errors.Join(err, cleanUp))
	}
	if cleanUp != nil {
		slog.Warn("remove the folder of the copy", "error", cleanUp)
	}
	return nil
}

func makeCopy(old, work, dir string) error {
	// An earlier start can end before it removes its copy.
	if err := os.RemoveAll(work); err != nil {
		return fmt.Errorf("remove an unfinished copy: %w", err)
	}
	if err := checkSpace(old, filepath.Dir(work)); err != nil {
		return err
	}
	if err := os.Mkdir(work, 0o700); err != nil {
		return fmt.Errorf("create a folder for the copy: %w", err)
	}
	library := filepath.Join(work, "library")
	if err := os.CopyFS(library, os.DirFS(old)); err != nil {
		return fmt.Errorf("copy files: %w", err)
	}
	// SQLite changes files when it opens a database, so this comes first.
	if err := compareFiles(old, library); err != nil {
		return err
	}
	if err := checkDatabase(old, library, filepath.Join(work, "check")); err != nil {
		return err
	}
	return putInPlace(library, dir)
}

func putInPlace(library, dir string) error {
	// A start that failed can leave an empty folder. Remove refuses a folder with files.
	if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("make place for the copy: %w", err)
	}
	if err := os.Rename(library, dir); err != nil {
		return fmt.Errorf("put the copy in its place: %w", err)
	}
	return nil
}

// checkSpace returns an error when the disk of target has no place for the copy.
func checkSpace(old, target string) error {
	needed, err := spaceNeeded(old)
	if err != nil {
		return fmt.Errorf("measure the library: %w", err)
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs(target, &disk); err != nil {
		return fmt.Errorf("find the free disk space: %w", err)
	}
	if free := int64(disk.Bavail) * int64(disk.Bsize); free < needed {
		return fmt.Errorf("there is not enough free disk space: the copy needs %.0f MB, and %.0f MB is free",
			math.Ceil(float64(needed)/1e6), math.Floor(float64(free)/1e6))
	}
	return nil
}

// spaceNeeded counts the database twice, because checkDatabase makes a second copy of it.
func spaceNeeded(old string) (int64, error) {
	var needed int64
	err := fs.WalkDir(os.DirFS(old), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		needed += info.Size()
		if slices.Contains(databaseFiles, path) {
			needed += info.Size()
		}
		return nil
	})
	return needed, err
}

// compareFiles checks that both folders have the same files with the same content.
func compareFiles(old, library string) error {
	want, err := hashFiles(old)
	if err != nil {
		return fmt.Errorf("read the old files: %w", err)
	}
	got, err := hashFiles(library)
	if err != nil {
		return fmt.Errorf("read the copied files: %w", err)
	}
	if !maps.Equal(got, want) {
		return errors.New("the copied files are not the same as the old ones")
	}
	return nil
}

// hashFiles returns the hash of each file by its path in dir. A folder has an empty hash.
func hashFiles(dir string) (map[string]string, error) {
	hashes := map[string]string{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		hashes[path] = ""
		if !entry.IsDir() {
			hashes[path], err = hashFile(filepath.Join(dir, path))
		}
		return err
	})
	return hashes, err
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return string(hash.Sum(nil)), nil
}

// checkDatabase compares the rows with a second copy, because SQLite would change files in the old folder.
func checkDatabase(old, library, check string) error {
	if err := os.Mkdir(check, 0o700); err != nil {
		return fmt.Errorf("create a folder for the check: %w", err)
	}
	for _, name := range databaseFiles {
		err := copyFile(filepath.Join(old, name), filepath.Join(check, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("copy the database for the check: %w", err)
		}
	}
	if err := store.CheckCopy(filepath.Join(check, libraryFile), filepath.Join(library, libraryFile)); err != nil {
		return fmt.Errorf("check the copied database: %w", err)
	}
	return nil
}

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	return errors.Join(err, target.Close())
}
