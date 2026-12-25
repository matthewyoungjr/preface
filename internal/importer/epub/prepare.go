package epub

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// prepare removes what a book may not contain, stores its images, and replaces links with tokens.
func (c *converter) prepare(parent *html.Node, base string) error {
	var next *html.Node
	for child := parent.FirstChild; child != nil; child = next {
		next = child.NextSibling
		if isDropped(child) {
			parent.RemoveChild(child)
			continue
		}
		if err := c.prepareNode(child, base); err != nil {
			return err
		}
	}
	return nil
}

func isDropped(node *html.Node) bool {
	switch node.DataAtom {
	case atom.Script, atom.Style, atom.Template, atom.Noscript, atom.Link, atom.Meta, atom.Title,
		atom.Iframe, atom.Object, atom.Embed, atom.Canvas, atom.Audio, atom.Video,
		atom.Input, atom.Button, atom.Select, atom.Textarea:
		return true
	case atom.Nav:
		_, hidden := attribute(node, "hidden")
		return hidden
	}
	return node.Type == html.CommentNode
}

func (c *converter) prepareNode(node *html.Node, base string) error {
	switch {
	case node.Data == "svg":
		return c.prepareSVG(node, base)
	case node.DataAtom == atom.Img:
		source, _ := attribute(node, "src")
		return c.prepareImage(node, base, source)
	case hasRole(node, "pagebreak"):
		// The element stays, because the contents can link to its id.
		moveChildren(newElement(atom.Span), node)
		return nil
	case node.DataAtom == atom.A:
		c.prepareLink(node, base)
	}
	return c.prepare(node, base)
}

func (c *converter) prepareImage(node *html.Node, base, source string) error {
	name := ""
	if file, ok := resolve(base, source); ok {
		stored, err := c.images.add(file.path)
		if err != nil {
			return err
		}
		name = stored
	}
	showImage(node, name)
	return nil
}

// prepareSVG handles a drawing in the page. Many books only use it to scale one image.
func (c *converter) prepareSVG(node *html.Node, base string) error {
	for child := range node.Descendants() {
		if child.Data == "image" {
			source, _ := attribute(child, "href")
			return c.prepareImage(node, base, source)
		}
	}
	var drawing bytes.Buffer
	if _, ok := attribute(node, "xmlns"); !ok {
		node.Attr = append(node.Attr, html.Attribute{Key: "xmlns", Val: "http://www.w3.org/2000/svg"})
	}
	if err := html.Render(&drawing, node); err != nil {
		return fmt.Errorf("render drawing: %w", err)
	}
	name, err := c.images.save(drawing.Bytes())
	if err != nil {
		return err
	}
	showImage(node, name)
	return nil
}

// showImage turns the node into an image. Without a stored image, only the alternative text stays.
func showImage(node *html.Node, name string) {
	alt, _ := attribute(node, "alt")
	id, _ := attribute(node, "id")
	moveChildren(newElement(atom.Span), node)
	node.Namespace = ""
	node.Attr = []html.Attribute{{Key: "id", Val: id}}
	if name == "" {
		rename(node, atom.Span)
		node.AppendChild(newText(alt))
		return
	}
	rename(node, atom.Img)
	node.Attr = append(node.Attr, html.Attribute{Key: "src", Val: "images/" + name}, html.Attribute{Key: "alt", Val: alt})
}

// prepareLink keeps web links. It replaces a link inside the book with a token,
// because its block is not known before the whole book is read.
func (c *converter) prepareLink(node *html.Node, base string) {
	kept := node.Attr[:0]
	for _, a := range node.Attr {
		switch a.Key {
		case "id", "name":
			kept = append(kept, a)
		case "href":
			if href := c.keptHref(base, a.Val); href != "" {
				kept = append(kept, html.Attribute{Key: "href", Val: href})
			}
		}
	}
	node.Attr = kept
}

// keptHref returns an empty string for a link that becomes plain text.
func (c *converter) keptHref(base, href string) string {
	if strings.TrimSpace(href) == "" {
		return ""
	}
	if address, ok := webAddress(href); ok {
		return address
	}
	link, ok := resolve(base, href)
	if !ok {
		return ""
	}
	c.links = append(c.links, link)
	return fmt.Sprintf("#link-%d", len(c.links)-1)
}

func webAddress(href string) (string, bool) {
	address, err := url.Parse(strings.TrimSpace(href))
	if err != nil || address.Host == "" {
		return "", false
	}
	return address.String(), address.Scheme == "http" || address.Scheme == "https"
}
