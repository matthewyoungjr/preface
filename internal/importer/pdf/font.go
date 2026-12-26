package pdf

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// font collects what the first pass learns about one font of the file.
// The second pass reads the result: fixed, broken, math and advances.
type font struct {
	name                              string
	fixed, italic, bold, broken, math bool

	narrow, wide []float64
	steps        map[int][]float64
	advances     map[int]float64
	// letters counts all letters. inWords counts those in runs of four or more.
	letters, inWords int
	glyphs, unknown  int
	hasControl       bool
}

const maxSamples = 500

var (
	fixedName = regexp.MustCompile(`(?i)mono|courier|consol|cmtt|lmtt|typewriter|menlo|hack-`)
	boldName  = regexp.MustCompile(`(?i)bold|cmbx|-medi|black|demi|heavy`)
	mathName  = regexp.MustCompile(`CMMI|CMSY|CMEX|CMBSY|MSAM|MSBM|EUFM|EURM|MTEX|MTSY|MTMI|(?i)math|symbol`)
)

func newFont(name string, flags int) *font {
	const fixedPitch, italic, forceBold = 1, 1 << 6, 1 << 18
	return &font{
		name:   name,
		fixed:  flags&fixedPitch != 0 || fixedName.MatchString(name),
		italic: flags&italic != 0,
		bold:   flags&forceBold != 0 || boldName.MatchString(name),
		steps:  map[int][]float64{},
	}
}

// study adds the glyphs of a page to what is known about their fonts.
func study(glyphs []glyph) {
	countLetterRuns(glyphs)
	for i, g := range glyphs {
		if isBlank(g) {
			continue
		}
		g.font.glyphs++
		if g.broken {
			g.font.unknown++
		} else if hasControl(g.text) {
			g.font.hasControl = true
		}
		if i > 0 && areNeighbours(glyphs[i-1], g) {
			g.font.measure(glyphs[i-1], g.x-glyphs[i-1].x)
		}
	}
}

func areNeighbours(a, b glyph) bool {
	sameStyle := a.font == b.font && a.size == b.size && a.size > 0
	return sameStyle && a.baseline == b.baseline && !isBlank(a) && b.x > a.x
}

func (f *font) measure(g glyph, step float64) {
	switch {
	case strings.Contains("iljtI.,:;'|", g.text):
		f.narrow = addSample(f.narrow, step/g.size)
	case strings.Contains("mwMWoOGDN", g.text):
		f.wide = addSample(f.wide, step/g.size)
	}
	f.steps[sizeKey(g.size)] = addSample(f.steps[sizeKey(g.size)], step)
}

func addSample(samples []float64, value float64) []float64 {
	if len(samples) == maxSamples {
		return samples
	}
	return append(samples, value)
}

func sizeKey(size float64) int { return int(math.Round(size * 4)) }

// advance is the width of one character cell of a fixed-width font, or 0.
func (f *font) advance(size float64) float64 { return f.advances[sizeKey(size)] }

// decide draws the conclusions after the last page.
func (f *font) decide() {
	f.fixed = f.fixed || f.hasEqualWidths()
	f.math = !f.fixed && (mathName.MatchString(f.name) || f.rarelySpellsWords())
	// A sound font never returns control characters. If one does, no symbol of that font can be trusted.
	f.broken = f.hasControl && f.name != ""
	if f.broken {
		f.unknown = f.glyphs
	}
	f.advances = map[int]float64{}
	for size, steps := range f.steps {
		f.advances[size] = median(steps)
	}
	f.narrow, f.wide, f.steps = nil, nil, nil
}

// hasEqualWidths is true when a narrow letter takes as much room as a wide one. Many files do not flag their code fonts.
func (f *font) hasEqualWidths() bool {
	const fewest = 5
	return len(f.narrow) >= fewest && len(f.wide) >= fewest && math.Abs(median(f.narrow)-median(f.wide)) < 0.02
}

// rarelySpellsWords finds a formula font.
func (f *font) rarelySpellsWords() bool {
	return f.letters >= 30 && float64(f.inWords) < 0.15*float64(f.letters)
}

func countLetterRuns(glyphs []glyph) {
	run := 0
	var current *font
	end := func() {
		if current != nil {
			current.letters += run
			if run >= 4 {
				current.inWords += run
			}
		}
		run = 0
	}
	for _, g := range glyphs {
		isLetter := len(g.text) == 1 && unicode.IsLetter(rune(g.text[0]))
		if g.font != current || !isLetter {
			end()
			current = g.font
		}
		if isLetter {
			run++
		}
	}
	end()
}

func median(values []float64) float64 {
	slices.Sort(values)
	return values[len(values)/2]
}
