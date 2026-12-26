package library

import (
	"context"
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"bookreader/internal/book"
	"bookreader/internal/store"
)

const (
	maxMatches     = 200
	minQueryLength = 2
	textBefore     = 34
	textAfter      = 60
)

type SearchResult struct {
	Matches []Match `json:"matches"`
	// HasMore is true when the book has more matches than the list.
	HasMore bool `json:"hasMore"`
}

// Match is a place in the book, with some text around it. A match in a footnote has the place of its mark.
type Match struct {
	book.Passage
	Before string `json:"before"`
	After  string `json:"after"`
	InNote bool   `json:"inNote"`
}

// Search ignores accents and case. It finds whole words, and the start of the last one.
func (l *Library) Search(ctx context.Context, bookID, query string) (SearchResult, error) {
	result := SearchResult{Matches: []Match{}}
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) < minQueryLength {
		return result, nil
	}
	found, err := l.store.Search(ctx, bookID, query, maxMatches+1)
	if err != nil {
		return result, err
	}
	marks, err := l.noteMarks(ctx, bookID, found)
	if err != nil {
		return result, err
	}
	for _, block := range found {
		result.Matches = append(result.Matches, matchesIn(block, marks)...)
	}
	if len(result.Matches) > maxMatches {
		result.Matches, result.HasMore = result.Matches[:maxMatches], true
	}
	return result, nil
}

func matchesIn(block store.FoundBlock, marks map[string]book.Passage) []Match {
	mark, isMarked := marks[block.NoteKey]
	if block.NoteKey != "" && !isMarked {
		return nil
	}
	var matches []Match
	parts := strings.Split(block.Matched, store.MatchStart)
	text := []rune(strings.NewReplacer(store.MatchStart, "", store.MatchEnd, "").Replace(block.Matched))
	start := utf8.RuneCountInString(parts[0])
	for _, part := range parts[1:] {
		quote, rest, _ := strings.Cut(part, store.MatchEnd)
		end := start + utf8.RuneCountInString(quote)
		match := Match{
			Passage: book.Passage{SectionID: block.SectionID, StartBlock: block.Block, StartOffset: start, EndBlock: block.Block, EndOffset: end},
			Before:  before(text[:start]),
			After:   after(text[end:]),
			InNote:  isMarked,
		}
		if isMarked {
			match.Passage = mark
		}
		match.Quote = quote
		matches = append(matches, match)
		start = end + utf8.RuneCountInString(rest)
	}
	return matches
}

// before returns the end of the text, without a cut word.
func before(text []rune) string {
	if len(text) <= textBefore {
		return string(text)
	}
	cut := string(text[len(text)-textBefore:])
	if _, words, ok := strings.Cut(cut, " "); ok {
		cut = words
	}
	return "…" + cut
}

// after returns the start of the text, without a cut word.
func after(text []rune) string {
	if len(text) <= textAfter {
		return string(text)
	}
	cut := string(text[:textAfter])
	if last := strings.LastIndex(cut, " "); last > 0 {
		cut = cut[:last]
	}
	return cut + "…"
}

var (
	noteMark = regexp.MustCompile(`<a [^>]*data-note="([^"]+)"[^>]*>(.*?)</a>`)
	tag      = regexp.MustCompile(`<[^>]*>`)
)

// noteMarks returns the place of each footnote mark, by the key of its note. Most searches need none.
func (l *Library) noteMarks(ctx context.Context, bookID string, found []store.FoundBlock) (map[string]book.Passage, error) {
	places := map[string]book.Passage{}
	if !slices.ContainsFunc(found, func(b store.FoundBlock) bool { return b.NoteKey != "" }) {
		return places, nil
	}
	marks, err := l.store.NoteMarks(ctx, bookID)
	for _, m := range marks {
		for _, at := range noteMark.FindAllStringSubmatchIndex(m.HTML, -1) {
			key := html.UnescapeString(m.HTML[at[2]:at[3]])
			start := lengthOf(m.HTML[:at[4]])
			end := start + lengthOf(m.HTML[at[4]:at[5]])
			if _, ok := places[key]; !ok {
				places[key] = book.Passage{SectionID: m.SectionID, StartBlock: m.Block, StartOffset: start, EndBlock: m.Block, EndOffset: end}
			}
		}
	}
	return places, err
}

func lengthOf(content string) int {
	return utf8.RuneCountInString(html.UnescapeString(tag.ReplaceAllString(content, "")))
}
