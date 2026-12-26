package pdf

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"bookreader/internal/book"
)

// draft is a block that can still grow. A paragraph can continue on the next page.
type draft struct {
	kind   book.Kind
	page   int
	rows   []draftRow
	region rect
	size   float64
	// open is true when the last row is full, so the text can continue.
	open bool
	// pseudo is true for an algorithm that is not in a fixed-width font.
	pseudo bool
	// tag is the HTML element of a heading or a paragraph.
	tag string
	// item is set for one entry of a list.
	item *listItem
	// html is ready for a picture.
	html string
	// entries are the lines of the contents that lead here.
	entries []int
}

// draftRow keeps the distance to the margin, so that a listing can continue on the next page.
type draftRow struct {
	row
	indent float64
	page   int
}

type listItem struct {
	// number is 0 for a bullet.
	number int
}

func (d draft) before() string {
	switch {
	case d.item == nil:
		return "<" + d.tag + ">"
	case d.item.number == 0:
		return "<ul><li>"
	}
	return fmt.Sprintf(`<ol start="%d"><li>`, d.item.number)
}

func (d draft) after() string {
	switch {
	case d.item == nil:
		return "</" + d.tag + ">"
	case d.item.number == 0:
		return "</li></ul>"
	}
	return "</li></ol>"
}

func (d draft) lastRow() draftRow { return d.rows[len(d.rows)-1] }

func (b *survey) finish(d draft) book.Block {
	var block book.Block
	switch d.kind {
	case book.Image:
		block = book.Block{Kind: book.Image, HTML: d.html, Text: d.captionText(b)}
	case book.Code:
		block = b.finishListing(d)
	default:
		block = b.finishText(d)
	}
	block.Page = d.page
	return block
}

// captionText is the text of a figure. The rows of a picture are its caption.
func (d draft) captionText(b *survey) string {
	if len(d.rows) == 0 {
		return ""
	}
	return b.newParagraph(d.rows).text()
}

// titles holds the contents entries that lead to one page and are not found yet.
type titles map[string][]titleEntry

type titleEntry struct{ index, depth int }

func titlesOn(outline []outlineEntry, page int) titles {
	found := titles{}
	for i, entry := range outline {
		if key := squash(entry.title); entry.page == page && key != "" {
			found[key] = append(found[key], titleEntry{index: i, depth: entry.depth})
		}
	}
	return found
}

func (t titles) has(text string) bool { return len(t[squash(text)]) > 0 }

// squash compares titles without spaces, numbers and punctuation.
func squash(text string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text)
}

// pageConverter turns the rows of one page into drafts.
type pageConverter struct {
	page     *page
	book     *survey
	pictures *pictures
	titles   titles
	margins  margins
	formulas int
	drafts   []draft
	err      error
}

func (c *pageConverter) convert() error {
	if c.isPicturePage() {
		c.addWholePage()
		return c.err
	}
	rows, toRows := c.page.rows, c.contentsLine
	var figures []figure
	if !isContentsPage(rows) {
		toRows = c.next
		rows, figures = c.takeFigures(rows)
	}
	rows, notes := c.takeNotes(rows)
	c.addSymbolPictures(rows)
	c.addSymbolPictures(notes)
	for len(rows) > 0 {
		end := slices.IndexFunc(rows, func(r row) bool { return r.column != rows[0].column })
		if end < 0 {
			end = len(rows)
		}
		c.convertColumn(rows[:end], toRows)
		rows = rows[end:]
	}
	for _, f := range figures {
		c.insertFigure(f)
	}
	if len(notes) > 0 {
		c.addNotes(notes)
	}
	return c.err
}

// isPicturePage is true for a cover or a drawing that fills the page.
func (c *pageConverter) isPicturePage() bool {
	if c.page.isPicture() {
		return true
	}
	if c.page.number == 1 && c.isCover() {
		return true
	}
	covered, words := 0.0, 0
	for _, box := range mergeRects(append(findImages(c.page), findDrawings(c.page)...), 6) {
		covered += box.area()
	}
	for _, r := range c.page.rows {
		words += wordCount(r.text, 2)
	}
	return covered > 0.4*c.page.box.area() && words < 60 && !slices.ContainsFunc(c.page.rows, c.isCaption)
}

