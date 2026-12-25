package epub

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// A non-breaking space is not in this set, so it stays.
const htmlSpace = " \t\n\r\f"

var spaceRun = regexp.MustCompile(`[ \t\n\r\f]+`)

// normalizeSpace collapses white space as a browser does, so the text matches what the reader sees.
// It puts a newline between lines and nested blocks, so their words do not join in the text.
func normalizeSpace(root *html.Node) {
	s := spacer{atSpace: true}
	s.visit(root)
	trimEnd(root)
}

type spacer struct {
	// atSpace is true when the text so far ends with white space.
	atSpace bool
}

func (s *spacer) visit(parent *html.Node) {
	var next *html.Node
	for child := parent.FirstChild; child != nil; child = next {
		next = child.NextSibling
		switch {
		case child.Type == html.TextNode:
			s.collapse(child)
		case child.DataAtom == atom.Br:
			s.atSpace = false
			s.newline(parent, next)
		case child.DataAtom == atom.Pre || child.DataAtom == atom.Img:
			s.atSpace = false
		case isBlockLevel(child):
			s.newline(parent, child)
			s.visit(child)
			s.newline(parent, next)
		default:
			s.visit(child)
		}
	}
}

func (s *spacer) collapse(node *html.Node) {
	text := spaceRun.ReplaceAllString(node.Data, " ")
	if s.atSpace {
		text = strings.TrimPrefix(text, " ")
	}
	if text == "" {
		node.Parent.RemoveChild(node)
		return
	}
	node.Data = text
	s.atSpace = strings.HasSuffix(text, " ")
}

func (s *spacer) newline(parent, before *html.Node) {
	if !s.atSpace {
		parent.InsertBefore(newText("\n"), before)
	}
	s.atSpace = true
}

func trimEnd(root *html.Node) {
	for {
		last := root
		for last.LastChild != nil {
			last = last.LastChild
		}
		if last.Type != html.TextNode || last.Parent.DataAtom == atom.Pre {
			return
		}
		last.Data = strings.TrimRight(last.Data, htmlSpace)
		if last.Data != "" {
			return
		}
		last.Parent.RemoveChild(last)
	}
}
