package library

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewyoungjr/quire/internal/book"
	"github.com/matthewyoungjr/quire/internal/store"
)

func TestMarkdown(t *testing.T) {
	entries := []store.NotebookEntry{
		{Title: "C &\nGo", Author: "A. Writer", Chapter: "Two", Section: 2, Parts: []book.Part{
			{Text: "First."}, {Text: "Second."}, {Text: "\ta := `x`\n\n```", IsCode: true, Language: "C++"}, {Text: "After."},
		}},
		{Title: "C &\nGo", Chapter: "One", Section: 1, Block: 10, Parts: []book.Part{{Text: "no language", IsCode: true}}},
		{Title: "C &\nGo", Chapter: "One", Section: 1, Block: 9, Offset: 5, Parts: []book.Part{{Text: "Later"}}, Note: "one\ntwo\n\n# three"},
		{Title: "C &\nGo", Section: 1, Block: 9, Offset: 1, Parts: []book.Part{{Text: "Sooner"}}},
	}
	want := `# C \& Go

A. Writer

> Sooner

## One

> Later

**Note:** one\
two

\# three

'''
no language
'''

## Two

> First.
>
> Second.

''''cpp
	a := 'x'

'''
''''

> After.
`
	want = strings.ReplaceAll(want, "'", "`")
	entries[0].Author, entries[3].Author = "", "A. Writer"
	if got := markdownOf(entries); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestEscapeMarkdown(t *testing.T) {
	tests := map[string]string{
		"plain, text. It's 3.5 - fine!": "plain, text. It's 3.5 - fine!",
		"*a* snake_case `c` [l](x)":     "\\*a\\* snake\\_case \\`c\\` \\[l\\](x)",
		"<b> & \\ ~~x~~ $5 a==b |":      `\<b\> \& \\ \~\~x\~\~ \$5 a\==b \|`,
		"# head":                        `\# head`,
		"- one\n+ two\n12. three":       "\\- one\\\n\\+ two\\\n12\\. three",
		"1984) x":                       `1984\) x`,
		"  a  \n  b  ":                  "a\\\nb",
		"title\n===\n---":               "title\\\n\\===\\\n\\---",
	}
	for text, want := range tests {
		if got := escapeMarkdown(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestExportName(t *testing.T) {
	tests := map[string]string{
		"Go: channels":           "Go channels",
		"../../etc/passwd":       "etc passwd",
		".hidden":                "hidden",
		"a\x00b\nc":              "ab c",
		" /: ":                   "Untitled",
		"":                       "Untitled",
		strings.Repeat("é", 300): strings.Repeat("é", 100),
	}
	for title, want := range tests {
		if got := exportName(title); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
}

func TestExport(t *testing.T) {
	l := newLibrary(t)
	folder := t.TempDir()
	if count, err := l.ExportAll(t.Context(), folder); count != 0 || err != nil {
		t.Errorf("without highlights: %d, %v", count, err)
	}
	for _, id := range []string{"a", "b"} {
		addReadingBook(t, l, id)
		addHighlight(t, l, id, book.Passage{SectionID: id + "-1", EndOffset: 8}, "In "+id)
	}
	if err := l.RemoveBook(t.Context(), "a", false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "Harbour.md"), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}

	if count, err := l.ExportAll(t.Context(), folder); count != 2 || err != nil {
		t.Fatalf("%d files, %v", count, err)
	}
	for name, want := range map[string]string{"Harbour.md": "mine", "Harbour 2.md": "In a", "Harbour 3.md": "In b"} {
		if content, err := os.ReadFile(filepath.Join(folder, name)); err != nil || !strings.Contains(string(content), want) {
			t.Errorf("%s: %q, %v", name, content, err)
		}
	}

	path := filepath.Join(folder, "one.md")
	if err := l.ExportBook(t.Context(), "b", path); err != nil {
		t.Fatal(err)
	}
	if content, _ := os.ReadFile(path); !strings.Contains(string(content), "## Two\n\n> The end.\n\n**Note:** In b\n") {
		t.Errorf("one book: %s", content)
	}
	if err := l.ExportBook(t.Context(), "gone", path); !errors.Is(err, ErrNoHighlights) {
		t.Errorf("a book without highlights: %v", err)
	}
	if _, err := l.ExportAll(t.Context(), filepath.Join(folder, "missing")); err == nil {
		t.Error("a missing folder must be an error")
	}
}
