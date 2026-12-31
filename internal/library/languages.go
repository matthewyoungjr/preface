package library

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/highlight"
	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/importer/epub"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/store"
)

// choiceFor returns the choice of the reader for one listing. A choice whose text is not there any more does not count.
func choiceFor(choices store.LanguageChoices, l store.Listing) (language string, ok bool) {
	i := slices.IndexFunc(choices.Listings, func(c store.ListingChoice) bool {
		return c.Position.SectionID == l.SectionID && c.Position.Block == l.Number && strings.HasPrefix(l.Text, c.Position.Quote)
	})
	if i < 0 {
		return "", false
	}
	return choices.Listings[i].Language, true
}

// chosenLanguage returns the label of a listing: the choice for it, the choice for its label, or what the app finds.
func chosenLanguage(choices store.LanguageChoices, l store.Listing) string {
	if language, ok := choiceFor(choices, l); ok {
		return language
	}
	label := highlight.Label(l.FoundLanguage)
	if language, ok := choices.Labels[label]; ok && l.FoundLanguage != highlight.Output {
		return language
	}
	return label
}

// recolor shows each listing in its language, and returns the ones that change.
func recolor(choices store.LanguageChoices, listings []store.Listing) []store.Listing {
	var changed []store.Listing
	for i := range listings {
		l := &listings[i]
		label := chosenLanguage(choices, *l)
		if label == l.Language {
			continue
		}
		language := label
		if label == highlight.Label(l.FoundLanguage) {
			// The found name can be more exact than its label.
			language = l.FoundLanguage
		}
		highlight.Recolor(&l.Block, language)
		changed = append(changed, *l)
	}
	return changed
}

// applyChoices shows the choices of the reader in a new conversion.
func applyChoices(content *book.Book, choices store.LanguageChoices) {
	for i := range content.Sections {
		section := &content.Sections[i]
		for j, block := range section.Blocks {
			if block.Kind != book.Code {
				continue
			}
			for _, l := range recolor(choices, []store.Listing{{SectionID: section.ID, Number: j, Block: block}}) {
				section.Blocks[j] = l.Block
			}
		}
	}
}

// RecolorBooks finds the code languages again in the books that older rules coloured. It uses the text in the library.
// When ctx ends, the next call continues with the books that are left.
func (l *Library) RecolorBooks(ctx context.Context) error {
	left, err := l.store.FindOldColors(ctx, highlight.Version)
	if err != nil {
		return err
	}
	for len(left) > 0 {
		id, err := l.open.waitForClosed(ctx, left)
		if err != nil {
			return err
		}
		err = l.recolorBook(ctx, id)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, errBookOpen) {
			continue
		}
		// The reader can remove a book at any time.
		if err != nil && !errors.Is(err, store.ErrNoBook) {
			slog.Error("colour the code of a book again", "book", id, "error", err)
		}
		left = slices.DeleteFunc(left, func(other string) bool { return other == id })
	}
	return nil
}

func (l *Library) recolorBook(ctx context.Context, bookID string) error {
	code, err := l.store.CodeOf(ctx, bookID)
	if err != nil {
		return err
	}
	if code.Rules == 0 && len(code.Listings) > 0 {
		if err := l.readNames(ctx, bookID, &code); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("read the code languages in the original file", "book", bookID, "error", err)
		}
	}
	findLanguages(&code)
	return l.open.whileClosed(bookID, func() error {
		choices, err := l.store.LanguageChoices(ctx, bookID)
		if err != nil {
			return err
		}
		recolor(choices, code.Listings)
		return l.store.SaveColors(ctx, bookID, code)
	})
}

// findLanguages applies the rules of today to the listings.
func findLanguages(code *store.CodeOf) {
	blocks := make([]book.Block, len(code.Listings))
	for i, l := range code.Listings {
		blocks[i] = l.Block
	}
	highlight.Find(&book.Book{Title: code.Title, Subjects: code.Subjects, Sections: []book.Section{{Blocks: blocks}}})
	for i := range blocks {
		code.Listings[i].FoundLanguage = blocks[i].FoundLanguage
	}
	code.Rules = highlight.Version
}

// readNames reads the names of the languages and the subjects from the original file. It does not change the file.
func (l *Library) readNames(ctx context.Context, bookID string, code *store.CodeOf) (err error) {
	source, err := l.store.Source(ctx, bookID)
	if err != nil {
		return err
	}
	original := filepath.Join(l.dataDir, source.Path)
	if importer.Format(source.Format) == importer.PDF {
		code.Subjects, err = pdf.Subjects(l.pdf, original)
		return err
	}
	images, err := os.MkdirTemp(l.importingDir(), "")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(images)) }()
	content, err := epub.Convert(ctx, original, images, l.limits, func(int, int) {})
	if err != nil {
		return err
	}
	code.Subjects = content.Subjects
	copyNames(bookID, content, code.Listings)
	return nil
}

// copyNames compares the text too, because an older version of the app can have other blocks.
func copyNames(bookID string, content book.Book, listings []store.Listing) {
	type place struct {
		sectionID string
		number    int
		text      string
	}
	names := map[place]string{}
	for i, section := range content.Sections {
		for j, block := range section.Blocks {
			names[place{store.SectionID(bookID, i), j, block.Text}] = block.GivenLanguage
		}
	}
	for i, l := range listings {
		listings[i].GivenLanguage = names[place{l.SectionID, l.Number, l.Text}]
	}
}

// moveChoices finds the corrected listings in the new text. A choice that is not found stays as it is, and does nothing.
func moveChoices(content book.Book, choices store.LanguageChoices) store.LanguageChoices {
	moved := store.LanguageChoices{Labels: maps.Clone(choices.Labels), Listings: slices.Clone(choices.Listings)}
	for i, c := range moved.Listings {
		if place, ok := content.FindListing(c.Position); ok {
			moved.Listings[i].Position = place
		}
	}
	return moved
}
