package epub

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/matthewyoungjr/preface/internal/importer"
)

var selfClosing = regexp.MustCompile(`<([A-Za-z][\w:.-]*)((?:[^<>"']|"[^"]*"|'[^']*')*)/>`)

var voidElements = []string{
	"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr",
}

// expandSelfClosing rewrites <a id="x"/> as <a id="x"></a>.
// EPUB allows the short form, but an HTML parser reads it as an open tag and swallows what follows.
func expandSelfClosing(text string) string {
	return selfClosing.ReplaceAllStringFunc(text, func(tag string) string {
		parts := selfClosing.FindStringSubmatch(tag)
		if slices.Contains(voidElements, strings.ToLower(parts[1])) {
			return tag
		}
		return "<" + parts[1] + parts[2] + "></" + parts[1] + ">"
	})
}

// readHTML returns the body element of a page.
func (a *archive) readHTML(name string) (*html.Node, error) {
	page, err := a.read(name, a.limits.HTMLBytes)
	if err != nil {
		return nil, err
	}
	document, err := html.Parse(strings.NewReader(expandSelfClosing(decodeText(page))))
	if err != nil {
		return nil, fmt.Errorf("%w: parse %q: %w", importer.ErrDamaged, name, err)
	}
	for node := range document.Descendants() {
		if node.DataAtom == atom.Body {
			return node, nil
		}
	}
	return newElement(atom.Body), nil
}

func newElement(tag atom.Atom, attributes ...html.Attribute) *html.Node {
	return &html.Node{Type: html.ElementNode, DataAtom: tag, Data: tag.String(), Attr: attributes}
}

func newText(text string) *html.Node {
	return &html.Node{Type: html.TextNode, Data: text}
}

func rename(node *html.Node, tag atom.Atom) {
	node.DataAtom, node.Data = tag, tag.String()
}

func moveChildren(to, from *html.Node) {
	for from.FirstChild != nil {
		child := from.FirstChild
		from.RemoveChild(child)
		to.AppendChild(child)
	}
}

func attribute(node *html.Node, key string) (string, bool) {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// hasRole checks the EPUB 3 type and its ARIA form, such as "footnote" and "doc-footnote".
func hasRole(node *html.Node, roles ...string) bool {
	types, _ := attribute(node, "epub:type")
	aria, _ := attribute(node, "role")
	for _, role := range roles {
		if slices.Contains(strings.Fields(types), role) || slices.Contains(strings.Fields(aria), "doc-"+role) {
			return true
		}
	}
	return false
}

func textContent(node *html.Node) string {
	if node.Type == html.TextNode {
		return node.Data
	}
	var text strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
		}
	}
	return text.String()
}

func contains(node *html.Node, tag atom.Atom) bool {
	for child := range node.Descendants() {
		if child.DataAtom == tag {
			return true
		}
	}
	return false
}

func isBlockLevel(node *html.Node) bool {
	switch node.DataAtom {
	case atom.Address, atom.Article, atom.Aside, atom.Blockquote, atom.Body, atom.Caption, atom.Center, atom.Dd,
		atom.Details, atom.Dir, atom.Div, atom.Dl, atom.Dt, atom.Fieldset, atom.Figcaption, atom.Figure, atom.Footer,
		atom.Form, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Header, atom.Hgroup, atom.Hr, atom.Li,
		atom.Main, atom.Menu, atom.Nav, atom.Ol, atom.P, atom.Pre, atom.Section, atom.Summary, atom.Table,
		atom.Tbody, atom.Td, atom.Tfoot, atom.Th, atom.Thead, atom.Tr, atom.Ul:
		return true
	}
	return false
}

func isNote(node *html.Node) bool {
	return isBlockLevel(node) && hasRole(node, "footnote", "endnote", "rearnote")
}

// useKnownContainers renames elements such as section, because the policy would join their text.
func useKnownContainers(root *html.Node) {
	for node := range root.Descendants() {
		switch node.DataAtom {
		case atom.Address, atom.Article, atom.Aside, atom.Center, atom.Details, atom.Footer, atom.Form,
			atom.Header, atom.Hgroup, atom.Main, atom.Nav, atom.Section, atom.Summary:
			rename(node, atom.Div)
		}
	}
}

func render(node *html.Node) (string, error) {
	var out bytes.Buffer
	if err := html.Render(&out, node); err != nil {
		return "", fmt.Errorf("render block: %w", err)
	}
	return out.String(), nil
}

// visibleText reads the clean HTML again, so that offsets match the text in the reader exactly.
func visibleText(clean string) (string, error) {
	nodes, err := html.ParseFragment(strings.NewReader(clean), newElement(atom.Body))
	if err != nil {
		return "", fmt.Errorf("parse block: %w", err)
	}
	var text strings.Builder
	for _, node := range nodes {
		text.WriteString(textContent(node))
	}
	return text.String(), nil
}

func ownIDs(node *html.Node) []string {
	var ids []string
	if id, ok := attribute(node, "id"); ok && id != "" {
		ids = append(ids, id)
	}
	if name, ok := attribute(node, "name"); ok && name != "" && node.DataAtom == atom.A {
		ids = append(ids, name)
	}
	return ids
}

func allIDs(node *html.Node) []string {
	ids := ownIDs(node)
	for child := range node.Descendants() {
		ids = append(ids, ownIDs(child)...)
	}
	return ids
}
