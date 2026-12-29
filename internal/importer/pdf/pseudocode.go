package pdf

import (
	"regexp"
	"strconv"
	"strings"
)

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
	// The pattern allows only a few digits, so this cannot fail.
	step, _ := strconv.Atoi(match[1])
	return step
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
