package pdf

import (
	"regexp"
	"strings"
	"unicode"
)

// TeX symbol fonts often come without a map to Unicode. PDFium then returns the raw code,
// so "not equal" reads as "6=" and "floor of n" as "bnc". The codes of these fonts are fixed.
var texSymbols = []struct {
	font  *regexp.Regexp
	codes map[string]string
}{
	{regexp.MustCompile(`CMSY|CMBSY|Symbol-\d+$`), map[string]string{
		"6": slash, "b": "⌊", "c": "⌋", "d": "⌈", "e": "⌉", "0": "′", "p": "√", "\\": "∩", "f": "{", "g": "}", "j": "|", "h": "⟨", "i": "⟩",
	}},
	{regexp.MustCompile(`^stmary`), map[string]string{"\x00": "←", "\x01": "→"}},
	{regexp.MustCompile(`CMMI|MathItalic`), map[string]string{"`": "ℓ", "?": "⋆"}},
}

// slash is printed over the next sign to negate it.
const slash = "\u0338"

// repairSymbol returns the right character for a glyph without a Unicode map, if its font is known.
func repairSymbol(font, code string) (text string, broken bool) {
	for _, table := range texSymbols {
		if table.font.MatchString(font) {
			if fixed, ok := table.codes[code]; ok {
				return fixed, false
			}
			return code, true
		}
	}
	return code, true
}

// joinNegations turns the slash and the next sign into one character.
func joinNegations(glyphs []glyph) []glyph {
	negated := map[string]string{"=": "≠", "∈": "∉", "≡": "≢", "⊂": "⊄", "⊆": "⊈"}
	var joined []glyph
	for _, g := range glyphs {
		last := len(joined) - 1
		if last >= 0 && joined[last].text == slash {
			if sign, ok := negated[g.text]; ok {
				g.text = sign
				joined[last] = g
				continue
			}
			joined[last].broken = true
		}
		joined = append(joined, g)
	}
	return joined
}

// isUnreadable finds characters that the font maps to a private code, so nobody can read or search them.
func isUnreadable(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return r >= 0xE000 && r <= 0xF8FF || r == unicode.ReplacementChar
	})
}

func hasControl(text string) bool {
	return text != hyphen && strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsControl(r) && !unicode.IsSpace(r)
	})
}

const mathSymbols = "∑∏∫√∞≤≥≠≈≡∈∉⊆⊂∪∩∀∃∂∇±×÷→⇒⇔⌊⌋⌈⌉⟨⟩∧∨¬∘·∅∝ΘΩ"

func isMath(g glyph) bool { return g.font.math || strings.ContainsAny(g.text, mathSymbols) }
