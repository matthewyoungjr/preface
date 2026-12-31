package epub

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/matthewyoungjr/preface/internal/importer"
)

type packageFile struct {
	// path is the place of the package file in the archive. Links in it are relative to it.
	path      string
	Titles    []string       `xml:"metadata>title"`
	Creators  []creator      `xml:"metadata>creator"`
	Languages []string       `xml:"metadata>language"`
	Subjects  []string       `xml:"metadata>subject"`
	Metas     []meta         `xml:"metadata>meta"`
	Manifest  []manifestItem `xml:"manifest>item"`
	Spine     spine          `xml:"spine"`
}

type creator struct {
	ID   string `xml:"id,attr"`
	Role string `xml:"role,attr"`
	Name string `xml:",chardata"`
}

type meta struct {
	Name     string `xml:"name,attr"`
	Content  string `xml:"content,attr"`
	Refines  string `xml:"refines,attr"`
	Property string `xml:"property,attr"`
	Value    string `xml:",chardata"`
}

type manifestItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

type spine struct {
	NCX   string `xml:"toc,attr"`
	Items []struct {
		IDRef string `xml:"idref,attr"`
	} `xml:"itemref"`
}

func readPackage(a *archive) (packageFile, error) {
	var container struct {
		Roots []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := a.readXML("META-INF/container.xml", &container); err != nil {
		return packageFile{}, err
	}
	if len(container.Roots) == 0 {
		return packageFile{}, fmt.Errorf("%w: no package file", importer.ErrDamaged)
	}
	p := packageFile{path: path.Clean(container.Roots[0].Path)}
	return p, a.readXML(p.path, &p)
}

func (p packageFile) title() string {
	return firstText(p.Titles)
}

func (p packageFile) language() string {
	return firstText(p.Languages)
}

func (p packageFile) subjects() []string {
	var subjects []string
	for _, subject := range p.Subjects {
		if text := singleLine(subject); text != "" {
			subjects = append(subjects, text)
		}
	}
	return subjects
}

func firstText(values []string) string {
	for _, value := range values {
		if text := singleLine(value); text != "" {
			return text
		}
	}
	return ""
}

func (p packageFile) author() string {
	var names []string
	for _, c := range p.Creators {
		role := p.role(c)
		name := singleLine(c.Name)
		if name != "" && (role == "" || role == "aut") {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

// role reads the EPUB 2 attribute or the EPUB 3 meta element.
func (p packageFile) role(c creator) string {
	if c.Role != "" || c.ID == "" {
		return c.Role
	}
	for _, m := range p.Metas {
		if m.Property == "role" && m.Refines == "#"+c.ID {
			return strings.TrimSpace(m.Value)
		}
	}
	return ""
}

func (p packageFile) item(id string) (manifestItem, bool) {
	i := slices.IndexFunc(p.Manifest, func(item manifestItem) bool { return item.ID == id })
	if id == "" || i < 0 {
		return manifestItem{}, false
	}
	return p.Manifest[i], true
}

func (p packageFile) itemWithProperty(property string) (manifestItem, bool) {
	i := slices.IndexFunc(p.Manifest, func(item manifestItem) bool {
		return slices.Contains(strings.Fields(item.Properties), property)
	})
	if i < 0 {
		return manifestItem{}, false
	}
	return p.Manifest[i], true
}

// cover returns the cover image item, from the EPUB 3 property or the EPUB 2 meta element.
func (p packageFile) cover() (manifestItem, bool) {
	if item, ok := p.itemWithProperty("cover-image"); ok {
		return item, true
	}
	for _, m := range p.Metas {
		if m.Name == "cover" {
			return p.item(m.Content)
		}
	}
	return manifestItem{}, false
}

type spinePage struct {
	path    string
	isImage bool
}

// spinePages returns the reading order.
func (p packageFile) spinePages() []spinePage {
	var pages []spinePage
	for _, ref := range p.Spine.Items {
		item, ok := p.item(ref.IDRef)
		if !ok {
			continue
		}
		if file, ok := resolve(p.path, item.Href); ok {
			pages = append(pages, spinePage{path: file.path, isImage: strings.HasPrefix(item.MediaType, "image/")})
		}
	}
	return pages
}

// target is a place in the archive that a link points to.
type target struct {
	path     string
	fragment string
}

// resolve turns a link in the file at base into a target. It refuses links that leave the book.
func resolve(base, href string) (target, bool) {
	link, err := url.Parse(strings.TrimSpace(href))
	if err != nil || link.Scheme != "" || link.Host != "" || link.Opaque != "" {
		return target{}, false
	}
	if link.Path == "" {
		return target{path: base, fragment: link.Fragment}, true
	}
	return target{path: path.Join(path.Dir(base), link.Path), fragment: link.Fragment}, true
}

// checkProtection reports copy protection. Fonts can be obfuscated without being protected.
func checkProtection(a *archive) error {
	var encryption struct {
		Items []struct {
			Method struct {
				Algorithm string `xml:"Algorithm,attr"`
			} `xml:"EncryptionMethod"`
		} `xml:"EncryptedData"`
	}
	err := a.readXML("META-INF/encryption.xml", &encryption)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	fontObfuscation := []string{"http://www.idpf.org/2008/embedding", "http://ns.adobe.com/pdf/enc#RC"}
	for _, item := range encryption.Items {
		if !slices.Contains(fontObfuscation, item.Method.Algorithm) {
			return fmt.Errorf("%w: method %q", importer.ErrProtected, item.Method.Algorithm)
		}
	}
	return nil
}

func (a *archive) readXML(name string, into any) error {
	content, err := a.read(name, a.limits.HTMLBytes)
	if err != nil {
		return err
	}
	decoder := xml.NewDecoder(strings.NewReader(decodeText(content)))
	decoder.Strict = false
	decoder.Entity = xml.HTMLEntity
	// The text is UTF-8 by now, whatever the file declares.
	decoder.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) { return input, nil }
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%w: parse %q: %w", importer.ErrDamaged, name, err)
	}
	return nil
}

// decodeText handles UTF-8 and UTF-16, the two encodings that EPUB allows.
func decodeText(encoded []byte) string {
	switch {
	case bytes.HasPrefix(encoded, []byte{0xFE, 0xFF}):
		return decodeUTF16(encoded[2:], binary.BigEndian)
	case bytes.HasPrefix(encoded, []byte{0xFF, 0xFE}):
		return decodeUTF16(encoded[2:], binary.LittleEndian)
	}
	encoded = bytes.TrimPrefix(encoded, []byte{0xEF, 0xBB, 0xBF})
	return strings.ToValidUTF8(string(encoded), "\uFFFD")
}

func decodeUTF16(encoded []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(encoded)/2)
	for i := range units {
		units[i] = order.Uint16(encoded[2*i:])
	}
	return string(utf16.Decode(units))
}

func singleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
