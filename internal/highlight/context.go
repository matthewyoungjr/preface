package highlight

import (
	"maps"
	"slices"
)

const (
	// A main language needs this many clear listings.
	fewestForMain = 5
	// A few listings that can be in one of two relatives, and no clear one, are in the older language.
	fewestForOlder = 3
)

// context is what all listings of a book tell about one that is not clear.
type context struct {
	// main is the language of at least half of the clear listings. It can be empty.
	main string
	// clear counts the clear listings of each language.
	clear map[string]int
	// either counts the listings that can be in one of two relatives, by the older one.
	either map[string]int
}

func contextOf(named []string, unnamed []evidence) context {
	c := context{clear: map[string]int{}, either: map[string]int{}}
	known := 0
	for i, found := range unnamed {
		language := named[i]
		if language == "" {
			language = found.language
		}
		switch {
		case language == "":
			continue
		case found.either != "":
			c.either[language]++
		default:
			c.clear[language]++
		}
		known++
	}
	for _, language := range slices.Sorted(maps.Keys(c.clear)) {
		count := c.clear[language] + c.sharedWith(language)
		if count >= fewestForMain && count*2 >= known {
			c.main = language
		}
	}
	return c
}

// sharedWith returns the number of listings that a language and its relative can both have, if the language wins them.
func (c context) sharedWith(language string) int {
	for _, f := range families {
		if (language == f.older || language == f.newer) && c.relative(f) == language {
			return c.either[f.older]
		}
	}
	return 0
}

// relative chooses between two relatives for the listings that can be in both. It returns nothing when the book does not tell.
func (c context) relative(f relatives) string {
	older, newer := c.clear[f.older], c.clear[f.newer]
	switch {
	case older > newer, newer == 0 && c.either[f.older] >= fewestForOlder:
		return f.older
	case newer > older:
		return f.newer
	}
	return ""
}

// choose returns the language of a listing, or nothing when it is not certain. No label is better than a wrong one.
func (c context) choose(found evidence) string {
	if found.either != "" {
		i := slices.IndexFunc(families, func(f relatives) bool { return f.older == found.language })
		return c.relative(families[i])
	}
	if found.language == "" && slices.Contains(found.possible, c.main) {
		return c.main
	}
	return found.language
}
