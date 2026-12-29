package library

import (
	"context"
	"fmt"
	"slices"

	"github.com/matthewyoungjr/preface/internal/book"
)

// Layout is how the reader shows a book: its text, or images of its printed pages.
type Layout string

const (
	BookLayout    Layout = "book"
	PrintedLayout Layout = "printed"
)

var notices = map[book.PrintedReason]string{
	book.TextMissing:    "This PDF is scanned, so it opens as printed.",
	book.UnknownSymbols: "Some characters in this PDF can’t be read, so it opens as printed.",
	book.ManyFormulas:   "This PDF has many formulas, so it opens as printed.",
	book.CopyForbidden:  "This PDF doesn’t allow copying, so it opens as printed.",
}

// layoutsOf returns the layouts that a book can have, the best one first.
func layoutsOf(b book.Book) []Layout {
	switch {
	case len(b.Pages) == 0:
		return []Layout{BookLayout}
	case !hasText(b):
		return []Layout{PrintedLayout}
	case b.Printed != "":
		return []Layout{PrintedLayout, BookLayout}
	}
	return []Layout{BookLayout, PrintedLayout}
}

// canCopy is false when the text is missing or its characters are not certain. A book with many formulas has good text.
func canCopy(b book.Book) bool {
	return hasText(b) && (b.Printed == "" || b.Printed == book.ManyFormulas)
}

func hasText(b book.Book) bool {
	return slices.ContainsFunc(b.Sections, func(s book.Section) bool {
		return slices.ContainsFunc(s.Blocks, func(block book.Block) bool { return block.Text != "" })
	})
}

// setLayout applies the choice of the reader, or explains once why the book opens as printed.
func (l *Library) setLayout(ctx context.Context, opened *OpenedBook, reason book.PrintedReason) error {
	saved, err := l.store.Layout(ctx, opened.ID)
	if err != nil {
		return err
	}
	opened.Layout = opened.Layouts[0]
	if saved.Choice != "" && len(opened.Layouts) > 1 {
		opened.Layout = Layout(saved.Choice)
		return nil
	}
	if reason == "" || saved.Told {
		return nil
	}
	opened.Notice = notices[reason]
	return l.store.MarkTold(ctx, opened.ID)
}

// SetLayout remembers the choice of the reader for one book.
func (l *Library) SetLayout(ctx context.Context, bookID string, layout Layout) error {
	if layout != BookLayout && layout != PrintedLayout {
		return fmt.Errorf("unknown layout %q", layout)
	}
	return l.store.SaveLayout(ctx, bookID, string(layout))
}
