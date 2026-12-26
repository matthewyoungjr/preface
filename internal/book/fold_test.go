package book

import (
	"reflect"
	"testing"
)

func TestFindAll(t *testing.T) {
	tests := []struct {
		name, text, words string
		want              []string
	}{
		{"inside a word", "x := ReadUint16(b)", "Uint", []string{"Uint"}},
		{"accents and capitals", "Une résignation, RÉSIGNATION", "resign", []string{"résign", "RÉSIGN"}},
		{"accents in the query", "resume", "Résumé", []string{"resume"}},
		{"accent after its letter", "de\u0301ja\u0300 vu", "déjà", []string{"de\u0301ja"}},
		{"Greek", "Το Ωμέγα", "ωμεγα", []string{"Ωμέγα"}},
		{"over a line break", "the 🙂\n\t pier", "THE 🙂 pier", []string{"the 🙂\n\t pier"}},
		{"quotes and hyphens", "it’s “well‑known”", `it's "well-known"`, []string{"it’s “well‑known”"}},
		{"soft hyphen", "har\u00adbour", "harbour", []string{"har\u00adbour"}},
		{"ligature", "ﬁnal", "fin", []string{"ﬁn"}},
		{"one letter", "a b A", "a", []string{"a", "A"}},
		{"no overlap", "aaaaa", "aa", []string{"aa", "aa"}},
		{"nothing", "text", "zz", nil},
		{"no words", "text", " \u0301", nil},
		{"words are longer", "te", "text", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, at := range FindAll(test.text, test.words) {
				got = append(got, string([]rune(test.text)[at[0]:at[1]]))
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %q", got)
			}
		})
	}
}