// isCover finds a first page with a design. A paper has text on its first page.
func (c *pageConverter) isCover() bool {
	hasObjects := len(c.page.images)+len(c.page.forms)+len(c.page.paths) > 0
	return hasObjects && !slices.ContainsFunc(c.page.rows, func(r row) bool { return c.book.isProse(r.line) })
}

func (c *pageConverter) addWholePage() {
	if len(c.page.rows)+len(c.page.images)+len(c.page.forms)+len(c.page.paths) == 0 && !c.page.turned {
		return
	}
	var entries []int
	for _, found := range c.titles {
		for _, entry := range found {
			entries = append(entries, entry.index)
		}
	}
	image := fmt.Sprintf(`<img src="pages/%d" alt="Page %d"/>`, c.page.number, c.page.number)
	c.drafts = []draft{{kind: book.Image, page: c.page.number, html: image, region: c.page.box, entries: entries}}
}

func (c *pageConverter) fail(err error) {
	if c.err == nil {
		c.err = err
	}
}

// addSymbolPictures gives each unknown character its printed image. The app never shows a guess.
func (c *pageConverter) addSymbolPictures(rows []row) {
	for _, r := range rows {
		for i := range r.glyphs {
			g := &r.glyphs[i]
			if !isUnknown(*g) {
				continue
			}
			symbol, err := c.pictures.saveSymbol(c.page, *g)
			if err != nil {
				c.fail(err)
				return
			}
			g.picture = symbol
		}
	}
}

func isUnknown(g glyph) bool { return (g.broken || g.font.broken) && !isBlank(g) && g.text != hyphen }

func hasUnknown(rows []row) bool {
	return slices.ContainsFunc(rows, func(r row) bool { return slices.ContainsFunc(r.glyphs, isUnknown) })
}

// takeNotes removes the small rows at the bottom of the page.
func (c *pageConverter) takeNotes(rows []row) (left, notes []row) {
	start := len(rows)
	for start > 0 {
		r := rows[start-1]
		if r.size > 0.92*c.book.bodySize || r.isFixed() || r.baseline < c.page.box.height()/3 {
			break
		}
		start--
	}
	// Other small print can also end the page. A note starts with its mark.
	for start < len(rows) && !noteMark.MatchString(rows[start].text) {
		start++
	}
	return rows[:start], rows[start:]
}

var noteMark = regexp.MustCompile(`^(\d{1,3}|[*†‡§])\s?\pL`)

func (c *pageConverter) addNotes(rows []row) {
	c.margins = c.book.usual[c.side(rows[0].column)]
	for i, r := range rows {
		if i > 0 && !noteMark.MatchString(r.text) {
			c.appendRow(&c.drafts[len(c.drafts)-1], r)
			continue
		}
		c.start(draft{kind: book.Note, tag: "p"}, r)
	}
}

func (c *pageConverter) side(column int) pageSide {
	return pageSide{odd: c.page.number%2 == 1, column: column}
}

func (c *pageConverter) convertColumn(rows []row, step func([]row) int) {
	c.margins = c.book.marginsOf(rows, c.side(rows[0].column))
	for len(rows) > 0 {
		rows = rows[step(rows):]
	}
}

// next converts the block at the start of rows and returns how many rows it used.
func (c *pageConverter) next(rows []row) int {
	if isDecoration(rows[0], c.book.bodySize) {
		return 1
	}
	steps := []func([]row) int{c.code, c.caption, c.numberedSteps, c.pseudocode, c.heading, c.formula}
	for _, step := range steps {
		if used := step(rows); used > 0 {
			return used
		}
	}
	c.prose(rows[0])
	return 1
}

// isDecoration finds the very large number that some books print next to a chapter title.
func isDecoration(r row, bodySize float64) bool {
	return r.size > 4*bodySize && pageNumber.MatchString(r.text)
}

