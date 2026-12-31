package library

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// Folder is where the app keeps the books and the database.
func (l *Library) Folder() string {
	return l.dataDir
}

// SpaceUsed returns the size of everything in the folder, in bytes.
func (l *Library) SpaceUsed() (int64, error) {
	return folderSize(l.dataDir)
}

func folderSize(folder string) (int64, error) {
	var total int64
	err := filepath.WalkDir(folder, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return skipMissing(err)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return skipMissing(err)
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("measure folder: %w", err)
	}
	return total, nil
}

// skipMissing accepts a file that an import or the database removes during the walk.
func skipMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
