package pdf

import (
	"math"
	"regexp"
	"slices"
	"unicode"
	"unicode/utf8"

	"bookreader/internal/book"
)

// assembler joins the pages. It keeps only the drafts that can still continue on the next page.
type assembler struct {
	content
	book    *survey
	waiting []draft
}

func (a *assembler) add(drafts []draft, page int) {
	drafts = a.joinPrevious(drafts, page)
	a.flush(len(a.waiting))
	a.waiting = drafts
	a.flush(max(lastInText(drafts), 0))
}

// flush finishes the first drafts that wait.
func (a *assembler) flush(count int) {
	for _, d := range a.waiting[:count] {
		for _, entry := range d.entries {
			a.anchors[entry] = len(a.blocks)
		}
		a.blocks = append(a.blocks, a.book.finish(d))
	}
	a.waiting = slices.Clone(a.waiting[count:])
}

// lastInText is the last draft that is not a note, or -1.
func lastInText(drafts []draft) int {
	for i := len(drafts) - 1; i >= 0; i-- {
		if drafts[i].kind != book.Note {
			return i
		}
	}
	return -1
}

// joinPrevious continues a paragraph or a listing from the page before. It returns the drafts that still wait.
func (a *assembler) joinPrevious(drafts []draft, page int) []draft {
	last := lastInText(a.waiting)
	if last < 0 || len(drafts) == 0 || !continues(a.waiting[last], drafts[0], page) {
		return drafts
	}
	joined := a.waiting[last]
	joined.rows = append(joined.rows, drafts[0].rows...)
	joined.open = drafts[0].open
	if lastInText(drafts[1:]) >= 0 {
		a.waiting[last] = joined
		return drafts[1:]
	}
	// Nothing follows it on this page, so it can go on over a third one.
	a.waiting = slices.Delete(a.waiting, last, last+1)
	return append([]draft{joined}, drafts[1:]...)
}

func (d draft) lastPage() int {
	if len(d.rows) == 0 {
		return d.page
	}
	return d.lastRow().page
}

func continues(previous, first draft, page int) bool {
	if previous.lastPage() != page-1 || first.item != nil || !haveSameStyle(previous, first) {
		return false
	}
	return first.kind == book.Code || first.kind == book.Text && first.tag == "p" && continuesOverPage(previous, first)
}

func haveSameStyle(a, b draft) bool {
	return a.kind == b.kind && a.pseudo == b.pseudo && a.tag == b.tag && math.Abs(a.size-b.size) <= 0.6
}

func continuesOverPage(previous, first draft) bool {
	start, _ := utf8.DecodeRuneInString(first.rows[0].text)
	return previous.open && !endsSentence(previous.lastRow().text) || unicode.IsLower(start)
}

// split starts a section on each page that a chapter starts on.
// Sections start with a page, so the printed layout never shows a page twice.
func (c content) split(pageCount int, outline []outlineEntry) ([]book.Section, []book.ContentsEntry) {
	titles := map[int]string{1: ""}
	for _, entry := range chaptersOf(outline) {
		if titles[entry.page] == "" {
			titles[entry.page] = entry.title
		}
	}
	var sections []book.Section
	places := make([]book.ContentsEntry, len(c.blocks))
	next := 0
	for page := 1; page <= pageCount; page++ {
		title, starts := titles[page]
		// A section without blocks would have nothing to show, so it stays with the pages before it.
		if starts && c.hasBlocks(next, page, pageCount, titles) || len(sections) == 0 {
			sections = append(sections, book.Section{Title: title, Page: page})
		}
		last := &sections[len(sections)-1]
		for ; next < len(c.blocks) && c.blocks[next].Page == page; next++ {
			places[next] = book.ContentsEntry{Section: len(sections) - 1, Block: len(last.Blocks)}
			last.Blocks = append(last.Blocks, c.blocks[next])
		}
	}
	return sections, c.contents(outline, places)
}

// contents gives each entry of the outline the place of its block.
func (c content) contents(outline []outlineEntry, places []book.ContentsEntry) []book.ContentsEntry {
	if len(places) == 0 {
		return nil
	}
	var contents []book.ContentsEntry
	for i, entry := range outline {
		place := places[c.blockOf(i, entry.page)]
		place.Title, place.Depth = entry.title, entry.depth
		contents = append(contents, place)
	}
	return contents
}

// hasBlocks is true when a block starts on this page or before the next section.
func (c content) hasBlocks(next, page, pageCount int, titles map[int]string) bool {
	if next >= len(c.blocks) {
		return false
	}
	for ; page <= pageCount; page++ {
		if c.blocks[next].Page == page {
			return true
		}
		if _, starts := titles[page+1]; starts {
			return false
		}
	}
	return false
}

// blockOf returns the block with the title of a contents entry, or else the first block of its page.
func (c content) blockOf(entry, page int) int {
	if block, ok := c.anchors[entry]; ok {
		return block
	}
	block := slices.IndexFunc(c.blocks, func(b book.Block) bool { return b.Page >= page })
	if block < 0 {
		return len(c.blocks) - 1
	}
	return block
}

var partTitle = regexp.MustCompile(`(?i)^part\b`)

// chaptersOf returns the top-level entries. A part is too long for one section, so its chapters count too.
func chaptersOf(outline []outlineEntry) []outlineEntry {
	if len(outline) == 0 {
		return nil
	}
	top := slices.MinFunc(outline, func(a, b outlineEntry) int { return a.depth - b.depth }).depth
	inPart := false
	var chapters []outlineEntry
	for _, entry := range outline {
		if entry.depth == top {
			inPart = partTitle.MatchString(entry.title)
		}
		if entry.depth == top || inPart && entry.depth == top+1 {
			chapters = append(chapters, entry)
		}
	}
	return chapters
}
