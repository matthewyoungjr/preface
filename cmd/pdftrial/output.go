package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/klippa-app/go-pdfium/responses"

	"bookreader/internal/book"
)

func flattenOutline(bookmarks []responses.GetBookmarksBookmark, depth int) []outlineEntry {
	var entries []outlineEntry
	for _, b := range bookmarks {
		if target := destination(b); target != nil {
			entries = append(entries, outlineEntry{title: b.Title, depth: depth, page: target.PageIndex + 1})
		}
		entries = append(entries, flattenOutline(b.Children, depth+1)...)
	}
	return entries
}

func destination(b responses.GetBookmarksBookmark) *responses.DestInfo {
	if b.DestInfo == nil && b.ActionInfo != nil {
		return b.ActionInfo.DestInfo
	}
	return b.DestInfo
}

func printReport(name string, pages []*page, r result, readTime, total time.Duration) {
	kinds, chars := map[string]int{}, 0
	repaired, broken := 0, 0
	for _, p := range pages {
		repaired += p.repaired
		for _, g := range p.glyphs {
			if g.broken && !isBlank(g) {
				broken++
			}
		}
	}
	for _, b := range r.blocks {
		kind := string(b.Kind)
		if b.origin != "" {
			kind = b.origin
		}
		kinds[kind]++
		chars += utf8.RuneCountInString(b.Text)
	}
	fmt.Printf("%s\n  pages %d (%d scans), read %s, total %s\n", name, len(pages), r.scans, readTime.Round(time.Millisecond), total.Round(time.Millisecond))
	fmt.Printf("  %d characters, symbols repaired %d, unknown %d, body %.1f pt, blocks %v\n", chars, repaired, broken, r.style.bodySize, kinds)
	fmt.Printf("  outline %d, found on the page %d, headers and numbers removed %d, joined over pages %d, words joined %d\n",
		len(r.outline), r.matched, r.furniture, r.joined, r.hyphens)
}

// countPrivate counts characters that the font maps to a private code, so nobody can read or search them.
func countPrivate(text string) int {
	count := 0
	for _, r := range text {
		if r >= 0xE000 && r <= 0xF8FF {
			count++
		}
	}
	return count
}

func writePreview(dir string, r result) error {
	var page strings.Builder
	page.WriteString(`<!doctype html><meta charset="utf-8"><style>
body{font:19px/1.62 Georgia,serif;max-width:640px;margin:40px auto;padding:0 20px}
pre{background:#eef2f3;padding:12px;font-size:14px;line-height:1.5;overflow-x:auto}img{max-width:100%}
.note{font-size:14px;color:#5b666b}.p{float:left;margin-left:-60px;font:11px sans-serif;color:#aaa}
.pseudocode pre{background:#fdf3e1}.formula img{zoom:.6}.figure img{zoom:.6;border:1px solid #dae0e2}</style>`)
	type entry struct {
		Kind, Origin, Text, HTML string
		Page                     int
	}
	var entries []entry
	for _, b := range r.blocks {
		class := strings.TrimSpace(b.origin + " " + map[bool]string{true: "note"}[b.Kind == book.Note])
		fmt.Fprintf(&page, "<div class=\"%s\"><span class=p>%d</span>%s</div>\n", class, b.page, b.HTML)
		entries = append(entries, entry{string(b.Kind), b.origin, b.Text, b.HTML, b.page})
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "blocks.json"), data, 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.html"), []byte(page.String()), 0o600)
}
