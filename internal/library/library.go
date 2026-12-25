// Package library holds the use cases that the UI calls.
package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"bookreader/internal/importer"
	"bookreader/internal/store"
)

// Library keeps book files in its data folder and everything else in the store.
//
//	books/<id>/original.epub
//	books/<id>/images/
//	importing/            books that are not complete yet
type Library struct {
	store   *store.Store
	dataDir string
	limits  importer.Limits
	// importing lets one import run at a time, so two copies of a file cannot both be new.
	importing sync.Mutex
}

// New prepares the data folder and removes what an interrupted import left behind.
func New(s *store.Store, dataDir string) (*Library, error) {
	l := &Library{store: s, dataDir: dataDir, limits: importer.DefaultLimits}
	err := errors.Join(
		os.RemoveAll(l.importingDir()),
		os.MkdirAll(l.importingDir(), 0o700),
		os.MkdirAll(filepath.Join(dataDir, "books"), 0o700),
	)
	if err != nil {
		return nil, fmt.Errorf("prepare data folder: %w", err)
	}
	return l, nil
}

func (l *Library) importingDir() string {
	return filepath.Join(l.dataDir, "importing")
}
