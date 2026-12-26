package epub

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"bookreader/internal/book"
)

// splitter divides one page into blocks.
type splitter struct {
	blocks []book.Block
	// ids maps an element id to the block that shows it.
	ids map[string]int
	// waiting holds the ids of opened containers. They belong to the next block.
	waiting []string
	// wrappers are the lists and quotes around the current element.
	wrappers []*wrapper
	// hasBlocks marks elements with block-level content.
	hasBlocks map[*html.Node]bool
	// mustSplit marks elements with content that needs a block of its own, such as code in a list.
	mustSplit map[*html.Node]bool
	// noteCount runs through the whole book, so that keys are unique in it.
	noteCount *int
}

// wrapper repeats a list or quote around each block that it is split into.
type wrapper struct {
	open, openAgain, close string
	used                   bool
}

func splitBlocks(body *html.Node, noteCount *int) (*splitter, error) {
	s := &splitter{
		ids:       map[string]int{},
		hasBlocks: map[*html.Node]bool{},
		mustSplit: map[*html.Node]bool{},
		noteCount: noteCount,
	}
	for node := range body.Descendants() {
		if isBlockLevel(node) {
			markAncestors(s.hasBlocks, node)
		}
		if needsOwnBlock(node) {
			markAncestors(s.mustSplit, node)
		}
	}
	if err := s.container(body); err != nil {
		return nil, err
	}
	s.claimIDs(len(s.blocks) - 1)
	return s, nil
}

func markAncestors(marks map[*html.Node]bool, node *html.Node) {
	for parent := node.Parent; parent != nil && !marks[parent]; parent = parent.Parent {
		marks[parent] = true
	}
}

func needsOwnBlock(node *html.Node) bool {
	switch node.DataAtom {
	case atom.Pre, atom.Table, atom.Figure:
		return true
	}
	return isNote(node)
}

// container splits the children of an element. Inline children in a row become one paragraph.
func (s *splitter) container(parent *html.Node) error {
	s.waiting = append(s.waiting, ownIDs(parent)...)
	var inline []*html.Node
	var next *html.Node
	for child := parent.FirstChild; child != nil; child = next {
		next = child.NextSibling
		if !isBlockLevel(child) && !s.hasBlocks[child] {
			inline = append(inline, child)
			continue
		}
		if err := s.paragraph(inline); err != nil {
			return err
		}
		inline = nil
		if err := s.element(child); err != nil {
			return err
		}
	}
	return s.paragraph(inline)
}

func (s *splitter) element(node *html.Node) error {
	if isNote(node) {
		return s.note(node)
	}
	switch node.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return s.heading(node)
	case atom.Pre:
		return s.code(node)
	case atom.Table:
		return s.add(book.Block{Kind: book.Table}, node)
	case atom.Hr:
		return s.add(book.Block{Kind: book.Text}, node)
	case atom.Figure:
		return s.figure(node)
	case atom.Ul, atom.Ol, atom.Dl:
		return s.list(node)
	case atom.Blockquote:
		return s.quote(node)
	}
	return s.container(node)
}

func (s *splitter) paragraph(inline []*html.Node) error {
	paragraph := newElement(atom.P)
	for _, node := range inline {
		node.Parent.RemoveChild(node)
		paragraph.AppendChild(node)
	}
	if isOnlyImages(paragraph) {
		return s.images(paragraph)
	}
	return s.add(book.Block{Kind: book.Text}, paragraph)
}

func (s *splitter) heading(node *html.Node) error {
	if isOnlyImages(node) {
		return s.images(node)
	}
	return s.add(book.Block{Kind: book.Heading}, node)
}

func isOnlyImages(node *html.Node) bool {
	return contains(node, atom.Img) && strings.TrimSpace(textContent(node)) == ""
}

func (s *splitter) images(parent *html.Node) error {
	s.waiting = append(s.waiting, ownIDs(parent)...)
	for node := range parent.Descendants() {
		if node.DataAtom != atom.Img {
			s.waiting = append(s.waiting, ownIDs(node)...)
			continue
		}
		if err := s.add(book.Block{Kind: book.Image}, node); err != nil {
			return err
		}
	}
	return nil
}

