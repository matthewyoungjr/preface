package epub

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/matthewyoungjr/preface/internal/importer"
)

// archive reads files from the EPUB and counts every unpacked byte.
type archive struct {
	reader    *zip.ReadCloser
	files     map[string]*zip.File
	limits    importer.Limits
	remaining int64
}

func openArchive(path string, limits importer.Limits) (*archive, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%w: open archive: %w", importer.ErrDamaged, err)
	}
	files, err := indexFiles(reader.File, limits)
	if err != nil {
		return nil, errors.Join(err, reader.Close())
	}
	return &archive{reader: reader, files: files, limits: limits, remaining: limits.UnpackedBytes}, nil
}

func (a *archive) Close() error {
	return a.reader.Close()
}

func indexFiles(entries []*zip.File, limits importer.Limits) (map[string]*zip.File, error) {
	if len(entries) > limits.ArchiveFiles {
		return nil, fmt.Errorf("%w: %d files in the archive", importer.ErrTooLarge, len(entries))
	}
	const encrypted = 0x1
	files := make(map[string]*zip.File, len(entries))
	for _, entry := range entries {
		switch {
		case !filepath.IsLocal(entry.Name):
			return nil, fmt.Errorf("%w: unsafe path %q", importer.ErrDamaged, entry.Name)
		case entry.Flags&encrypted != 0:
			return nil, fmt.Errorf("%w: encrypted entry %q", importer.ErrProtected, entry.Name)
		}
		files[entry.Name] = entry
	}
	return files, nil
}

// read unpacks one file. It ignores the declared size, because the archive can lie about it.
func (a *archive) read(name string, limit int64) ([]byte, error) {
	entry, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q is missing: %w", importer.ErrDamaged, name, fs.ErrNotExist)
	}
	file, err := entry.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: open %q: %w", importer.ErrDamaged, name, err)
	}
	defer file.Close()

	limit = min(limit, a.remaining)
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(content)) > limit {
		return nil, fmt.Errorf("%w: unpack %q", importer.ErrTooLarge, name)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: unpack %q: %w", importer.ErrDamaged, name, err)
	}
	a.remaining -= int64(len(content))
	return content, nil
}
