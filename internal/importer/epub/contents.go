package epub

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/matthewyoungjr/preface/internal/book"
)

// link is one entry of the book's own table of contents.
type link struct {
	title  string
	depth  int
	target target
	// hasTarget is false for a heading that only groups other entries.
	hasTarget bool
}

// readContents returns the navigation document, or the NCX when there is none.
func readContents(a *archive, p packageFile) ([]link, error) {
	links, err := readNavigation(a, p)
	if err != nil || len(links) > 0 {
		return links, err
	}
	return readNCX(a, p)
}

func readNavigation(a *archive, p packageFile) ([]link, error) {
	item, ok := p.itemWithProperty("nav")
	if !ok {
		return nil, nil
	}
	file, ok := resolve(p.path, item.Href)
	if !ok || a.files[file.path] == nil {
		return nil, nil
	}
	body, err := a.readHTML(file.path)
	if err != nil {
		return nil, err
	}
	for node := range body.Descendants() {
		if node.DataAtom == atom.Nav && hasRole(node, "toc") {
			return listLinks(node, file.path, 0), nil
		}
	}
	return nil, nil
}

// listLinks reads nested lists. Each item holds a link or a label, then an optional list.
func listLinks(parent *html.Node, base string, depth int) []link {
	var links []link
	for child := range parent.ChildNodes() {
		switch child.DataAtom {
		case atom.Li:
			links = append(links, itemLinks(child, base, depth)...)
		case atom.Ol, atom.Ul:
			links = append(links, listLinks(child, base, depth)...)
		}
	}
	return links
}

func itemLinks(item *html.Node, base string, depth int) []link {
	entry := link{depth: depth}
	var nested []link
	for child := range item.ChildNodes() {
		switch {
		case child.DataAtom == atom.Ol || child.DataAtom == atom.Ul:
			nested = append(nested, listLinks(child, base, depth+1)...)
		case entry.title == "":
			entry.title = singleLine(textContent(child))
			entry.target, entry.hasTarget = firstHref(child, base)
		}
	}
	return append([]link{entry}, nested...)
}

func firstHref(node *html.Node, base string) (target, bool) {
	if href, ok := attribute(node, "href"); ok {
		return resolve(base, href)
	}
	for child := range node.Descendants() {
		if href, ok := attribute(child, "href"); ok {
			return resolve(base, href)
		}
	}
	return target{}, false
}

type navPoint struct {
	Label   string `xml:"navLabel>text"`
	Content struct {
		Src string `xml:"src,attr"`
	} `xml:"content"`
	Children []navPoint `xml:"navPoint"`
}

const ncxMediaType = "application/x-dtbncx+xml"

func readNCX(a *archive, p packageFile) ([]link, error) {
	item, ok := p.item(p.Spine.NCX)
	if !ok {
		i := slices.IndexFunc(p.Manifest, func(m manifestItem) bool { return m.MediaType == ncxMediaType })
		if i < 0 {
			return nil, nil
		}
		item = p.Manifest[i]
	}
	file, ok := resolve(p.path, item.Href)
	if !ok || a.files[file.path] == nil {
		return nil, nil
	}
	var ncx struct {
		Points []navPoint `xml:"navMap>navPoint"`
	}
	if err := a.readXML(file.path, &ncx); err != nil {
		return nil, err
	}
	return pointLinks(ncx.Points, file.path, 0), nil
}

func pointLinks(points []navPoint, base string, depth int) []link {
	var links []link
	for _, point := range points {
		entry := link{title: singleLine(point.Label), depth: depth}
		entry.target, entry.hasTarget = resolve(base, point.Content.Src)
		links = append(links, entry)
		links = append(links, pointLinks(point.Children, base, depth+1)...)
	}
	return links
}

// contentsFromLinks keeps the entries that lead somewhere. An entry without a target takes the place of the next one.
func contentsFromLinks(links []link, places placeIndex) []book.ContentsEntry {
	var entries []book.ContentsEntry
	next, hasNext := place{}, false
	for _, l := range slices.Backward(links) {
		at, ok := places.findOrFileStart(l)
		if !ok {
			at, ok = next, hasNext && !l.hasTarget
		}
		if !ok || l.title == "" {
			continue
		}
		next, hasNext = at, true
		entries = append(entries, book.ContentsEntry{Title: l.title, Depth: l.depth, Section: at.section, Block: at.block})
	}
	slices.Reverse(entries)
	return entries
}

// contentsFromHeadings is for a book without a table of contents.
func contentsFromHeadings(sections []book.Section) []book.ContentsEntry {
	var entries []book.ContentsEntry
	var parents []int
	for s, section := range sections {
		for b, block := range section.Blocks {
			title := singleLine(block.Text)
			if block.Kind != book.Heading || title == "" {
				continue
			}
			level := headingLevel(block.HTML)
			for len(parents) > 0 && parents[len(parents)-1] >= level {
				parents = parents[:len(parents)-1]
			}
			entries = append(entries, book.ContentsEntry{Title: title, Depth: len(parents), Section: s, Block: b})
			parents = append(parents, level)
		}
	}
	return entries
}

// headingLevel reads the digit in "<h2>". Clean heading blocks always start with their tag.
func headingLevel(clean string) int {
	return int(strings.TrimPrefix(clean, "<h")[0] - '0')
}

// nameSections gives each section the first contents entry that points to it, or else its first heading.
func nameSections(sections []book.Section, contents []book.ContentsEntry) {
	for _, entry := range contents {
		if sections[entry.Section].Title == "" {
			sections[entry.Section].Title = entry.Title
		}
	}
	for i := range sections {
		if sections[i].Title == "" {
			sections[i].Title = firstHeading(sections[i])
		}
	}
}

func firstHeading(section book.Section) string {
	for _, block := range section.Blocks {
		if block.Kind == book.Heading {
			return singleLine(block.Text)
		}
	}
	return ""
}