func (s *splitter) figure(node *html.Node) error {
	if s.mustSplit[node] || !contains(node, atom.Img) {
		return s.container(node)
	}
	return s.add(book.Block{Kind: book.Image}, node)
}

func (s *splitter) note(node *html.Node) error {
	*s.noteCount++
	key := "n" + strconv.Itoa(*s.noteCount)
	rename(node, atom.Div)
	return s.add(book.Block{Kind: book.Note, NoteKey: key}, node)
}

func (s *splitter) quote(node *html.Node) error {
	if !s.mustSplit[node] {
		return s.add(book.Block{Kind: book.Text}, node)
	}
	return s.inside(&wrapper{open: "<blockquote>", openAgain: "<blockquote>", close: "</blockquote>"}, node)
}

func (s *splitter) list(node *html.Node) error {
	if !s.mustSplit[node] {
		return s.add(book.Block{Kind: book.Text}, node)
	}
	s.waiting = append(s.waiting, ownIDs(node)...)
	start, _ := attribute(node, "start")
	number, err := strconv.Atoi(start)
	if err != nil {
		number = 1
	}
	var next *html.Node
	for child := node.FirstChild; child != nil; child = next {
		next = child.NextSibling
		if err := s.listItem(node, child, number); err != nil {
			return err
		}
		if child.DataAtom == atom.Li {
			number++
		}
	}
	return nil
}

func (s *splitter) listItem(list, item *html.Node, number int) error {
	switch {
	case item.Type == html.TextNode:
		return s.paragraph([]*html.Node{item})
	case isNote(item):
		return s.note(item)
	}
	return s.inside(itemWrapper(list, item, number), item)
}

func itemWrapper(list, item *html.Node, number int) *wrapper {
	switch list.DataAtom {
	case atom.Dl:
		tag := "dd"
		if item.DataAtom == atom.Dt {
			tag = "dt"
		}
		open := "<dl><" + tag + ">"
		return &wrapper{open: open, openAgain: open, close: "</" + tag + "></dl>"}
	case atom.Ol:
		open := fmt.Sprintf(`<ol start="%d"><li>`, number)
		return &wrapper{open: open, openAgain: `<ol><li class="continued">`, close: "</li></ol>"}
	}
	return &wrapper{open: "<ul><li>", openAgain: `<ul><li class="continued">`, close: "</li></ul>"}
}

func (s *splitter) inside(w *wrapper, node *html.Node) error {
	s.wrappers = append(s.wrappers, w)
	defer func() { s.wrappers = s.wrappers[:len(s.wrappers)-1] }()
	return s.container(node)
}

func (s *splitter) wrap(content string) string {
	var open, close string
	for _, w := range s.wrappers {
		if w.used {
			open += w.openAgain
		} else {
			open += w.open
		}
		close = w.close + close
	}
	return open + content + close
}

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

// add stores an element as one block, inside the current lists and quotes.
func (s *splitter) add(block book.Block, node *html.Node) error {
	ids := allIDs(node)
	normalizeSpace(node)
	useKnownContainers(node)
	content, err := render(node)
	if err != nil {
		return err
	}
	return s.store(block, s.wrap(content), ids)
}

func (s *splitter) store(block book.Block, content string, ids []string) error {
	s.waiting = append(s.waiting, ids...)
	block.HTML = policy.Sanitize(content)
	text, err := visibleText(block.HTML)
	if err != nil {
		return err
	}
	block.Text = text
	if isEmpty(block) {
		return nil
	}
	s.blocks = append(s.blocks, block)
	s.claimIDs(len(s.blocks) - 1)
	if block.Kind != book.Code {
		for _, w := range s.wrappers {
			w.used = true
		}
	}
	return nil
}

func isEmpty(block book.Block) bool {
	return strings.TrimSpace(block.Text) == "" &&
		!strings.Contains(block.HTML, "<img") &&
		!strings.Contains(block.HTML, "<hr")
}

// claimIDs gives the waiting ids to a block. A page without blocks has nothing to point to.
func (s *splitter) claimIDs(block int) {
	if block < 0 {
		return
	}
	for _, id := range s.waiting {
		if _, taken := s.ids[id]; !taken {
			s.ids[id] = block
		}
	}
	s.waiting = nil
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
