package highlight

import (
	"regexp"
	"slices"
)

const (
	// A main language needs this many clear listings, or less when the title or a subject names it.
	fewestForMain  = 5
	fewestForNamed = 3
	// A few listings that can be in one of two relatives, and no clear one, are in the older language.
	fewestForOlder = 3
)

// context is what the title, the subjects and all listings of a book tell about a listing that is not clear.
type context struct {
	// main is the language of at least half of the clear listings. It can be empty.
	main string
	// clear counts the clear listings of each language.
	clear map[string]int
	// either counts the listings that can be in one of two relatives, by the older one.
	either map[string]int
	about  string
}

func contextOf(listings []evidence, about string) context {
	c := context{clear: map[string]int{}, either: map[string]int{}, about: about}
	known := 0
	for _, found := range listings {
		switch {
		case found.language == "":
			continue
		case found.either != "":
			c.either[found.language]++
		default:
			c.clear[found.language]++
		}
		known++
	}
	for _, l := range languages {
		count := c.clear[l.name] + c.sharedWith(l.name)
		if count*2 >= known && (count >= fewestForMain || count >= fewestForNamed && c.names(l.name)) {
			c.main = l.name
		}
	}
	return c
}

// inTitle finds the names of languages in a title or a subject.
var inTitle = map[string]*regexp.Regexp{
	"go":         regexp.MustCompile(`\b(Go|GO)\b|(?i:\bgolang\b)`),
	"python":     regexp.MustCompile(`(?i)\bpython\b`),
	"javascript": regexp.MustCompile(`(?i)\bjavascript\b|\bJS\b|\bnode\.?js\b`),
	"typescript": regexp.MustCompile(`(?i)\btypescript\b`),
	"css":        regexp.MustCompile(`\bCSS\b`),
	"rust":       regexp.MustCompile(`\bRust\b`),
	"c":          regexp.MustCompile(`\bC([^\w+#.\x27’-]|$)`),
	"cpp":        regexp.MustCompile(`\bC\+\+`),
	"php":        regexp.MustCompile(`\bPHP\b`),
	"zig":        regexp.MustCompile(`\bZig\b`),
	"sql":        regexp.MustCompile(`SQL\b|\bSQLite\b`),
	"shell":      regexp.MustCompile(`(?i)\b(bash|shell)\b`),
	"java":       regexp.MustCompile(`(?i)\bjava\b`),
	"csharp":     regexp.MustCompile(`\bC#`),
	"ruby":       regexp.MustCompile(`\bRuby\b`),
}

func (c context) names(language string) bool {
	name := inTitle[language]
	return name != nil && name.MatchString(c.about)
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
// The listings win over the title.
func (c context) relative(f relatives) string {
	older, newer := c.clear[f.older], c.clear[f.newer]
	namesOlder, namesNewer := c.names(f.older), c.names(f.newer)
	switch {
	case older > newer:
		return f.older
	case newer > older:
		return f.newer
	case namesOlder && !namesNewer:
		return f.older
	case namesNewer && !namesOlder:
		return f.newer
	case newer == 0 && c.either[f.older] >= fewestForOlder:
		return f.older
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
