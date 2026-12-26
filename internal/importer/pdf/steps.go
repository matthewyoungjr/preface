package pdf

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"bookreader/internal/book"
)

func (c *pageConverter) code(rows []row) int {
	used := 0
	for used < len(rows) && rows[used].isFixed() && c.isListing(rows[used]) {
		used++
	}
	if used == 0 || used == 1 && c.isTerm(rows) {
		return 0
	}
	if hasUnknown(rows[:used]) {
		c.addPrinted(rows[:used])
		return used
	}
	c.addListing(rows[:used], false)
	return used
}

// isListing keeps the last line of a paragraph out when it is only inline code.
func (c *pageConverter) isListing(r row) bool {
	previous := c.last()
	continues := previous != nil && previous.kind == book.Text && previous.open &&
		r.baseline-previous.region.y1 < 1.1*c.book.lineSpacing && math.Abs(r.box.x0-c.margins.left) < 3
	return !continues
}

// isTerm is true for a name in a code font, with its description indented below it.
func (c *pageConverter) isTerm(rows []row) bool {
	if len(rows) < 2 || rows[1].isFixed() {
		return false
	}
	isIndented := rows[1].left > rows[0].left+0.8*rows[0].size
	return isIndented && rows[1].baseline-rows[0].baseline < 1.6*c.book.lineSpacing
}

func (c *pageConverter) addListing(rows []row, pseudo bool) {
	d := draft{kind: book.Code, page: c.page.number, pseudo: pseudo, region: rows[0].box}
	// The usual margin, not the one of this page, keeps the columns equal when a listing crosses pages.
	margin := c.book.usual[c.side(rows[0].column)].left
	for _, r := range rows {
		d.rows = append(d.rows, draftRow{row: r, indent: r.left - margin, page: c.page.number})
		d.region = d.region.union(r.box)
	}
	c.drafts = append(c.drafts, d)
}

// addPrinted shows rows as they are printed, because a wrong symbol can change what an algorithm does.
func (c *pageConverter) addPrinted(rows []row) {
	boxes := make([]rect, len(rows))
	for i, r := range rows {
		boxes[i] = r.box
	}
	c.addPicture(unionOf(boxes), "Listing")
}

func (c *pageConverter) addPicture(box rect, description string) {
	saved, err := c.pictures.save(c.page, box.grow(3))
	if err != nil {
		c.fail(err)
		return
	}
	if saved != nil {
		c.drafts = append(c.drafts, draft{
			kind: book.Image, page: c.page.number, region: box, html: saved.html(description, c.book.bodySize),
		})
	}
}

var (
	pseudoWord = regexp.MustCompile(`^\s*(\d+[:.]?\s+)?(for|while|if|else|elseif|elif|return|repeat|until|do|end|then|function|procedure|algorithm|input|output|require|ensure|foreach|loop|print|swap|assert)\b`)
	pseudoHead = regexp.MustCompile(`^[A-Z][\w-]*\s*\([^)]*\)\s*:?$`)
	allCaps    = regexp.MustCompile(`^[A-Z][A-Z0-9-]{2,}`)
	stepNumber = regexp.MustCompile(`^(\d{1,2})\s+\S`)
)

func isPseudoLine(r row) bool {
	return pseudoWord.MatchString(strings.ToLower(r.text)) || pseudoHead.MatchString(r.text) ||
		strings.ContainsAny(r.text, "←〈⟨⟪") || strings.Contains(r.text, ":=")
}

// hasCues is true when at least this share of the rows look like steps.
func hasCues(rows []row, share float64) bool {
	cues := 0
	for _, r := range rows {
		if isPseudoLine(r) {
			cues++
		}
	}
	return float64(cues) >= share*float64(len(rows))
}

// pseudocode finds short, indented rows that look like steps.
func (c *pageConverter) pseudocode(rows []row) int {
	previous := c.last()
	if !isPseudoLine(rows[0]) || previous != nil && c.continuesParagraph(*previous, rows[0]) {
		return 0
	}
	used := c.countShort(rows)
	if used < 3 || !hasCues(rows[:used], 0.4) {
		return 0
	}
	c.addPseudocode(rows[:used])
	return used
}

func (c *pageConverter) countShort(rows []row) int {
	used := 0
	for used < len(rows) && c.isShort(rows[used]) {
		if used > 0 && rows[used].baseline-rows[used-1].baseline >= 1.6*c.book.lineSpacing {
			break
		}
		used++
	}
	return used
}

func (c *pageConverter) isShort(r row) bool {
	width := c.margins.right - c.margins.left
	return r.box.x1 < c.margins.right-0.08*width && !c.isCaption(r)
}

// numberedSteps finds an algorithm with line numbers, with or without its name above.
func (c *pageConverter) numberedSteps(rows []row) int {
	start := 0
	if stepOf(rows[0]) == 0 && allCaps.MatchString(rows[0].text) {
		start = 1
	}
	used, steps := c.countNumbered(rows, start)
	if steps < 3 || !hasCues(rows[:used], 0.2) {
		return 0
	}
	c.addPseudocode(rows[:used])
	return used
}

