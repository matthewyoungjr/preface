package library

import (
	"archive/zip"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/store"
)

const smallBook = "../../testdata/books/small.epub"

// One cache for all tests, because PDFium takes a second to compile.
var cacheDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pdfium")
	if err != nil {
		panic(err)
	}
	cacheDir = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func newLibrary(t *testing.T) *Library {
	t.Helper()
	dir := t.TempDir()
	s, err := store.Open(t.Context(), filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	l, err := New(t.Context(), s, dir, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func ignoreProgress(ImportProgress) {}

// withEntry returns a copy of the small book with one more file in it.
func withEntry(t *testing.T, name, content string) string {
	t.Helper()
	source, err := zip.OpenReader(smallBook)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	path := filepath.Join(t.TempDir(), "changed.epub")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	target := zip.NewWriter(file)
	for _, entry := range source.File {
		if err := target.Copy(entry); err != nil {
			t.Fatal(err)
		}
	}
	added, err := target.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := added.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := target.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// bookFiles lists every file and folder inside the books and importing folders.
func bookFiles(t *testing.T, l *Library) []string {
	t.Helper()
	var found []string
	for _, root := range []string{"books", "importing"} {
		base := filepath.Join(l.dataDir, root)
		err := filepath.WalkDir(base, func(path string, _ fs.DirEntry, err error) error {
			if err == nil && path != base {
				found = append(found, strings.TrimPrefix(path, l.dataDir+"/"))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}

func TestImportAddsABookOnce(t *testing.T) {
	l := newLibrary(t)
	var steps []ImportProgress
	results, err := l.ImportBooks(t.Context(), []string{smallBook, smallBook}, func(p ImportProgress) { steps = append(steps, p) })
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Status != Added || results[1].Status != Duplicate {
		t.Fatalf("results = %+v", results)
	}
	id := results[0].BookID
	if id == "" || results[1].BookID != id {
		t.Errorf("both results must name the same book: %+v", results)
	}
	if len(steps) != 2 || steps[1] != (ImportProgress{Path: smallBook, Unit: "chapter", Done: 2, Total: 2}) {
		t.Errorf("progress = %+v", steps)
	}

	original, err := os.ReadFile(smallBook)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := os.ReadFile(filepath.Join(l.dataDir, "books", id, "original.epub"))
	if err != nil || string(kept) != string(original) {
		t.Errorf("the kept original differs, error = %v", err)
	}
	if got := len(bookFiles(t, l)); got != 4 {
		t.Errorf("want the book folder, the original, the image folder and the cover, got %v", bookFiles(t, l))
	}
}

func TestBadFilesLeaveNothingBehind(t *testing.T) {
	pdf := filepath.Join(t.TempDir(), "notes.pdf")
	text := filepath.Join(t.TempDir(), "notes.txt")
	damaged := filepath.Join(t.TempDir(), "damaged.epub")
	for path, content := range map[string]string{pdf: "%PDF-1.7", text: "hello", damaged: "PK\x03\x04 cut off"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	protection := `<encryption><EncryptedData><EncryptionMethod Algorithm="aes"/></EncryptedData></encryption>`
	tests := []struct {
		name string
		path string
		want ImportStatus
	}{
		{"damaged", damaged, Damaged},
		{"protected", withEntry(t, "META-INF/encryption.xml", protection), Protected},
		{"path escape", withEntry(t, "../../escape.txt", "x"), Damaged},
		{"damaged pdf", pdf, Damaged},
		{"password", "../../testdata/books/locked.pdf", Password},
		{"other type", text, Unsupported},
		{"missing", filepath.Join(t.TempDir(), "missing.epub"), Failed},
	}
	l := newLibrary(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results, err := l.ImportBooks(t.Context(), []string{test.path}, ignoreProgress)
			if err != nil || len(results) != 1 {
				t.Fatalf("results = %+v, error = %v", results, err)
			}
			if results[0].Status != test.want || results[0].Message == "" {
				t.Errorf("got %+v, want %s", results[0], test.want)
			}
			if left := bookFiles(t, l); len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}

func TestArchiveBombIsTooLarge(t *testing.T) {
	l := newLibrary(t)
	l.limits.HTMLBytes = 100_000
	bomb := withEntry(t, "OEBPS/one.xhtml", strings.Repeat("a", 10_000_000))
	results, err := l.ImportBooks(t.Context(), []string{bomb, smallBook}, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status != TooLarge || results[1].Status != Added {
		t.Errorf("results = %+v", results)
	}
}

func TestStoreFailureLeavesNoFiles(t *testing.T) {
	l := newLibrary(t)
	closeStore := func(ImportProgress) { l.store.Close() }
	results, err := l.ImportBooks(t.Context(), []string{smallBook}, closeStore)
	if err != nil || results[0].Status != Failed {
		t.Fatalf("results = %+v, error = %v", results, err)
	}
	if left := bookFiles(t, l); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestStopLeavesNoFiles(t *testing.T) {
	l := newLibrary(t)
	ctx, cancel := context.WithCancel(t.Context())
	results, err := l.ImportBooks(ctx, []string{smallBook, smallBook}, func(ImportProgress) { cancel() })
	if !errors.Is(err, context.Canceled) || len(results) != 0 {
		t.Errorf("results = %+v, error = %v", results, err)
	}
	if left := bookFiles(t, l); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestNewClearsInterruptedImports(t *testing.T) {
	l := newLibrary(t)
	if err := os.WriteFile(filepath.Join(l.importingDir(), "half.epub"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(t.Context(), l.store, l.dataDir, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if left := bookFiles(t, l); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
