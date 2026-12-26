package highlight

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// lineMarker puts each line of a listing in an element of its own, so that CSS can number and wrap it.
type lineMarker struct {
	out strings.Builder
	// open holds the tags around the current text. They close and open again at the end of a line.
	open   []openTag
	inLine bool
}

type openTag struct{ name, tag string }

// markLines does not change the text. It returns the HTML as it is when it cannot read it.
func markLines(listing string) string {
	const start, end = "<pre><code>", "</code></pre>"
	if !strings.HasPrefix(listing, start) || !strings.HasSuffix(listing, end) {
		return listing
	}
	content := strings.TrimSuffix(strings.TrimPrefix(listing, start), end)
	var m lineMarker
	tokens := html.NewTokenizer(strings.NewReader(content))
	for kind := tokens.Next(); kind != html.ErrorToken; kind = tokens.Next() {
		m.add(kind, string(tokens.Raw()), tokens)
	}
	m.endLine()
	return start + m.out.String() + end
}

func (m *lineMarker) add(kind html.TokenType, raw string, tokens *html.Tokenizer) {
	name, _ := tokens.TagName()
	switch {
	case kind == html.TextToken:
		m.addText(raw)
	case kind == html.StartTagToken && !slices.Contains([]string{"br", "img"}, string(name)):
		m.startLine()
		m.open = append(m.open, openTag{name: string(name), tag: raw})
		m.out.WriteString(raw)
	case kind == html.EndTagToken && len(m.open) > 0:
		m.startLine()
		m.open = m.open[:len(m.open)-1]
		m.out.WriteString(raw)
	default:
		m.startLine()
		m.out.WriteString(raw)
	}
}

func (m *lineMarker) addText(text string) {
	for line := range strings.Lines(text) {
		m.startLine()
		m.out.WriteString(line)
		if strings.HasSuffix(line, "\n") {
			m.endLine()
		}
	}
}

func (m *lineMarker) startLine() {
	if m.inLine {
		return
	}
	m.inLine = true
	m.out.WriteString(`<span class="line">`)
	for _, tag := range m.open {
		m.out.WriteString(tag.tag)
	}
}

func (m *lineMarker) endLine() {
	if !m.inLine {
		return
	}
	m.inLine = false
	for _, tag := range slices.Backward(m.open) {
		m.out.WriteString("</" + tag.name + ">")
	}
	m.out.WriteString("</span>")
}
