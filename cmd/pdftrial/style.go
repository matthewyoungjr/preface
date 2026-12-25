package main

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// style holds what is normal in this document. Everything else is judged against it.
type style struct {
	bodySize    float64
	lineSpacing float64
	mathFonts   map[string]bool
	words       map[string]int
	advances    map[string]float64
	// usual holds the margins of even and odd pages, for pages without prose.
	usual map[pageSide]margins
}

type pageSide struct {
	odd    bool
	column int
}

type margins struct{ left, right float64 }

func measureStyle(pages []*page) style {
	s := style{words: map[string]int{}}
	sizes, spacings := map[float64]int{}, map[float64]int{}
	for _, p := range pages {
		for i, r := range p.rows {
			if !r.isFixed() {
				sizes[r.size] += len(r.glyphs)
			}
			if i > 0 && p.rows[i-1].column == r.column && p.rows[i-1].size == r.size && !r.isFixed() {
				spacings[math.Round((r.baseline-p.rows[i-1].baseline)*2)/2]++
			}
			for word := range strings.FieldsSeq(r.plain()) {
				s.words[bareWord(word)]++
			}
		}
	}
	s.bodySize = mostCommon(sizes)
	s.lineSpacing = mostCommon(spacings)
	s.mathFonts = findMathFonts(pages)
	s.advances = findAdvances(pages)
	s.usual = s.usualMargins(pages)
	return s
}

func bareWord(word string) string {
	return strings.ToLower(strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }))
}

var mathName = regexp.MustCompile(`CMMI|CMSY|CMEX|CMBSY|MSAM|MSBM|EUFM|EURM|MTEX|MTSY|MTMI|(?i)math|symbol`)

// findMathFonts uses the name, or else the letters: a formula font almost never spells a word.
func findMathFonts(pages []*page) map[string]bool {
	letters, inWords := map[string]int{}, map[string]int{}
	for _, p := range pages {
		countLetterRuns(p.glyphs, letters, inWords)
	}
	found := map[string]bool{}
	for font, count := range letters {
		rare := count >= 30 && float64(inWords[font]) < 0.15*float64(count)
		found[font] = !fixedName.MatchString(font) && (mathName.MatchString(font) || rare)
	}
	return found
}

// countLetterRuns counts the letters of each font, and those in runs of four or more.
func countLetterRuns(glyphs []glyph, letters, inWords map[string]int) {
	run, font := 0, ""
	end := func() {
		letters[font] += run
		if run >= 4 {
			inWords[font] += run
		}
		run = 0
	}
	for _, g := range glyphs {
		isLetter := len(g.text) == 1 && unicode.IsLetter(rune(g.text[0]))
		if g.font != font || !isLetter {
			end()
			font = g.font
		}
		if isLetter {
			run++
		}
	}
	end()
}

const mathSymbols = "∑∏∫√∞≤≥≠≈≡∈∉⊆⊂∪∩∀∃∂∇±×÷→⇒⇔⌊⌋⌈⌉⟨⟩∧∨¬∘·∅∝ΘΩ"

func (s style) isMath(g glyph) bool {
	return s.mathFonts[g.font] || strings.ContainsAny(g.text, mathSymbols)
}

// findAdvances measures the width of one character cell for every fixed-width font and size.
func findAdvances(pages []*page) map[string]float64 {
	steps := map[string][]float64{}
	for _, p := range pages {
		for i := 1; i < len(p.glyphs); i++ {
			a, b := p.glyphs[i-1], p.glyphs[i]
			if b.fixed && cell(a) == cell(b) && !isBlank(a) && !isBlank(b) && a.baseline == b.baseline && b.x > a.x {
				steps[cell(b)] = append(steps[cell(b)], b.x-a.x)
			}
		}
	}
	advances := map[string]float64{}
	for key, values := range steps {
		advances[key] = median(values)
	}
	return advances
}

func cell(g glyph) string {
	return g.font + " " + strings.Repeat("|", int(math.Round(g.size*4)))
}

func (s style) usualMargins(pages []*page) map[pageSide]margins {
	rows := map[pageSide][]row{}
	for _, p := range pages {
		for _, r := range p.rows {
			side := pageSide{p.number%2 == 1, r.column}
			rows[side] = append(rows[side], r)
		}
	}
	usual := map[pageSide]margins{}
	for side, all := range rows {
		usual[side], _ = s.proseMargins(all)
	}
	return usual
}

// measureMargins uses the prose rows of a column, or else what is usual for this side of the book.
func (s style) measureMargins(rows []row, side pageSide) margins {
	if found, ok := s.proseMargins(rows); ok {
		return found
	}
	return s.usual[side]
}

func (s style) proseMargins(rows []row) (margins, bool) {
	left, right := map[float64]int{}, map[float64]int{}
	for _, r := range rows {
		if !r.isFixed() && wordCount(r.plain(), 3) >= 5 && math.Abs(r.size-s.bodySize) <= 1 {
			left[math.Round(r.left()*2)/2]++
			right[math.Round(r.box.x1/2)*2]++
		}
	}
	if len(left) > 0 && len(rows) > 0 {
		return margins{mostCommon(left), mostCommon(right)}, true
	}
	m := margins{math.Inf(1), math.Inf(-1)}
	for _, r := range rows {
		m = margins{min(m.left, r.box.x0), max(m.right, r.box.x1)}
	}
	return m, false
}

// markFixedFonts measures the spacing, because many files do not flag their code fonts.
// In a fixed-width font, a narrow letter takes as much room as a wide one.
func markFixedFonts(pages []*page) {
	narrow := letterSteps(pages, "iljtI.,:;'|")
	wide := letterSteps(pages, "mwMWoOGDN")
	fixed := map[string]bool{}
	for font := range narrow {
		if len(narrow[font]) >= 5 && len(wide[font]) >= 5 {
			fixed[font] = math.Abs(median(narrow[font])-median(wide[font])) < 0.02
		}
	}
	for _, p := range pages {
		for i := range p.glyphs {
			p.glyphs[i].fixed = p.glyphs[i].fixed || fixed[p.glyphs[i].font]
		}
	}
}

// letterSteps measures the way from each of the given letters to the next one, per font.
func letterSteps(pages []*page, letters string) map[string][]float64 {
	steps := map[string][]float64{}
	for _, p := range pages {
		for i := 1; i < len(p.glyphs); i++ {
			a, b := p.glyphs[i-1], p.glyphs[i]
			if strings.Contains(letters, a.text) && areNeighbours(a, b) {
				steps[a.font] = append(steps[a.font], (b.x-a.x)/a.size)
			}
		}
	}
	return steps
}

func areNeighbours(a, b glyph) bool {
	sameStyle := a.font == b.font && a.size == b.size && a.size > 0
	return sameStyle && a.baseline == b.baseline && !isBlank(a) && !isBlank(b)
}

func median(values []float64) float64 {
	slices.Sort(values)
	return values[len(values)/2]
}
