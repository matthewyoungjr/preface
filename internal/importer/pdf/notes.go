package pdf

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/matthewyoungjr/preface/internal/book"
)

// noteMark is the number or sign at the start of a footnote.
var noteMark = regexp.MustCompile(`^(\d{1,3}|[*†‡§])\s?\pL`)

// takeNotes removes the small rows at the bottom of the page.
func (c *pageConverter) takeNotes(rows []row) (left, notes []row) {
	start := len(rows)
	for start > 0 {
		r := rows[start-1]
		if r.size > 0.92*c.book.bodySize || r.isFixed() || r.baseline < c.page.box.height()/3 {
			break
		}
		start--
	}
	// Other small print can also end the page. A note starts with its mark.
	for start < len(rows) && !noteMark.MatchString(rows[start].text) {
		start++
	}
	return rows[:start], rows[start:]
}

// linkNotes makes the mark in the text a link to the note at the bottom of the same page.
func (c *pageConverter) linkNotes(rows, notes []row) {
	for i, note := range notes {
		if match := noteMark.FindStringSubmatch(note.text); match != nil {
			linkMark(rows, match[1], c.noteKey(i))
		}
	}
}

func (c *pageConverter) noteKey(index int) string {
	return fmt.Sprintf("n%d-%d", c.page.number, index)
}

func linkMark(rows []row, mark, key string) {
	for _, r := range rows {
		if r.isFixed() {
			continue
		}
		for start := range r.glyphs {
			if end := start + utf8.RuneCountInString(mark); isMarkAt(r, start, end, mark) {
				for i := start; i < end; i++ {
					r.glyphs[i].note = key
				}
				return
			}
		}
	}
}

// isMarkAt finds a raised number, or a sign, after a word.
func isMarkAt(r row, start, end int, mark string) bool {
	if start == 0 || end > len(r.glyphs) || r.glyphs[start].note != "" || !canHaveMark(r.glyphs[start-1], r) {
		return false
	}
	if end < len(r.glyphs) && isRaised(r.glyphs[end], r) {
		return false
	}
	return isMark(r.glyphs[start:end], r, mark)
}

// isMark accepts a sign on the line, but a number only when all of it is raised.
func isMark(glyphs []glyph, r row, mark string) bool {
	text, isAllRaised := "", true
	for _, g := range glyphs {
		text += g.text
		isAllRaised = isAllRaised && isRaised(g, r)
	}
	return text == mark && (isAllRaised || !unicode.IsDigit([]rune(mark)[0]))
}

// canHaveMark is false for a digit or a variable, because a number after it is a power.
func canHaveMark(g glyph, r row) bool {
	return !isRaised(g, r) && !g.font.math && !strings.ContainsFunc(g.text, unicode.IsDigit)
}

func isRaised(g glyph, r row) bool { return !isBlank(g) && scriptOf(g, r) == "sup" }

func (c *pageConverter) addNotes(rows []row) {
	c.margins = c.book.usual[c.side(rows[0].column)]
	for i, r := range rows {
		if i > 0 && !noteMark.MatchString(r.text) {
			c.appendRow(&c.drafts[len(c.drafts)-1], r)
			continue
		}
		c.start(draft{kind: book.Note, tag: "p", note: c.noteKey(i)}, r)
	}
}

var (
	noteLink      = regexp.MustCompile(`data-note="([^"]+)"`)
	markInText    = regexp.MustCompile(`^(\d{1,3}|[*†‡§]) *`)
	markInHTML    = regexp.MustCompile(`^<p>(<sup>)?(\d{1,3}|[*†‡§])(</sup>)? *`)
	noteParagraph = regexp.MustCompile(`^<p>(.*)</p>$`)
)

// finishNotes removes the mark of each note, because the pop-up opens beside it.
// A note without a link goes into the text. Otherwise nobody could read it.
func (c content) finishNotes() {
	linked := map[string]bool{}
	for _, block := range c.blocks {
		for _, match := range noteLink.FindAllStringSubmatch(block.HTML, -1) {
			linked[match[1]] = true
		}
	}
	for i := range c.blocks {
		block := &c.blocks[i]
		switch {
		case block.Kind != book.Note:
		case !linked[block.NoteKey]:
			block.Kind, block.NoteKey = book.Text, ""
			block.HTML = noteParagraph.ReplaceAllString(block.HTML, "<p><small>$1</small></p>")
		case markInText.MatchString(block.Text) && markInHTML.MatchString(block.HTML):
			block.Text = markInText.ReplaceAllString(block.Text, "")
			block.HTML = markInHTML.ReplaceAllString(block.HTML, "<p>")
		}
	}
}
