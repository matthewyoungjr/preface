package epub

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/matthewyoungjr/preface/internal/book"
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

// noteMark is a link with only a number or a sign, such as "[1]" or "*".
var noteMark = regexp.MustCompile(`<a href="#link-(\d+)">(?:<[a-z]+>)*(\[?(?:\d{1,3}|[*†‡§]{1,3})\]?)(?:</[a-z]+>)*</a>`)

// resolveLinks replaces the tokens with "#section.block". Without a target only the text stays,
// in an anchor that leads nowhere.
func (c *converter) resolveLinks() {
	c.findPlainNotes()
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
	at, ok := c.targetOf(linkToken.FindStringSubmatch(token)[1])
	if !ok {
		return "<a>"
	}
	href := fmt.Sprintf(`href="#%d.%d"`, at.section, at.block)
	destination := c.sections[at.section].Blocks[at.block]
	if destination.NoteKey == "" || at == here {
		return "<a " + href + ">"
	}
	usedNotes[at] = true
	return fmt.Sprintf(`<a data-note="%[1]s" href="#%[1]s">`, destination.NoteKey)
}

// findPlainNotes finds the notes of older books, which have no name for them. The mark and its note link to each other.
// Such a note stays in the page flow, because it can be part of a chapter with notes.
func (c *converter) findPlainNotes() {
	for s := range c.sections {
		for b := range c.sections[s].Blocks {
			c.findNotesOf(place{section: s, block: b})
		}
	}
}

func (c *converter) findNotesOf(here place) {
	block := c.sections[here.section].Blocks[here.block]
	for _, match := range noteMark.FindAllStringSubmatch(block.HTML, -1) {
		link, mark := match[1], match[2]
		// The note itself starts with the same mark.
		if strings.HasPrefix(strings.TrimSpace(block.Text), mark) {
			continue
		}
		at, ok := c.targetOf(link)
		if !ok || !c.linksTo(at, here) {
			continue
		}
		if note := &c.sections[at.section].Blocks[at.block]; note.Kind == book.Text {
			c.noteCount++
			note.NoteKey = "n" + strconv.Itoa(c.noteCount)
		}
	}
}

func (c *converter) targetOf(linkNumber string) (place, bool) {
	number, err := strconv.Atoi(linkNumber)
	if err != nil || number >= len(c.links) {
		return place{}, false
	}
	at, ok := c.places[c.links[number]]
	return at, ok
}

func (c *converter) linksTo(from, to place) bool {
	for _, match := range linkToken.FindAllStringSubmatch(c.sections[from.section].Blocks[from.block].HTML, -1) {
		if at, ok := c.targetOf(match[1]); ok && at == to {
			return true
		}
	}
	return false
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
