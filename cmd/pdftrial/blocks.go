package main

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"bookreader/internal/book"
)

// pageBlock is a block with its printed page. An image block also has its place on the page.
type pageBlock struct {
	book.Block
	page int
	// lastPage is later than page when the block continues over a page break.
	lastPage int
	image    string
	region   rect
	origin   string
	rows     []codeRow
	size     float64
	open     bool
}

// codeRow keeps the distance to the margin, so that a listing can continue on the next page.
type codeRow struct {
	row    row
	indent float64
}

type result struct {
	blocks    []pageBlock
	outline   []outlineEntry
	matched   int
	furniture int
	joined    int
	hyphens   int
	scans     int
	style     style
}

func convert(pages []*page, outline []outlineEntry) result {
	markFixedFonts(pages)
	markBrokenFonts(pages)
	for _, p := range pages {
		buildRows(p)
	}
	r := result{outline: outline}
	r.furniture = removeFurniture(pages)
	r.style = measureStyle(pages)
	for _, p := range pages {
		if p.isScan() {
			r.scans++
		}
		c := &pageConverter{page: p, style: r.style, result: &r, titles: titlesOn(outline, p.number)}
		c.convert()
	}
	for i := range r.blocks {
		r.finish(&r.blocks[i])
	}
	r.blocks = slices.DeleteFunc(r.blocks, func(b pageBlock) bool { return b.image == "" && strings.TrimSpace(b.Text) == "" })
	return r
}

func titlesOn(outline []outlineEntry, page int) map[string]int {
	titles := map[string]int{}
	for _, entry := range outline {
		if entry.page == page {
			titles[squash(entry.title)] = entry.depth
		}
	}
	return titles
}

// squash compares titles without spaces, numbers and punctuation.
func squash(text string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text)
}

type pageConverter struct {
	page    *page
	style   style
	result  *result
	titles  map[string]int
	margins margins
	blocks  []pageBlock
}

func (c *pageConverter) convert() {
	figures := findFigures(c.page)
	rows := slices.DeleteFunc(c.page.rows, func(r row) bool {
		return slices.ContainsFunc(figures, func(f rect) bool { return f.containsCentre(r.box) })
	})
	notes := c.takeNotes(&rows)
	for start := 0; start < len(rows); {
		end := start
		for end < len(rows) && rows[end].column == rows[start].column {
			end++
		}
		c.convertColumn(rows[start:end])
		start = end
	}
	for _, figure := range figures {
		c.insertFigure(figure)
	}
	c.joinPrevious()
	c.result.blocks = append(c.result.blocks, c.blocks...)
	for _, note := range notes {
		c.result.blocks = append(c.result.blocks, note)
	}
}

// insertFigure puts a figure before the first block that starts below its top edge.
func (c *pageConverter) insertFigure(figure rect) {
	block := c.imageBlock(figure, "figure", "")
	at := slices.IndexFunc(c.blocks, func(b pageBlock) bool { return b.region.y0 > figure.y0 })
	if at < 0 {
		at = len(c.blocks)
	}
	c.blocks = slices.Insert(c.blocks, at, block)
}

func (c *pageConverter) imageBlock(region rect, origin, text string) pageBlock {
	name := fmt.Sprintf("p%04d-%d.png", c.page.number, len(c.blocks))
	return pageBlock{
		Block: book.Block{Kind: book.Image, HTML: `<img src="images/` + name + `" alt="` + html.EscapeString(text) + `"/>`},
		page:  c.page.number, image: name, region: region, origin: origin,
	}
}

var caption = regexp.MustCompile(`^(Figure|Fig\.|Table|Listing|Algorithm|Example)\s+[\dA-Z]`)

// takeNotes removes the small rows at the bottom of the page.
func (c *pageConverter) takeNotes(rows *[]row) []pageBlock {
	start := len(*rows)
	for start > 0 {
		r := (*rows)[start-1]
		if r.size > 0.92*c.style.bodySize || r.isFixed() || caption.MatchString(r.plain()) || r.baseline < c.page.box.height()/3 {
			break
		}
		start--
	}
	found := (*rows)[start:]
	*rows = (*rows)[:start]
	if len(found) == 0 {
		return nil
	}
	note := pageBlock{Block: book.Block{Kind: book.Note}, page: c.page.number, region: found[0].box, size: found[0].size}
	for _, r := range found {
		c.appendRow(&note, r)
	}
	return []pageBlock{note}
}

