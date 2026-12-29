// Package importer checks a book file before a converter reads it.
package importer

import (
	"archive/zip"
	"bytes"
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
	ErrPassword    = errors.New("the file needs a password")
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
	PDFPages      int
}

// Format names the converter that reads the file.
type Format string

const (
	EPUB Format = "epub"
	PDF  Format = "pdf"
)

const megabyte = 1 << 20

var DefaultLimits = Limits{
	SourceBytes:   500 * megabyte,
	ArchiveFiles:  20_000,
	UnpackedBytes: 2048 * megabyte,
	HTMLBytes:     20 * megabyte,
	ImageBytes:    50 * megabyte,
	PDFPages:      20_000,
}

// Check returns the format of the file. It returns an error when the file is too large or is not a book.
func Check(path string, limits Limits) (Format, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read file details: %w", err)
	}
	switch {
	case !info.Mode().IsRegular():
		return "", ErrUnsupported
	case info.Size() > limits.SourceBytes:
		return "", ErrTooLarge
	}
	isPDF, err := isPDF(path)
	switch {
	case err != nil:
		return "", err
	case isPDF:
		return PDF, nil
	case strings.EqualFold(filepath.Ext(path), ".pdf"):
		return "", ErrDamaged
	}
	return EPUB, checkEPUB(path)
}

// isPDF allows other bytes before the header, as PDF readers do.
func isPDF(path string) (bool, error) {
	start, err := readStart(path, 1024)
	if err != nil {
		return false, err
	}
	return bytes.Contains(start, []byte("%PDF-")), nil
}

func checkEPUB(path string) error {
	start, err := readStart(path, 4)
	if err != nil {
		return err
	}
	named := strings.EqualFold(filepath.Ext(path), ".epub")
	if string(start) != "PK\x03\x04" {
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

// readStart returns fewer bytes when the file is shorter.
func readStart(path string, length int) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()
	start, err := io.ReadAll(io.LimitReader(file, int64(length)))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return start, nil
}
