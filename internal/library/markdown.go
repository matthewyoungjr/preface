package library

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/highlight"
	"github.com/matthewyoungjr/preface/internal/store"
)

// markdownOf writes the highlights of one book in reading order.
// The title is only in the file name. Apps such as Obsidian show that name above the text, so a heading would repeat it.
func markdownOf(entries []store.NotebookEntry) string {
	entries = slices.Clone(entries)
	slices.SortStableFunc(entries, func(a, b store.NotebookEntry) int {
		return cmp.Or(cmp.Compare(a.Section, b.Section), cmp.Compare(a.Block, b.Block), cmp.Compare(a.Offset, b.Offset))
	})
	var paragraphs []string
	if author := oneLine(entries[0].Author); author != "" {
		paragraphs = append(paragraphs, author)
	}
	chapter := ""
	for _, entry := range entries {
		if entry.Chapter != chapter && entry.Chapter != "" {
			paragraphs = append(paragraphs, "## "+oneLine(entry.Chapter))
		}
		chapter = entry.Chapter
		paragraphs = append(paragraphs, markdownParts(entry.Parts)...)
		if entry.Note != "" {
			paragraphs = append(paragraphs, "**Note:** "+escapeMarkdown(entry.Note))
		}
	}
	return strings.Join(paragraphs, "\n\n") + "\n"
}

// markdownParts joins the paragraphs of one highlight into one quote. Code goes into fenced blocks.
func markdownParts(parts []book.Part) []string {
	var written []string
	inQuote := false
	for _, part := range parts {
		if part.IsCode {
			written = append(written, fencedBlock(part))
			inQuote = false
			continue
		}
		quote := "> " + strings.ReplaceAll(escapeMarkdown(part.Text), "\n", "\n> ")
		if inQuote {
			written[len(written)-1] += "\n>\n" + quote
			continue
		}
		written = append(written, quote)
		inQuote = true
	}
	return written
}

var backticks = regexp.MustCompile("`+")

// fencedBlock uses a fence that is longer than any row of backticks in the code.
func fencedBlock(part book.Part) string {
	length := 3
	for _, row := range backticks.FindAllString(part.Text, -1) {
		length = max(length, len(row)+1)
	}
	fence := strings.Repeat("`", length)
	return fence + highlight.FenceName(part.Language) + "\n" + part.Text + "\n" + fence
}

func oneLine(text string) string {
	return escapeMarkdown(strings.Join(strings.Fields(text), " "))
}

var (
	// $ starts a formula, == a highlight and % a comment in some Markdown apps.
	markdownSigns = regexp.MustCompile("[\\\\`*_\\[\\]<>&~|$]|==|%%")
	// These have a meaning only at the start of a line.
	lineSigns = regexp.MustCompile(`(?m)^([ \t]*)(?:([-+#=])|(\d+)([.)]))`)
	lineBreak = regexp.MustCompile(`[ \t]*\n[ \t]*`)
)

// escapeMarkdown makes the text look the same in Markdown as in the app. It keeps the line breaks.
func escapeMarkdown(text string) string {
	text = lineBreak.ReplaceAllString(strings.TrimSpace(text), "\n")
	text = markdownSigns.ReplaceAllString(text, `\$0`)
	text = lineSigns.ReplaceAllString(text, `$1$3\$2$4`)
	lines := strings.Split(text, "\n")
	for i := range len(lines) - 1 {
		// A backslash at the end of a line is a line break, but not before an empty line.
		if lines[i] != "" && lines[i+1] != "" {
			lines[i] += `\`
		}
	}
	return strings.Join(lines, "\n")
}
