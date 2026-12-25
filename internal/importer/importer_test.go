package importer

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeZip(t *testing.T, path string, names ...string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	for _, name := range names {
		if _, err := archive.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	write := func(name, content string) {
		if err := os.WriteFile(at(name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeZip(t, at("good.epub"), "META-INF/container.xml")
	writeZip(t, at("good.zip"), "META-INF/container.xml")
	writeZip(t, at("other.zip"), "readme.txt")
	writeZip(t, at("hollow.epub"), "readme.txt")
	write("notes.pdf", "%PDF-1.7")
	write("no-extension", "\n\n%PDF-1.7")
	write("text.pdf", "hello")
	write("empty.epub", "")
	write("garbage.EPUB", "this is not a zip file")
	write("cut.epub", "PK\x03\x04 and then nothing")
	if err := os.Mkdir(at("folder.epub"), 0o700); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		file string
		want error
	}{
		{"good.epub", nil},
		{"good.zip", nil},
		{"other.zip", ErrUnsupported},
		{"hollow.epub", ErrDamaged},
		{"notes.pdf", nil},
		{"no-extension", nil},
		{"text.pdf", ErrDamaged},
		{"empty.epub", ErrDamaged},
		{"garbage.EPUB", ErrDamaged},
		{"cut.epub", ErrDamaged},
		{"folder.epub", ErrUnsupported},
	}
	for _, test := range tests {
		t.Run(test.file, func(t *testing.T) {
			if _, err := Check(at(test.file), DefaultLimits); !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}

	if format, _ := Check(at("notes.pdf"), DefaultLimits); format != PDF {
		t.Errorf("notes.pdf: got %q", format)
	}
	if format, _ := Check(at("good.zip"), DefaultLimits); format != EPUB {
		t.Errorf("good.zip: got %q", format)
	}

	small := DefaultLimits
	small.SourceBytes = 10
	if _, err := Check(at("good.epub"), small); !errors.Is(err, ErrTooLarge) {
		t.Errorf("large file: got %v", err)
	}
	if _, err := Check(at("missing.epub"), DefaultLimits); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: got %v", err)
	}
}