func (c *pageConverter) convertColumn(rows []row) {
	c.margins = c.style.measureMargins(rows, pageSide{c.page.number%2 == 1, rows[0].column})
	for len(rows) > 0 {
		used := c.next(rows)
		rows = rows[used:]
	}
}

// next converts the block at the start of rows and returns how many rows it used.
func (c *pageConverter) next(rows []row) int {
	steps := []func([]row) int{c.code, c.numberedSteps, c.pseudocode, c.heading, c.formula}
	for _, step := range steps {
		if used := step(rows); used > 0 {
			return used
		}
	}
	c.prose(rows[0])
	return 1
}

func (c *pageConverter) code(rows []row) int {
	used := 0
	for used < len(rows) && rows[used].isFixed() && c.isListing(rows[used]) {
		used++
	}
	if used > 0 {
		c.addListing(rows[:used], "code")
	}
	return used
}

// isListing keeps a paragraph that is only inline code out.
func (c *pageConverter) isListing(r row) bool {
	previous := c.last()
	continues := previous != nil && previous.Kind == book.Text && previous.open &&
		r.baseline-previous.region.y1 < 1.1*c.style.lineSpacing && math.Abs(r.box.x0-c.margins.left) < 3
	return !continues
}

func (c *pageConverter) addListing(rows []row, origin string) {
	block := pageBlock{Block: book.Block{Kind: book.Code}, page: c.page.number, origin: origin, region: rows[0].box, open: true}
	// The usual margin, not the one of this page, keeps the columns equal when a listing crosses pages.
	margin := c.style.usual[pageSide{c.page.number%2 == 1, rows[0].column}].left
	for _, r := range rows {
		block.rows = append(block.rows, codeRow{row: r, indent: r.left() - margin})
		block.region = block.region.union(r.box)
	}
	c.blocks = append(c.blocks, block)
}

var (
	pseudoWord = regexp.MustCompile(`^\s*(\d+[:.]?\s+)?(for|while|if|else|elseif|elif|return|repeat|until|do|end|then|function|procedure|algorithm|input|output|require|ensure|foreach|loop|print|swap|assert)\b`)
	pseudoHead = regexp.MustCompile(`^[A-Z][\w-]*\s*\([^)]*\)\s*:?$`)
)

func isPseudoLine(r row) bool {
	text := r.plain()
	return pseudoWord.MatchString(strings.ToLower(text)) || pseudoHead.MatchString(text) ||
		strings.ContainsAny(text, "←〈⟨⟪") || strings.Contains(text, ":=")
}

// pseudocode finds short, indented rows that look like steps.
func (c *pageConverter) pseudocode(rows []row) int {
	previous := c.last()
	if !isPseudoLine(rows[0]) || previous != nil && c.continuesParagraph(*previous, rows[0]) {
		return 0
	}
	used := c.countShort(rows)
	steps := rows[:used]
	cues := 0
	for _, r := range steps {
		if isPseudoLine(r) {
			cues++
		}
	}
	if used < 3 || float64(cues) < 0.4*float64(used) {
		return 0
	}
	c.addPseudocode(steps)
	return used
}

var stepNumber = regexp.MustCompile(`^(\d{1,2})\s+\S`)

// numberedSteps finds an algorithm with line numbers, with or without its name above.
func (c *pageConverter) numberedSteps(rows []row) int {
	start := 0
	if numberOf(rows[0]) == 0 && allCaps.MatchString(rows[0].plain()) {
		start = 1
	}
	used, steps := c.countNumbered(rows, start)
	if steps < 3 {
		return 0
	}
	c.addPseudocode(rows[:used])
	return used
}

