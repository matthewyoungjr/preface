package pdf

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/matthewyoungjr/quire/internal/book"
)

// paragraph joins rows into clean HTML and matching plain text.
type paragraph struct {
	book  *survey
	runs  []run
	plain bool
	// starts holds the offsets where the paragraph continues on the next page.
	starts []int
}

// run is a piece of text with one style, or one picture.
type run struct {
	tag     string
	text    string
	picture string
	// note is the key of the footnote that the text leads to.
	note string
}

func (s *survey) newParagraph(rows []draftRow) *paragraph {
	p := &paragraph{book: s}
	for i, r := range rows {
		if i > 0 {
			p.joinLine(r.row)
			if r.page != rows[i-1].page {
				p.starts = append(p.starts, p.length())
			}
		}
		p.add(r.row)
	}
	return p
}

func (p *paragraph) length() int { return utf8.RuneCountInString(p.text()) }

// text is the text content of the HTML, character for character.
func (p *paragraph) text() string {
	var text strings.Builder
	for _, r := range p.runs {
		text.WriteString(r.text)
	}
	return strings.ReplaceAll(text.String(), hyphen, "-")
}

func (p *paragraph) html() string {
	var markup strings.Builder
	for _, r := range p.runs {
		content := r.picture + html.EscapeString(strings.ReplaceAll(r.text, hyphen, "-"))
		if r.note != "" && !p.plain {
			content = fmt.Sprintf(`<a data-note="%[1]s" href="#%[1]s">%[2]s</a>`, r.note, content)
		}
		if r.tag != "" && !p.plain {
			content = "<" + r.tag + ">" + content + "</" + r.tag + ">"
		}
		markup.WriteString(content)
	}
	return markup.String()
}

// add writes the glyphs of a row. A space between two styles belongs to neither of them.
func (p *paragraph) add(r row) {
	space := false
	started := false
	for _, g := range r.glyphs {
		if isBlank(g) {
			space = started
			continue
		}
		started = true
		tag := p.tagOf(g, r)
		if space {
			p.addSpace(tag)
			space = false
		}
		if g.picture != nil {
			p.runs = append(p.runs, run{tag: tag, picture: g.picture.inlineHTML(r.size)})
			continue
		}
		p.write(run{tag: tag, text: withoutControls(g.text), note: g.note})
	}
}

func (p *paragraph) addSpace(next string) {
	if last := len(p.runs) - 1; last >= 0 && p.runs[last].tag == next && p.runs[last].note == "" {
		p.write(run{tag: next, text: " "})
		return
	}
	p.write(run{text: " "})
}

func (p *paragraph) write(next run) {
	last := len(p.runs) - 1
	if last >= 0 && p.runs[last].tag == next.tag && p.runs[last].note == next.note && p.runs[last].picture == "" {
		p.runs[last].text += next.text
		return
	}
	p.runs = append(p.runs, next)
}

// withoutControls keeps the text equal to what a browser reads from the HTML.
func withoutControls(text string) string {
	if text == hyphen {
		return text
	}
	return strings.Map(func(r rune) rune {
		if r < ' ' || r >= 0x7F && r < 0xA0 {
			return -1
		}
		return r
	}, text)
}

func (p *paragraph) tagOf(g glyph, r row) string {
	switch script := scriptOf(g, r); {
	case script != "":
		return script
	case g.font.fixed:
		return "code"
	case g.font.bold && !r.isBold():
		return "strong"
	case g.italic || g.font.math:
		return "em"
	}
	return ""
}

func scriptOf(g glyph, r row) string {
	if g.size > 0.85*r.size {
		return ""
	}
	switch shift := r.baseline - g.baseline; {
	case shift > 0.15*r.size:
		return "sup"
	case shift < -0.08*r.size:
		return "sub"
	}
	return ""
}

// PDFium leaves the last hyphen of a page as it is.
var splitWord = regexp.MustCompile(`([\pL-]*\pL)[\x02‐-]$`)

// joinLine removes the hyphen of a split word. It keeps the hyphen when the word seems to have one of its own.
func (p *paragraph) joinLine(next row) {
	last := len(p.runs) - 1
	if last < 0 {
		return
	}
	match := splitWord.FindStringSubmatch(p.runs[last].text)
	if match == nil {
		p.addSpace(p.tagOfFirst(next))
		return
	}
	text := strings.TrimRight(p.runs[last].text, hyphen+"‐-")
	if rest := strings.Fields(next.text + " "); len(rest) == 0 || !p.book.isOneWord(match[1], rest[0]) {
		text += "-"
	}
	p.runs[last].text = text
}

func (p *paragraph) tagOfFirst(r row) string {
	for _, g := range r.glyphs {
		if !isBlank(g) {
			return p.tagOf(g, r)
		}
	}
	return ""
}

// isOneWord uses the words of the book. Two halves that are both common words, such as "stored-program", keep their hyphen.
func (s *survey) isOneWord(first, rest string) bool {
	joined := s.words[bareWord(first+rest)]
	hyphenated := s.words[bareWord(first+"-"+rest)]
	if joined == 0 && hyphenated == 0 {
		return len(first) < 3 || s.words[bareWord(first)] < 3 || s.words[bareWord(rest)] < 3
	}
	return joined >= hyphenated
}

func (s *survey) finishText(d draft) book.Block {
	p := s.newParagraph(d.rows)
	block := book.Block{Kind: d.kind, Text: p.text(), PageStarts: p.starts, NoteKey: d.note}
	switch {
	case d.kind == book.Heading:
		p.plain = true
		block.HTML = wrap(d.tag, p.html())
	default:
		block.HTML = d.before() + p.html() + d.after()
	}
	return block
}

func wrap(tag, content string) string { return "<" + tag + ">" + content + "</" + tag + ">" }