func (c *pageConverter) last() *draft {
	if len(c.drafts) == 0 {
		return nil
	}
	return &c.drafts[len(c.drafts)-1]
}

// start adds a draft with its first row.
func (c *pageConverter) start(d draft, first row) {
	d.page, d.region, d.size = c.page.number, first.box, first.size
	c.appendRow(&d, first)
	c.drafts = append(c.drafts, d)
}

func (c *pageConverter) appendRow(d *draft, r row) {
	d.rows = append(d.rows, draftRow{row: r, page: c.page.number})
	d.region = d.region.union(r.box)
	d.open = r.box.x1 > c.margins.right-0.06*(c.margins.right-c.margins.left)
}

// caption converts the caption of a listing. The captions of figures are already gone.
func (c *pageConverter) caption(rows []row) int {
	if !c.isCaption(rows[0]) || rows[0].isFixed() || c.titles.has(rows[0].text) {
		return 0
	}
	c.start(draft{kind: book.Text, tag: "div"}, rows[0])
	used := 1
	for used < len(rows) && continuesCaption(rows[used-1], rows[used]) && !rows[used].isFixed() {
		c.appendRow(c.last(), rows[used])
		used++
	}
	c.last().open = false
	return used
}

func (c *pageConverter) prose(r row) {
	item, content := itemOf(r)
	if previous := c.last(); item == nil && previous != nil && c.continuesParagraph(*previous, r) {
		c.appendRow(previous, r)
		return
	}
	c.start(draft{kind: book.Text, tag: "p", item: item}, content)
}

func (c *pageConverter) continuesParagraph(previous draft, r row) bool {
	if previous.kind != book.Text || previous.tag != "p" || math.Abs(previous.size-r.size) > 0.6 {
		return false
	}
	last := previous.lastRow()
	gap := r.baseline - last.baseline
	if gap <= 0 || gap >= 1.3*c.book.lineSpacing {
		return false
	}
	return !c.startsParagraph(previous, r) && (previous.open || !endsSentence(last.text))
}

// startsParagraph checks the left edge: an indent, or the end of an indented block.
func (c *pageConverter) startsParagraph(previous draft, r row) bool {
	edge := previous.lastRow().box.x0
	indented := r.box.x0 > edge+0.8*r.size && r.box.x0 > c.margins.left+0.8*r.size
	outdented := r.box.x0 < edge-0.8*r.size
	if previous.item != nil {
		return indented || outdented
	}
	// The second row of a paragraph is often left of its first one. A short first row with an indent below it is a term.
	return indented && (len(previous.rows) > 1 || !previous.open) || outdented && len(previous.rows) > 1
}

func endsSentence(text string) bool {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text, `”"’')]»0123456789`))
	return strings.ContainsRune(".:?!", last)
}

const bullets = "•◦▪‣∙●○■□–"

var numbered = regexp.MustCompile(`^(\d{1,3})([.)]?)$`)

// itemOf returns the text of a list item without its bullet or number.
func itemOf(r row) (*listItem, row) {
	first := slices.IndexFunc(r.glyphs, func(g glyph) bool { return !isBlank(g) })
	end := first
	for end < len(r.glyphs) && !isBlank(r.glyphs[end]) {
		end++
	}
	mark := plainText(r.glyphs[first:end])
	rest := r.glyphs[end:]
	if len(inked(rest)) == 0 {
		return nil, r
	}
	next := inked(rest)[0]
	// Some books print the number in another font instead of a full stop after it.
	if match := numbered.FindStringSubmatch(mark); match != nil && (match[2] != "" || r.glyphs[first].font != next.font) {
		return &listItem{number: number(match[1])}, newRow(rest, r.column)
	}
	if isBullet(r.glyphs[first:end], next) {
		return &listItem{}, newRow(rest, r.column)
	}
	return nil, r
}

