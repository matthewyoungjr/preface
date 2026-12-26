package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/matthewyoungjr/quire/internal/store"
)

// The app had these names before. Its data folder had the same name.
var oldNames = []string{"Book Reader", "Lagune", "Yohaku"}

// findDataDir returns the data folder in Application Support.
func findDataDir(ctx context.Context) (string, error) {
	support, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find Application Support: %w", err)
	}
	return openDataDir(ctx, support)
}

// makeCacheDir returns the folder in Caches. macOS can empty it at any time.
func makeCacheDir() (string, error) {
	caches, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find Caches: %w", err)
	}
	dir := filepath.Join(caches, appName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create cache folder: %w", err)
	}
	return dir, nil
}

func openInFinder(folder string) error {
	return application.Get().Env.OpenFileManager(folder, false)
}

// openDataDir returns the folder with the library, inside parent.
// The first time, it moves the folder of an older version there. It never starts an empty library next to an old one.
func openDataDir(ctx context.Context, parent string) (string, error) {
	dir := filepath.Join(parent, appName)
	found, err := existing(parent, append([]string{appName}, oldNames...))
	if err != nil {
		return "", err
	}
	switch {
	case len(found) > 1:
		return "", fmt.Errorf("%s found more than one library: %s. Keep the right one in %s, move the others somewhere else, and open %s again",
			appName, strings.Join(found, ", "), parent, appName)
	case len(found) == 1 && found[0] != appName:
		return dir, moveLibrary(ctx, filepath.Join(parent, found[0]), dir)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create data folder: %w", err)
	}
	return dir, nil
}

func existing(parent string, names []string) ([]string, error) {
	var found []string
	for _, name := range names {
		_, err := os.Stat(filepath.Join(parent, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("look for the library: %w", err)
		}
		found = append(found, name)
	}
	return found, nil
}

// moveLibrary makes a backup copy next to the old folder before it moves the folder.
func moveLibrary(ctx context.Context, old, dir string) error {
	if err := store.PrepareMove(ctx, filepath.Join(old, libraryFile)); err != nil {
		return fmt.Errorf("%s can’t move the library in %s. If %s is still open, quit it and open %s again: %w", appName, old, filepath.Base(old), appName, err)
	}
	backup := dir + " backup " + time.Now().Format("2006-01-02 15.04.05")
	if err := copyFolder(old, backup); err != nil {
		return fmt.Errorf("back up the library: %w", err)
	}
	if err := os.Rename(old, dir); err != nil {
		return fmt.Errorf("move the library: %w", err)
	}
	return nil
}

// copyFolder leaves no half copy, because it would look like a backup.
func copyFolder(from, to string) error {
	if err := os.Mkdir(to, 0o700); err != nil {
		return fmt.Errorf("create backup folder: %w", err)
	}
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		return errors.Join(fmt.Errorf("copy files: %w", err), os.RemoveAll(to))
	}
	return nil
}
