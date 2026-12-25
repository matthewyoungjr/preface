package epub

import (
	"fmt"
	"regexp"
	"strconv"

	"bookreader/internal/book"
)

type place struct {
	section int
	block   int
}

// placeIndex maps link targets to blocks. A target without a fragment is the start of a file.
type placeIndex map[target]place

func (p placeIndex) addSection(section int, path string, ids map[string]int) {
	if _, taken := p[target{path: path}]; taken {
		return
	}
	p[target{path: path}] = place{section: section}
	for id, block := range ids {
		p[target{path: path, fragment: id}] = place{section: section, block: block}
	}
}

func (p placeIndex) findOrFileStart(l link) (place, bool) {
	if !l.hasTarget {
		return place{}, false
	}
	if at, ok := p[l.target]; ok {
		return at, true
	}
	at, ok := p[target{path: l.target.path}]
	return at, ok
}

var linkToken = regexp.MustCompile(`<a href="#link-(\d+)">`)

// resolveLinks replaces the tokens with "#section.block". Without a target only the text stays,
// in an anchor that leads nowhere.
func (c *converter) resolveLinks() {
	usedNotes := map[place]bool{}
	for s := range c.sections {
		for b := range c.sections[s].Blocks {
			here := place{section: s, block: b}
			block := &c.sections[s].Blocks[b]
			block.HTML = linkToken.ReplaceAllStringFunc(block.HTML, func(token string) string {
				return c.resolveLink(token, here, usedNotes)
			})
		}
	}
	c.showUnusedNotes(usedNotes)
}

func (c *converter) resolveLink(token string, here place, usedNotes map[place]bool) string {
	number, err := strconv.Atoi(linkToken.FindStringSubmatch(token)[1])
	if err != nil || number >= len(c.links) {
		return "<a>"
	}
	at, ok := c.places[c.links[number]]
	if !ok {
		return "<a>"
	}
	href := fmt.Sprintf(`href="#%d.%d"`, at.section, at.block)
	destination := c.sections[at.section].Blocks[at.block]
	if destination.Kind != book.Note || at == here {
		return "<a " + href + ">"
	}
	usedNotes[at] = true
	return fmt.Sprintf(`<a data-note="%s" %s>`, destination.NoteKey, href)
}

// showUnusedNotes puts notes without a marker into the page flow. Otherwise nobody could read them.
func (c *converter) showUnusedNotes(usedNotes map[place]bool) {
	for s := range c.sections {
		for b := range c.sections[s].Blocks {
			block := &c.sections[s].Blocks[b]
			if block.Kind == book.Note && !usedNotes[place{section: s, block: b}] {
				block.Kind, block.NoteKey = book.Text, ""
			}
		}
	}
}