// isBullet also accepts a sign from a font of its own. Many files store their bullets as another character.
func isBullet(mark []glyph, next glyph) bool {
	if len(mark) != 1 {
		return false
	}
	sign, _ := utf8.DecodeRuneInString(mark[0].text)
	isSign := !unicode.IsLetter(sign) && !unicode.IsDigit(sign) && !isMath(mark[0])
	return strings.ContainsRune(bullets, sign) || isSign && mark[0].font != next.font
}

func number(text string) int {
	value := 0
	for _, digit := range text {
		value = value*10 + int(digit-'0')
	}
	return value
}

var (
	leader       = regexp.MustCompile(`(\s?[.…]){4,}\s?`)
	contentsLine = regexp.MustCompile(`(^|[\s.…])(\d{1,4}|[ivxl]+)$`)
)

// isContentsPage finds a printed table of contents or an index: most lines end with a page number.
func isContentsPage(rows []row) bool {
	numbers := 0
	for _, r := range rows {
		if !r.isFixed() && contentsLine.MatchString(r.text) {
			numbers++
		}
	}
	return len(rows) >= 8 && numbers*2 > len(rows)
}

// contentsLine keeps each line of a printed table of contents apart.
func (c *pageConverter) contentsLine(rows []row) int {
	if c.titles.has(rows[0].text) {
		return c.heading(rows)
	}
	r := rows[0]
	c.drafts = append(c.drafts, draft{
		kind: book.Text, tag: "div", page: c.page.number, region: r.box, size: r.size,
		rows: []draftRow{{row: withoutLeader(r), page: c.page.number}},
	})
	return 1
}

// withoutLeader replaces the dots between a title and its page number with one space.
func withoutLeader(r row) row {
	match := leader.FindStringIndex(r.text)
	if match == nil {
		return r
	}
	dots := 0
	var kept []glyph
	for i, g := range r.glyphs {
		isDot := g.text == "." || g.text == "…"
		if isDot {
			dots++
		}
		// The first dots can belong to a number such as 1.2.
		if isDot && isLeaderDot(r.glyphs, i) {
			g.text = " "
		}
		kept = append(kept, g)
	}
	return newRow(kept, r.column)
}

func isLeaderDot(glyphs []glyph, at int) bool {
	near := 0
	for _, step := range []int{-1, 1} {
		for i := at + step; i >= 0 && i < len(glyphs); i += step {
			if isBlank(glyphs[i]) {
				continue
			}
			if glyphs[i].text == "." || glyphs[i].text == "…" {
				near++
			}
			break
		}
	}
	return near > 0
}

// insertFigure puts a figure before the first block that starts below its top edge.
func (c *pageConverter) insertFigure(f figure) {
	saved, err := c.pictures.save(c.page, f.box.grow(3))
	if err != nil {
		c.fail(err)
	}
	if saved == nil {
		return
	}
	d := draft{kind: book.Image, page: c.page.number, region: f.box}
	for _, r := range f.caption {
		d.rows = append(d.rows, draftRow{row: r, page: c.page.number})
	}
	image := saved.html(d.captionText(c.book), c.book.bodySize)
	caption := ""
	if len(d.rows) > 0 {
		c.addSymbolPictures(f.caption)
		paragraph := c.book.newParagraph(d.rows)
		paragraph.plain = true
		caption = wrap("figcaption", paragraph.html())
	}
	// The reader can enlarge a figure. An icon has nothing more to show.
	isIcon := caption == "" && f.box.width() < 8*c.book.bodySize
	d.html = image
	if !isIcon {
		d.html = "<figure>" + image + caption + "</figure>"
	}
	c.drafts = slices.Insert(c.drafts, c.placeFor(f.box), d)
}

func (c *pageConverter) placeFor(box rect) int {
	after := 0
	for i, d := range c.drafts {
		sameColumn := d.region.x0 < box.x1 && d.region.x1 > box.x0
		if sameColumn && d.region.y0 > box.y0 {
			return i
		}
		if sameColumn {
			after = i + 1
		}
	}
	if after == 0 {
		return len(c.drafts)
	}
	return after
}
