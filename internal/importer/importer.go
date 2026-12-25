// Package importer checks a book file before a converter reads it.
package importer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrDamaged     = errors.New("the file is damaged")
	ErrProtected   = errors.New("the file is copy protected")
	ErrTooLarge    = errors.New("the file is over a limit")
	ErrUnsupported = errors.New("the file type is not supported")
)

// Limits protect the app from files that are made to fill the disk or the memory.
type Limits struct {
	SourceBytes   int64
	ArchiveFiles  int
	UnpackedBytes int64
	HTMLBytes     int64
	ImageBytes    int64
}

const megabyte = 1 << 20

var DefaultLimits = Limits{
	SourceBytes:   500 * megabyte,
	ArchiveFiles:  20_000,
	UnpackedBytes: 2048 * megabyte,
	HTMLBytes:     20 * megabyte,
	ImageBytes:    50 * megabyte,
}

// Check returns an error when the file is too large or is not an EPUB.
func Check(path string, limits Limits) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("read file details: %w", err)
	}
	switch {
	case !info.Mode().IsRegular():
		return ErrUnsupported
	case info.Size() > limits.SourceBytes:
		return ErrTooLarge
	}
	return checkContent(path)
}

func checkContent(path string) error {
	isZip, err := startsWith(path, "PK\x03\x04")
	if err != nil {
		return err
	}
	named := strings.EqualFold(filepath.Ext(path), ".epub")
	if !isZip {
		return withoutEPUBContent(named)
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return withoutEPUBContent(named)
	}
	defer archive.Close()
	for _, file := range archive.File {
		if file.Name == "META-INF/container.xml" {
			return nil
		}
	}
	return withoutEPUBContent(named)
}

// withoutEPUBContent picks the error for a file without EPUB content. The name tells what the user expects it to be.
func withoutEPUBContent(named bool) error {
	if named {
		return ErrDamaged
	}
	return ErrUnsupported
}

func startsWith(path, prefix string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()
	start := make([]byte, len(prefix))
	_, err = io.ReadFull(file, start)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read file: %w", err)
	}
	return string(start) == prefix, nil
}
