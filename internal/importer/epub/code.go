package epub

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/matthewyoungjr/preface/internal/book"
)

func (s *splitter) code(node *html.Node) error {
	ids := allIDs(node)
	language := codeLanguage(node)
	code := newElement(atom.Code)
	moveChildren(code, listingRoot(node))
	for child := range code.Descendants() {
		switch {
		case child.Type == html.TextNode:
			// Compilers reject the non-breaking spaces that some books use in code.
			child.Data = strings.ReplaceAll(child.Data, "\u00a0", " ")
		case child.DataAtom == atom.Code:
			// The policy removes a span but keeps its content.
			rename(child, atom.Span)
		case child.DataAtom == atom.Br:
			child.Type, child.Data, child.DataAtom = html.TextNode, "\n", 0
		}
	}
	breakLines(code, true)
	pre := newElement(atom.Pre)
	pre.AppendChild(code)
	content, err := render(pre)
	if err != nil {
		return err
	}
	return s.store(book.Block{Kind: book.Code, Language: language}, content, ids)
}

// listingRoot is the code element when a listing holds nothing else.
// The white space around it belongs to the page, and would indent the first line.
func listingRoot(pre *html.Node) *html.Node {
	root := pre
	for child := range pre.ChildNodes() {
		switch {
		case child.Type == html.TextNode && strings.Trim(child.Data, htmlSpace) == "":
		case child.DataAtom == atom.Code && root == pre:
			root = child
		default:
			return pre
		}
	}
	return root
}

// breakLines puts each block element of a listing on its own line, as a browser does.
// The element becomes a span, because the line break replaces it. It returns true when the text ends at the start of a line.
func breakLines(parent *html.Node, atStart bool) bool {
	var next *html.Node
	for child := parent.FirstChild; child != nil; child = next {
		next = child.NextSibling
		isBlock := isBlockLevel(child)
		if isBlock && !atStart {
			parent.InsertBefore(newText("\n"), child)
			atStart = true
		}
		if child.Type == html.TextNode && child.Data != "" {
			atStart = strings.HasSuffix(child.Data, "\n")
		}
		atStart = breakLines(child, atStart)
		if !isBlock {
			continue
		}
		rename(child, atom.Span)
		if !atStart {
			parent.InsertBefore(newText("\n"), next)
			atStart = true
		}
	}
	return atStart
}

var languageName = regexp.MustCompile(`^[\w+#.-]+$`)

// codeLanguage reads class="language-go", or the data attributes that some publishers use.
func codeLanguage(pre *html.Node) string {
	nodes := []*html.Node{pre}
	for child := range pre.Descendants() {
		if child.DataAtom == atom.Code {
			nodes = append(nodes, child)
		}
	}
	for _, node := range nodes {
		language := strings.ToLower(declaredLanguage(node))
		if languageName.MatchString(language) {
			return language
		}
	}
	return ""
}

func declaredLanguage(node *html.Node) string {
	classes, _ := attribute(node, "class")
	for class := range strings.FieldsSeq(classes) {
		if language, ok := strings.CutPrefix(class, "language-"); ok {
			return language
		}
	}
	if language, ok := attribute(node, "data-code-language"); ok {
		return language
	}
	// "programlisting" says that this is code, not which language it is in.
	language, _ := attribute(node, "data-type")
	if language == "programlisting" {
		return ""
	}
	return language
}