// countNumbered returns the end of the algorithm and how many numbered steps it has.
func (c *pageConverter) countNumbered(rows []row, start int) (used, steps int) {
	if start >= len(rows) || stepOf(rows[start]) == 0 {
		return start, 0
	}
	first := stepOf(rows[start])
	for used = start; used < len(rows); used++ {
		if used > 0 && rows[used].baseline-rows[used-1].baseline > 1.8*c.book.lineSpacing {
			break
		}
		if stepOf(rows[used]) == first+steps {
			steps++
		} else if !c.isInsideStep(rows[used]) {
			break
		}
	}
	return used, steps
}

func stepOf(r row) int {
	match := stepNumber.FindStringSubmatch(r.text)
	if match == nil {
		return 0
	}
	return number(match[1])
}

// isInsideStep is true for the second line of a long step.
func (c *pageConverter) isInsideStep(r row) bool {
	return stepOf(r) == 0 && r.left > c.margins.left+1.5*c.book.bodySize
}

// addPseudocode shows two algorithms side by side as they are printed, because their lines would mix.
func (c *pageConverter) addPseudocode(rows []row) {
	split := 0
	for _, r := range rows {
		if hasWideGap(r) {
			split++
		}
	}
	if hasUnknown(rows) || split >= 2 {
		c.addPrinted(rows)
		return
	}
	c.addListing(rows, true)
}

func (c *pageConverter) heading(rows []row) int {
	first := rows[0]
	title := c.takeTitle(first.text)
	if title == nil && !c.looksLikeHeading(rows) || isTooLong(first) {
		return 0
	}
	used := 1
	if title == nil {
		title, used = c.takeLongTitle(rows)
	}
	d := draft{kind: book.Heading}
	depth := c.depthBySize(first.size)
	if title != nil {
		depth, d.entries = title.depth, []int{title.index}
	}
	d.tag = fmt.Sprintf("h%d", min(depth, 5)+1)
	c.start(d, first)
	for _, r := range rows[1:used] {
		c.appendRow(c.last(), r)
	}
	return used
}

// takeLongTitle joins the rows of a heading until they are a title in the contents. It also returns how many rows it joined.
func (c *pageConverter) takeLongTitle(rows []row) (title *titleEntry, used int) {
	text := rows[0].text
	for used = 1; title == nil && used < len(rows) && continuesHeading(rows[used-1], rows[used]); used++ {
		text += " " + rows[used].text
		title = c.takeTitle(text)
	}
	return title, used
}

// isTooLong also finds a formula, because it can be as large as a heading.
func isTooLong(r row) bool { return len(r.text) > 160 || r.mathShare() > 0.5 }

func continuesHeading(previous, next row) bool {
	return next.size == previous.size && next.baseline-previous.baseline < 1.6*previous.size && next.mainFont() == previous.mainFont()
}

// takeTitle returns the contents entry with this title, or nil. Each entry is found once.
func (c *pageConverter) takeTitle(text string) *titleEntry {
	key := squash(text)
	found := c.titles[key]
	if len(found) == 0 {
		return nil
	}
	c.titles[key] = found[1:]
	return &found[0]
}

func (c *pageConverter) looksLikeHeading(rows []row) bool {
	first := rows[0]
	if first.size >= 1.12*c.book.bodySize && wordCount(first.text, 1) > 0 {
		return true
	}
	return first.isBold() && !first.isFixed() && c.standsAlone(rows)
}

// standsAlone checks that a bold row is a heading and not the start of a paragraph.
func (c *pageConverter) standsAlone(rows []row) bool {
	if len(rows) < 2 || !c.isShort(rows[0]) || wordCount(rows[0].text, 2) == 0 {
		return false
	}
	return !rows[1].isBold() && rows[1].baseline-rows[0].baseline > 1.1*c.book.lineSpacing
}

func (c *pageConverter) depthBySize(size float64) int {
	switch ratio := size / c.book.bodySize; {
	case ratio > 1.7:
		return 0
	case ratio > 1.35:
		return 1
	}
	return 2
}

// formula finds a formula on its own line and shows it as it is printed.
func (c *pageConverter) formula(rows []row) int {
	if !c.isFormulaRow(rows[0]) || c.endsSentenceOf(rows[0]) {
		return 0
	}
	region, used := rows[0].box, 1
	for used < len(rows) && c.continuesFormula(region, rows[used]) {
		region = region.union(rows[used].box)
		used++
	}
	c.formulas++
	c.addPicture(c.wholeFormula(region), "Formula")
	return used
}

// endsSentenceOf is true for the last, short line of an indented paragraph.
func (c *pageConverter) endsSentenceOf(r row) bool {
	previous := c.last()
	if previous == nil || previous.kind != book.Text || !c.continuesParagraph(*previous, r) {
		return false
	}
	return math.Abs(previous.lastRow().left-r.left) < 3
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
	indented := r.box.x0 > c.margins.left+1.2*c.book.bodySize
	return indented && !r.isFixed() && r.mathShare() >= 0.3 && wordCount(r.text, 4) <= 3
}

func (c *pageConverter) continuesFormula(region rect, r row) bool {
	touches := r.box.y0 < region.y1+0.8*c.book.bodySize
	return touches && wordCount(r.text, 4) <= 3 && r.box.x0 > c.margins.left+3 ||
		c.isFormulaRow(r) && r.box.y0 < region.y1+0.9*c.book.bodySize
}
