package epub

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// imageStore copies images out of the archive under generated names.
type imageStore struct {
	archive *archive
	dir     string
	// names maps an archive path to the stored name. The name is empty for a rejected image.
	names map[string]string
	count int
}

func newImageStore(a *archive, dir string) *imageStore {
	return &imageStore{archive: a, dir: dir, names: map[string]string{}}
}

// add stores the image at an archive path. It returns an empty name for an image that is missing, unknown or unsafe.
func (s *imageStore) add(path string) (string, error) {
	if name, ok := s.names[path]; ok {
		return name, nil
	}
	image, err := s.archive.read(path, s.archive.limits.ImageBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	name, err := s.save(image)
	if err != nil {
		return "", err
	}
	s.names[path] = name
	return name, nil
}

func (s *imageStore) save(image []byte) (string, error) {
	extension := imageExtension(image)
	if extension == "" {
		return "", nil
	}
	s.count++
	name := fmt.Sprintf("%04d%s", s.count, extension)
	if err := os.WriteFile(filepath.Join(s.dir, name), image, 0o600); err != nil {
		return "", fmt.Errorf("store image: %w", err)
	}
	return name, nil
}

var extensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// imageExtension looks at the content, because names and media types in a book can be wrong.
func imageExtension(image []byte) string {
	if extension := extensions[http.DetectContentType(image)]; extension != "" {
		return extension
	}
	if isSafeSVG(image) {
		return ".svg"
	}
	return ""
}

// isSafeSVG accepts only well-formed SVG without script, events, embedded HTML or links out of the file.
func isSafeSVG(image []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(image))
	isRoot := true
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return !isRoot
		}
		if err != nil {
			return false
		}
		if start, ok := token.(xml.StartElement); ok && isRoot {
			if start.Name.Local != "svg" {
				return false
			}
			isRoot = false
		}
		if !isSafeSVGToken(token) {
			return false
		}
	}
}

// A style sheet can load files with @import or url(). A backslash can hide both.
var unsafeCSS = regexp.MustCompile(`(?i)@import|\\|url\(\s*["']?\s*[^#"'\s]`)

func isSafeSVGToken(token xml.Token) bool {
	switch token := token.(type) {
	case xml.StartElement:
		return isSafeSVGElement(token)
	case xml.CharData:
		return !unsafeCSS.Match(token)
	case xml.ProcInst:
		return token.Target == "xml"
	case xml.Directive:
		// An internal subset can define entities.
		return !bytes.Contains(token, []byte("["))
	}
	return true
}

func isSafeSVGElement(element xml.StartElement) bool {
	switch strings.ToLower(element.Name.Local) {
	case "script", "foreignobject", "iframe", "object", "embed", "handler", "listener":
		return false
	}
	for _, attribute := range element.Attr {
		if !isSafeSVGAttribute(attribute) {
			return false
		}
	}
	return true
}

func isSafeSVGAttribute(attribute xml.Attr) bool {
	name := strings.ToLower(attribute.Name.Local)
	value := strings.ToLower(strings.TrimSpace(attribute.Value))
	switch {
	case strings.HasPrefix(name, "on"):
		return false
	case name == "href" || name == "src":
		return strings.HasPrefix(value, "#") || strings.HasPrefix(value, "data:image/")
	}
	return !unsafeCSS.MatchString(value) && !strings.Contains(value, "javascript:")
}
