package main

import (
	"regexp"
	"unicode"
)

// TeX symbol fonts often come without a map to Unicode. PDFium then returns the raw code,
// so "not equal" reads as "6=" and "floor of n" as "bnc". The codes of these fonts are fixed.
var texSymbols = []struct {
	font  *regexp.Regexp
	codes map[string]string
}{
	{regexp.MustCompile(`CMSY|CMBSY|Symbol-\d+$`), map[string]string{
		"6": "\u0338", "b": "⌊", "c": "⌋", "d": "⌈", "e": "⌉", "0": "′", "p": "√", "\\": "∩", "f": "{", "g": "}", "j": "|", "h": "⟨", "i": "⟩",
	}},
	{regexp.MustCompile(`^stmary`), map[string]string{"\x00": "←", "\x01": "→"}},
	{regexp.MustCompile(`CMMI|MathItalic`), map[string]string{"`": "ℓ", "?": "⋆"}},
}

// repairSymbol returns the right character for a glyph without a Unicode map, if its font is known.
func repairSymbol(font, code string) (string, bool) {
	for _, table := range texSymbols {
		if table.font.MatchString(font) {
			fixed, ok := table.codes[code]
			return fixed, ok
		}
	}
	return "", false
}

// joinNegations turns the slash that TeX prints over the next sign into one character.
func joinNegations(glyphs []glyph) []glyph {
	negated := map[string]string{"=": "≠", "∈": "∉", "≡": "≢", "⊂": "⊄", "⊆": "⊈"}
	var joined []glyph
	for _, g := range glyphs {
		last := len(joined) - 1
		if last >= 0 && joined[last].text == "\u0338" {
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

// markBrokenFonts finds fonts with a wrong character map that the file declares as correct.
// A sound font never returns control characters. If one does, no symbol of that font can be trusted.
func markBrokenFonts(pages []*page) {
	broken := map[string]bool{}
	for _, p := range pages {
		for _, g := range p.glyphs {
			if !g.broken && hasControl(g.text) {
				broken[g.font] = true
			}
		}
	}
	delete(broken, "")
	for _, p := range pages {
		for i := range p.glyphs {
			p.glyphs[i].broken = p.glyphs[i].broken || broken[p.glyphs[i].font] && !isBlank(p.glyphs[i])
		}
	}
}

// hasControl ignores the marker that PDFium uses for a hyphen at the end of a line.
func hasControl(text string) bool {
	for _, r := range text {
		if unicode.IsControl(r) && !unicode.IsSpace(r) && r != '\x02' {
			return true
		}
	}
	return false
}