// countNumbered returns the end of the algorithm and how many numbered steps it has.
func (c *pageConverter) countNumbered(rows []row, start int) (used, steps int) {
	if start >= len(rows) || numberOf(rows[start]) == 0 {
		return start, 0
	}
	first := numberOf(rows[start])
	for used = start; used < len(rows); used++ {
		if used > 0 && rows[used].baseline-rows[used-1].baseline > 1.8*c.style.lineSpacing {
			break
		}
		if numberOf(rows[used]) == first+steps {
			steps++
		} else if !c.isInsideStep(rows[used]) {
			break
		}
	}
	return used, steps
}

func (c *pageConverter) addPseudocode(rows []row) {
	if hasBroken(rows) {
		c.addListingImage(rows)
		return
	}
	c.addListing(rows, "pseudocode")
}

var allCaps = regexp.MustCompile(`^[A-Z][A-Z0-9-]{2,}`)

func numberOf(r row) int {
	match := stepNumber.FindStringSubmatch(r.plain())
	if match == nil {
		return 0
	}
	number, _ := strconv.Atoi(match[1])
	return number
}

// isInsideStep is true for the second line of a long step.
func (c *pageConverter) isInsideStep(r row) bool {
	return numberOf(r) == 0 && r.left() > c.margins.left+1.5*c.style.bodySize
}

func (c *pageConverter) countShort(rows []row) int {
	used := 0
	for used < len(rows) && c.isShort(rows[used]) {
		if used > 0 && rows[used].baseline-rows[used-1].baseline >= 1.6*c.style.lineSpacing {
			break
		}
		used++
	}
	return used
}

func hasBroken(rows []row) bool {
	return slices.ContainsFunc(rows, func(r row) bool {
		return slices.ContainsFunc(r.glyphs, func(g glyph) bool { return g.broken })
	})
}

// addListingImage shows the printed steps, because a wrong symbol can change what an algorithm does.
func (c *pageConverter) addListingImage(rows []row) {
	region, text := rows[0].box, ""
	for _, r := range rows {
		region = region.union(r.box)
		text += r.plain() + "\n"
	}
	c.blocks = append(c.blocks, c.imageBlock(region, "pseudocode-image", text))
}

func (c *pageConverter) isShort(r row) bool {
	width := c.margins.right - c.margins.left
	return r.box.x1 < c.margins.right-0.08*width && !caption.MatchString(r.plain())
}

func (c *pageConverter) heading(rows []row) int {
	first := rows[0]
	text := first.plain()
	level, inOutline := c.outlineLevel(text)
	if !inOutline && !c.looksLikeHeading(rows) || len(text) > 160 || first.share(c.style.isMath) > 0.5 {
		return 0
	}
	used := 1
	for used < len(rows) && !inOutline && rows[used].size == first.size && rows[used].baseline-rows[used-1].baseline < 1.6*first.size {
		text += " " + rows[used].plain()
		level, inOutline = c.outlineLevel(text)
		used++
	}
	if inOutline {
		c.result.matched++
	} else {
		level = c.levelBySize(first.size)
	}
	c.addHeading(first, text, level)
	return used
}

func (c *pageConverter) looksLikeHeading(rows []row) bool {
	first := rows[0]
	if first.size >= 1.12*c.style.bodySize {
		return true
	}
	return first.isBold() && !first.isFixed() && c.standsAlone(rows)
}

func (c *pageConverter) addHeading(r row, text string, level int) {
	tag := fmt.Sprintf("h%d", min(level+1, 6))
	c.blocks = append(c.blocks, pageBlock{
		Block: book.Block{Kind: book.Heading, HTML: "<" + tag + ">" + html.EscapeString(text) + "</" + tag + ">", Text: text},
		page:  c.page.number, region: r.box, size: r.size,
	})
}

// standsAlone checks that a bold row is a heading and not the start of a paragraph.
func (c *pageConverter) standsAlone(rows []row) bool {
	if len(rows) < 2 || !c.isShort(rows[0]) || wordCount(rows[0].plain(), 2) == 0 {
		return false
	}
	next := rows[1]
	return !next.isBold() && next.baseline-rows[0].baseline > 1.1*c.style.lineSpacing
}

