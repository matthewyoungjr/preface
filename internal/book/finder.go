package book

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// contextLength is how much text around a passage tells it from an equal one.
	contextLength = 40
	// edgeLength is how much text at the start and at the end of a passage must be the same.
	edgeLength = 20
)

var lineNumber = regexp.MustCompile(`(?m)^\s*\d+`)

// Finder looks for the passages of a book in a new conversion of the same file.
type Finder struct {
	old, next Book
	texts     []squeezed
}

// squeezed is the text of a section without spaces and hyphens, with the place of each character.
type squeezed struct {
	text   string
	places []place
}

// match is a part of a squeezed text. The end is not in it.
type match struct{ section, from, to int }

func NewFinder(old, next Book) *Finder {
	f := &Finder{old: old, next: next}
	for _, section := range next.Sections {
		text, places := squeeze(section.Blocks)
		f.texts = append(f.texts, squeezed{text, places})
	}
	return f
}

// Find looks on the old printed page and the pages next to it.
// Without the exact text, it returns a passage only when one place can be meant.
func (f *Finder) Find(p Passage) (Passage, bool) {
	p, _ = f.old.FindPassage(p)
	if exact := f.near(p, f.matches(squeezeText(p.Quote))); len(exact) > 0 {
		return f.passage(f.closest(p, exact))
	}
	quote := squeezeText(lineNumber.ReplaceAllString(p.Quote, ""))
	found := f.near(p, f.matches(quote))
	if len(found) == 0 {
		found = f.near(p, f.stretches(quote))
	}
	if len(found) != 1 {
		return p, false
	}
	return f.passage(found[0])
}

func (f *Finder) passage(m match) (Passage, bool) {
	places := f.texts[m.section].places
	first, last := places[m.from], places[m.to-1]
	return NewPassage(f.next.Sections[m.section], Passage{
		StartBlock: first.block, StartOffset: first.offset, EndBlock: last.block, EndOffset: last.offset + 1,
	})
}

// matches returns every place of a squeezed quote.
func (f *Finder) matches(quote string) []match {
	var found []match
	for i, section := range f.texts {
		for _, at := range indexAll(section.text, quote) {
			found = append(found, match{section: i, from: at, to: at + utf8.RuneCountInString(quote)})
		}
	}
	return found
}

// stretches returns the parts that start and end like the quote. The new text can have a line more or less inside.
func (f *Finder) stretches(quote string) []match {
	runes := []rune(quote)
	if len(runes) < 2*edgeLength {
		return nil
	}
	start, end := string(runes[:edgeLength]), string(runes[len(runes)-edgeLength:])
	var found []match
	for i, section := range f.texts {
		ends := indexAll(section.text, end)
		for _, from := range indexAll(section.text, start) {
			for _, last := range ends {
				to := last + edgeLength
				if length := to - from; length >= len(runes)/2 && length <= len(runes)*2 {
					found = append(found, match{section: i, from: from, to: to})
				}
			}
		}
	}
	return found
}

// near keeps the matches that start at most one printed page away from the old passage.
func (f *Finder) near(p Passage, matches []match) []match {
	page := f.old.pageAt(Position{SectionID: p.SectionID, Block: p.StartBlock, Offset: p.StartOffset})
	var near []match
	for _, m := range matches {
		at := f.texts[m.section].places[m.from]
		start := Position{SectionID: f.next.Sections[m.section].ID, Block: at.block, Offset: at.offset}
		if distance(f.next.pageAt(start), page) <= 1 {
			near = append(near, m)
		}
	}
	return near
}

// closest returns the match with the same text around it, because a short quote can repeat on a page.
func (f *Finder) closest(p Passage, matches []match) match {
	before, after := f.old.around(p)
	best, most := matches[0], -1
	for _, m := range matches {
		text := []rune(f.texts[m.section].text)
		same := sameEnd(contextBefore(text[:m.from]), before) + sameStart(contextAfter(text[m.to:]), after)
		if same > most || same == most && f.blocksAway(p, m) < f.blocksAway(p, best) {
			best, most = m, same
		}
	}
	return best
}

func (f *Finder) blocksAway(p Passage, m match) int {
	return distance(f.texts[m.section].places[m.from].block, p.StartBlock)
}

// around returns the context of a passage.
func (b Book) around(p Passage) (before, after []rune) {
	index := b.sectionIndex(p.SectionID)
	if index < 0 {
		return nil, nil
	}
	text, places := squeeze(b.Sections[index].Blocks)
	runes := []rune(text)
	from := sort.Search(len(places), func(i int) bool { return !places[i].isBefore(p.StartBlock, p.StartOffset) })
	to := sort.Search(len(places), func(i int) bool { return !places[i].isBefore(p.EndBlock, p.EndOffset) })
	return contextBefore(runes[:from]), contextAfter(runes[to:])
}

// contextBefore leaves out digits, because a listing can lose its line numbers.
func contextBefore(text []rune) []rune {
	text = withoutDigits(text[max(len(text)-2*contextLength, 0):])
	return text[max(len(text)-contextLength, 0):]
}

func contextAfter(text []rune) []rune {
	text = withoutDigits(text[:min(2*contextLength, len(text))])
	return text[:min(contextLength, len(text))]
}

func withoutDigits(text []rune) []rune {
	return slices.DeleteFunc(slices.Clone(text), unicode.IsDigit)
}

func (p place) isBefore(block, offset int) bool {
	return p.block < block || p.block == block && p.offset < offset
}

func sameStart(a, b []rune) int {
	length := 0
	for length < min(len(a), len(b)) && a[length] == b[length] {
		length++
	}
	return length
}

func sameEnd(a, b []rune) int {
	length := 0
	for length < min(len(a), len(b)) && a[len(a)-1-length] == b[len(b)-1-length] {
		length++
	}
	return length
}

func squeezeText(text string) string {
	squeezed, _ := squeeze([]Block{{Text: text}})
	return squeezed
}

// indexAll returns the places of a quote in a text, counted in characters.
func indexAll(text, quote string) []int {
	if quote == "" {
		return nil
	}
	var found []int
	characters := 0
	for {
		next := strings.Index(text, quote)
		if next < 0 {
			return found
		}
		characters += utf8.RuneCountInString(text[:next])
		found = append(found, characters)
		// The next match can overlap this one.
		characters++
		_, size := utf8.DecodeRuneInString(quote)
		text = text[next+size:]
	}
}
