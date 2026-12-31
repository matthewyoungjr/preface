package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// findDataDir returns the data folder in Application Support. On the first start, it copies the library of the old app there.
func findDataDir() (string, error) {
	support, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find Application Support: %w", err)
	}
	dir := filepath.Join(support, appName)
	old := filepath.Join(support, oldName)
	mustCopy, err := needsCopy(old, dir)
	if err != nil {
		return "", err
	}
	if mustCopy {
		if !waitForOldApp() {
			return "", errStopped
		}
		return dir, copyLibrary(old, dir)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create data folder: %w", err)
	}
	return dir, nil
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

// freeSpace returns the free space on the disk of a folder, in bytes.
func freeSpace(folder string) (int64, error) {
	var disk syscall.Statfs_t
	if err := syscall.Statfs(folder, &disk); err != nil {
		return 0, fmt.Errorf("find the free disk space: %w", err)
	}
	return int64(disk.Bavail) * int64(disk.Bsize), nil
}

func openInFinder(folder string) error {
	return application.Get().Env.OpenFileManager(folder, false)
}