func (c *pageConverter) outlineLevel(text string) (int, bool) {
	key := squash(text)
	level, ok := c.titles[key]
	if ok && key != "" {
		delete(c.titles, key)
		return level, true
	}
	return 0, false
}

func (c *pageConverter) levelBySize(size float64) int {
	switch ratio := size / c.style.bodySize; {
	case ratio > 1.7:
		return 0
	case ratio > 1.35:
		return 1
	}
	return 2
}

// formula finds a formula on its own line and keeps its place as an image.
func (c *pageConverter) formula(rows []row) int {
	if !c.isFormulaRow(rows[0]) || c.endsSentenceOf(rows[0]) {
		return 0
	}
	region, text, used := rows[0].box, rows[0].plain(), 1
	for used < len(rows) && c.continuesFormula(region, rows[used]) {
		region = region.union(rows[used].box)
		text += " " + rows[used].plain()
		used++
	}
	c.blocks = append(c.blocks, c.imageBlock(c.wholeFormula(region), "formula", text))
	return used
}

// endsSentenceOf is true for the last, short line of an indented paragraph.
func (c *pageConverter) endsSentenceOf(r row) bool {
	previous := c.last()
	if previous == nil || previous.Kind != book.Text || !c.continuesParagraph(*previous, r) {
		return false
	}
	return math.Abs(previous.rows[len(previous.rows)-1].row.left()-r.left()) < 3
}

// wholeFormula adds the parts of the formula that the file stores as separate rows.
func (c *pageConverter) wholeFormula(region rect) rect {
	for _, r := range c.page.rows {
		centre := (r.box.y0 + r.box.y1) / 2
		if centre > region.y0 && centre < region.y1 && r.box.x0 > c.margins.left+3 && r.box.x1 < c.margins.right+3 {
			region = region.union(r.box)
		}
	}
	return region
}

func (c *pageConverter) isFormulaRow(r row) bool {
	indented := r.box.x0 > c.margins.left+1.2*c.style.bodySize
	return indented && !r.isFixed() && r.share(c.style.isMath) >= 0.3 && wordCount(r.plain(), 4) <= 3
}

func (c *pageConverter) continuesFormula(region rect, r row) bool {
	touches := r.box.y0 < region.y1+0.8*c.style.bodySize
	return touches && wordCount(r.plain(), 4) <= 3 && r.box.x0 > c.margins.left+3 || c.isFormulaRow(r) && r.box.y0 < region.y1+0.9*c.style.bodySize
}

func (c *pageConverter) last() *pageBlock {
	if len(c.blocks) == 0 {
		return nil
	}
	return &c.blocks[len(c.blocks)-1]
}

var listItem = regexp.MustCompile(`^([•◦▪‣∙·–*-]|\(?[0-9a-z]{1,2}[.)])\s`)

func (c *pageConverter) prose(r row) {
	if previous := c.last(); previous != nil && c.continuesParagraph(*previous, r) {
		c.appendRow(previous, r)
		return
	}
	block := pageBlock{Block: book.Block{Kind: book.Text}, page: c.page.number, region: r.box, size: r.size}
	c.appendRow(&block, r)
	c.blocks = append(c.blocks, block)
}

func (c *pageConverter) continuesParagraph(previous pageBlock, r row) bool {
	if previous.Kind != book.Text || math.Abs(previous.size-r.size) > 0.6 || listItem.MatchString(r.plain()) {
		return false
	}
	gap := r.baseline - previous.rows[len(previous.rows)-1].row.baseline
	last := previous.rows[len(previous.rows)-1].row
	indented := r.box.x0 > last.box.x0+0.8*r.size && r.box.x0 > c.margins.left+0.8*r.size && len(previous.rows) > 1
	return gap > 0 && gap < 1.3*c.style.lineSpacing && !indented && (previous.open || !endsSentence(last.plain()))
}

func endsSentence(text string) bool {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text, `”"’')]»0123456789`))
	return strings.ContainsRune(".:?!", last)
}

