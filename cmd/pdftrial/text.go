package main

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// paragraph joins rows into clean HTML and matching plain text.
type paragraph struct {
	style   style
	html    strings.Builder
	text    strings.Builder
	hyphens int
}

func (p *paragraph) add(r row) {
	if p.text.Len() > 0 {
		p.joinLine(r)
	}
	tag := ""
	setTag := func(next string) {
		if next == tag {
			return
		}
		if tag != "" {
			p.html.WriteString("</" + tag + ">")
		}
		if next != "" {
			p.html.WriteString("<" + next + ">")
		}
		tag = next
	}
	for _, g := range trimBlank(r.glyphs) {
		if !isBlank(g) {
			setTag(p.tagOf(g, r))
		}
		p.write(g.text)
	}
	setTag("")
}

func trimBlank(glyphs []glyph) []glyph {
	for len(glyphs) > 0 && isBlank(glyphs[0]) {
		glyphs = glyphs[1:]
	}
	for len(glyphs) > 0 && isBlank(glyphs[len(glyphs)-1]) {
		glyphs = glyphs[:len(glyphs)-1]
	}
	return glyphs
}

func (p *paragraph) write(text string) {
	p.html.WriteString(html.EscapeString(text))
	p.text.WriteString(text)
}

func (p *paragraph) tagOf(g glyph, r row) string {
	switch script := scriptOf(g, r); {
	case script != "":
		return script
	case g.fixed:
		return "code"
	case g.bold && !r.isBold():
		return "strong"
	case g.italic || p.style.mathFonts[g.font]:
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

var lastWord = regexp.MustCompile(`([\pL-]+)[\x02‐]$`)

// joinLine removes the hyphen of a split word. It keeps the hyphen when the book also writes the word with one.
func (p *paragraph) joinLine(r row) {
	text := p.text.String()
	match := lastWord.FindStringSubmatch(text)
	if match == nil {
		p.write(" ")
		return
	}
	rest := strings.Fields(r.plain() + " ")
	hyphen := "-"
	if len(rest) > 0 && p.style.isOneWord(match[1], rest[0]) {
		hyphen = ""
		p.hyphens++
	}
	markup := p.html.String()
	p.text.Reset()
	p.text.WriteString(strings.TrimRight(text, "\x02‐") + hyphen)
	p.html.Reset()
	at := strings.LastIndexAny(markup, "\x02‐")
	_, size := utf8.DecodeRuneInString(markup[at:])
	p.html.WriteString(markup[:at] + hyphen + markup[at+size:])
}

func (s style) isOneWord(first, rest string) bool {
	joined := s.words[bareWord(first+rest)]
	hyphenated := s.words[bareWord(first+"-"+rest)]
	return joined >= hyphenated
}

// plainWithScripts writes x with a small 1 as x_1, because a listing has no markup.
func plainWithScripts(r row) string {
	var text strings.Builder
	previous := ""
	for _, g := range r.glyphs {
		script := ""
		if !isBlank(g) {
			script = scriptOf(g, r)
		}
		if script != previous && script != "" {
			text.WriteString(map[string]string{"sub": "_", "sup": "^"}[script])
		}
		previous = script
		text.WriteString(strings.ReplaceAll(g.text, "\x02", "-"))
	}
	return strings.Join(strings.Fields(text.String()), " ")
}
