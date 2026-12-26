package pdf

import (
	"strings"
	"unicode"
)

// titles holds the contents entries that lead to one page and are not found yet.
type titles map[string][]titleEntry

type titleEntry struct{ index, depth int }

func titlesOn(outline []outlineEntry, page int) titles {
	found := titles{}
	for i, entry := range outline {
		if key := squash(entry.title); entry.page == page && key != "" {
			found[key] = append(found[key], titleEntry{index: i, depth: entry.depth})
		}
	}
	return found
}

func (t titles) has(text string) bool { return len(t[squash(text)]) > 0 }

// squash compares titles without spaces, numbers and punctuation.
func squash(text string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text)
}

// takeTitle returns the contents entry with this title, or nil. Each entry is found once.
func (c *pageConverter) takeTitle(text string) *titleEntry {
	key := squash(text)
	found := c.titles[key]
	if len(found) == 0 {
		return nil
	}
	c.titles[key] = found[1:]
	return &found[0]
}