// appendRow remembers the row. finish joins the text when the whole paragraph is known.
func (c *pageConverter) appendRow(block *pageBlock, r row) {
	block.rows = append(block.rows, codeRow{row: r})
	block.region = block.region.union(r.box)
	block.open = r.box.x1 > c.margins.right-0.06*(c.margins.right-c.margins.left)
}

// joinPrevious continues a paragraph or a listing from the page before.
func (c *pageConverter) joinPrevious() {
	blocks := c.result.blocks
	last := len(blocks) - 1
	for last >= 0 && blocks[last].Kind == book.Note {
		last--
	}
	if last < 0 || len(c.blocks) == 0 || !c.continues(blocks[last], c.blocks[0]) {
		return
	}
	previous, first := &blocks[last], c.blocks[0]
	previous.rows = append(previous.rows, first.rows...)
	previous.open = first.open
	previous.lastPage = c.page.number
	c.blocks = c.blocks[1:]
	c.result.joined++
}

func (c *pageConverter) continues(previous, first pageBlock) bool {
	isNextPage := max(previous.page, previous.lastPage) == c.page.number-1
	if !isNextPage || previous.Kind != first.Kind || previous.origin != first.origin {
		return false
	}
	return first.Kind == book.Code || first.Kind == book.Text && continuesOverPage(previous, first)
}

func continuesOverPage(previous, first pageBlock) bool {
	text := first.rows[0].row.plain()
	start, _ := utf8.DecodeRuneInString(text)
	return previous.open && !endsSentence(previous.rows[len(previous.rows)-1].row.plain()) || unicode.IsLower(start) && !listItem.MatchString(text)
}

func (r *result) finish(b *pageBlock) {
	switch b.Kind {
	case book.Code:
		b.Text = r.style.listing(b.rows, b.origin == "pseudocode")
		b.HTML = "<pre><code>" + html.EscapeString(b.Text) + "</code></pre>"
	case book.Text, book.Note:
		p := paragraph{style: r.style}
		for _, line := range b.rows {
			p.add(line.row)
		}
		b.HTML, b.Text = "<p>"+p.html.String()+"</p>", p.text.String()
		r.hyphens += p.hyphens
	}
}

// listing rebuilds the spaces from the horizontal positions.
func (s style) listing(rows []codeRow, proportional bool) string {
	base := slices.MinFunc(rows, func(a, b codeRow) int { return cmp.Compare(a.indent, b.indent) }).indent
	spacing := s.codeSpacing(rows)
	var text strings.Builder
	for i, line := range rows {
		if i > 0 {
			gap := line.row.baseline - rows[i-1].row.baseline
			text.WriteString(strings.Repeat("\n", max(1, int(math.Round(gap/spacing)))))
		}
		if proportional {
			steps := int(math.Round((line.indent - base) / (0.5 * line.row.size)))
			text.WriteString(strings.Repeat(" ", steps) + strings.TrimSpace(plainWithScripts(line.row)))
			continue
		}
		text.WriteString(s.fixedLine(line, base))
	}
	return text.String()
}

func (s style) codeSpacing(rows []codeRow) float64 {
	gaps := map[float64]int{}
	for i := 1; i < len(rows); i++ {
		if gap := rows[i].row.baseline - rows[i-1].row.baseline; gap > 0 {
			gaps[math.Round(gap*2)/2]++
		}
	}
	if len(gaps) == 0 {
		return s.lineSpacing
	}
	smallest := math.Inf(1)
	for gap, count := range gaps {
		if count*5 >= len(rows) || len(rows) < 5 {
			smallest = min(smallest, gap)
		}
	}
	if math.IsInf(smallest, 1) {
		return mostCommon(gaps)
	}
	return smallest
}

func (s style) fixedLine(line codeRow, base float64) string {
	visible := inked(line.row.glyphs)
	start := visible[0].x - line.indent + base
	var text []rune
	for _, g := range visible {
		advance := s.advances[cell(g)]
		if advance > 0 {
			for column := int(math.Round((g.x - start) / advance)); len(text) < column; {
				text = append(text, ' ')
			}
		}
		if g.text == "\x02" {
			g.text = "-"
		}
		text = append(text, []rune(g.text)...)
	}
	return string(text)
}
