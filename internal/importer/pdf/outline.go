package pdf

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
)

// A damaged outline can point back to itself, so both limits are needed.
const (
	maxOutlineItems = 20_000
	maxOutlineDepth = 10
)

// outlineEntry is one line of the contents in the file. Pages start at 1.
type outlineEntry struct {
	title string
	depth int
	page  int
}

type outlineReader struct {
	file      *File
	pageCount int
	seen      int
	entries   []outlineEntry
}

func (f *File) readOutline(pageCount int) ([]outlineEntry, error) {
	r := &outlineReader{file: f, pageCount: pageCount}
	if err := r.addChildren(nil, 0); err != nil {
		return nil, fmt.Errorf("read contents: %w", err)
	}
	return r.entries, nil
}

func (r *outlineReader) addChildren(parent *references.FPDF_BOOKMARK, depth int) error {
	if depth == maxOutlineDepth {
		return nil
	}
	first, err := r.file.pdfium.FPDFBookmark_GetFirstChild(&requests.FPDFBookmark_GetFirstChild{Document: r.file.document, Bookmark: parent})
	if err != nil {
		return err
	}
	for item := first.Bookmark; item != nil && r.seen < maxOutlineItems; {
		r.seen++
		if err := r.add(*item, depth); err != nil {
			return err
		}
		if err := r.addChildren(item, depth+1); err != nil {
			return err
		}
		next, err := r.file.pdfium.FPDFBookmark_GetNextSibling(&requests.FPDFBookmark_GetNextSibling{Document: r.file.document, Bookmark: *item})
		if err != nil {
			return err
		}
		item = next.Bookmark
	}
	return nil
}

// add leaves out an item that has no title or leads to no page.
func (r *outlineReader) add(item references.FPDF_BOOKMARK, depth int) error {
	page, err := r.pageOf(item)
	if err != nil || page < 1 || page > r.pageCount {
		return err
	}
	name, err := r.file.pdfium.FPDFBookmark_GetTitle(&requests.FPDFBookmark_GetTitle{Bookmark: item})
	if err != nil {
		// PDFium reports a missing title as an error.
		return nil
	}
	if title := cleanLine(name.Title); title != "" {
		r.entries = append(r.entries, outlineEntry{title: title, depth: depth, page: page})
	}
	return nil
}

// pageOf returns 0 for an item without a page.
func (r *outlineReader) pageOf(item references.FPDF_BOOKMARK) (int, error) {
	target, err := r.file.pdfium.FPDFBookmark_GetDest(&requests.FPDFBookmark_GetDest{Document: r.file.document, Bookmark: item})
	if err != nil || target.Dest == nil {
		return 0, err
	}
	found, err := r.file.pdfium.FPDFDest_GetDestPageIndex(&requests.FPDFDest_GetDestPageIndex{Document: r.file.document, Dest: *target.Dest})
	if err != nil {
		// The target is not a page of this file.
		return 0, nil
	}
	return found.Index + 1, nil
}

// cleanLine removes line breaks and control characters.
func cleanLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
