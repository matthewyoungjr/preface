package book

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fold prepares text for a search. It removes accents and capitals, and makes spaces, hyphens and quotes the same.
func Fold(text string) string {
	folded, _ := fold(text)
	return string(folded)
}

// FindAll returns the start and the end of each match, in code points of the text.
func FindAll(text, words string) [][2]int {
	letters, places := fold(text)
	wanted, _ := fold(strings.TrimSpace(words))
	if len(wanted) == 0 {
		return nil
	}
	var found [][2]int
	for i := 0; i+len(wanted) <= len(letters); i++ {
		if !slices.Equal(letters[i:i+len(wanted)], wanted) {
			continue
		}
		end := i + len(wanted)
		found = append(found, [2]int{places[i], places[end-1] + 1})
		i = end - 1
	}
	return found
}

// fold also returns the place of each character in the text. An accent on its own belongs to no place.
func fold(text string) (letters []rune, places []int) {
	letters, places = make([]rune, 0, len(text)), make([]int, 0, len(text))
	at := 0
	for _, r := range text {
		for _, letter := range foldRune(r) {
			isSecondSpace := letter == ' ' && len(letters) > 0 && letters[len(letters)-1] == ' '
			if !isSecondSpace {
				letters, places = append(letters, letter), append(places, at)
			}
		}
		at++
	}
	return letters, places
}

// A keyboard types straight quotes. A soft hyphen is not visible.
var plain = map[rune][]rune{'‘': {'\''}, '’': {'\''}, '“': {'"'}, '”': {'"'}, '\u00ad': nil}

func foldRune(r rune) []rune {
	letters, isKnown := plain[r]
	switch {
	case isKnown:
		return letters
	case unicode.IsSpace(r):
		return []rune{' '}
	case r <= unicode.MaxASCII:
		return []rune{unicode.ToLower(r)}
	case unicode.Is(unicode.Pd, r):
		return []rune{'-'}
	}
	for _, part := range norm.NFKD.String(string(r)) {
		if !unicode.Is(unicode.Mn, part) {
			letters = append(letters, unicode.ToLower(part))
		}
	}
	return letters
}
