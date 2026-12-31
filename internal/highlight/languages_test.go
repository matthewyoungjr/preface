package highlight

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/matthewyoungjr/preface/internal/book"
)

const (
	publicListings = "testdata/listings"
	// Listings from books are not in the repository. The tests also pass without this folder.
	privateListings = "../../trial-books/listings"
	notCode         = "output"
	unknownCode     = "other"
	// No colour is better than a wrong one.
	mostWrong = 0.02
)

type listing struct {
	language, half, source, code string
}

func (l listing) isShort() bool { return strings.Count(l.code, "\n") < 4 }

// label is what the reader must show for the listing. It is empty for plain text.
func (l listing) label() string {
	if l.language == notCode || l.language == unknownCode {
		return ""
	}
	return labelOf(lexers.Get(l.language))
}

// readListings returns the listings of a folder by language.
func readListings(t *testing.T, folder string) map[string][]listing {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(folder, "*.txt"))
	if err != nil {
		t.Fatal(err)
	}
	listings := map[string][]listing{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		language := strings.TrimSuffix(filepath.Base(file), ".txt")
		for _, part := range strings.Split("\n"+string(content), "\n%%%% ")[1:] {
			head, code, _ := strings.Cut(part, "\n")
			fields := strings.Split(head, " | ")
			listings[language] = append(listings[language], listing{language, fields[0], fields[2], code})
		}
	}
	return listings
}

// colored returns the label of each listing, when they are together in one book.
func colored(listings []listing) []string {
	blocks := make([]book.Block, len(listings))
	for i, l := range listings {
		blocks[i] = book.Block{Kind: book.Code, Text: l.code, HTML: "<pre><code></code></pre>"}
	}
	b := book.Book{Sections: []book.Section{{Blocks: blocks}}}
	Color(&b)
	labels := make([]string, len(listings))
	for i, block := range b.Sections[0].Blocks {
		labels[i] = block.Language
	}
	return labels
}

// result counts the listings with the right label, without one, and with a wrong one.
type result struct{ right, plain, wrong int }

func (r *result) add(got, want string) {
	switch got {
	case want:
		r.right++
	case "":
		r.plain++
	default:
		r.wrong++
	}
}

func (r result) String() string { return fmt.Sprintf("%5d %5d %5d", r.right, r.plain, r.wrong) }

// wrongShare is a part of all listings, from 0 to 1.
func (r result) wrongShare() float64 { return float64(r.wrong) / float64(r.right+r.plain+r.wrong) }

// measurement has the results of one language: each listing alone, in a book with others, and the short ones in that book.
type measurement struct{ alone, inBook, short result }

func (m *measurement) add(l listing, alone, inBook string) {
	m.alone.add(alone, l.label())
	m.inBook.add(inBook, l.label())
	if l.isShort() {
		m.short.add(inBook, l.label())
	}
}

// measure logs a table and every mistake for one half of the listings.
// The book of a language has all its listings, and some output.
func measure(t *testing.T, listings map[string][]listing, half string) measurement {
	t.Helper()
	inHalf := func(language string) []listing {
		return slices.DeleteFunc(slices.Clone(listings[language]), func(l listing) bool { return l.half != half })
	}
	output := inHalf(notCode)
	languages := make([]string, 0, len(listings))
	for language := range listings {
		languages = append(languages, language)
	}
	slices.Sort(languages)

	var total measurement
	var table, mistakes strings.Builder
	for _, language := range languages {
		var m measurement
		own := inHalf(language)
		inBook := colored(append(slices.Clone(own), output[:min(10, len(output))]...))
		for i, l := range own {
			alone := colored([]listing{l})[0]
			m.add(l, alone, inBook[i])
			total.add(l, alone, inBook[i])
			if wrong := []string{"", l.label()}; !slices.Contains(wrong, alone) || !slices.Contains(wrong, inBook[i]) {
				fmt.Fprintf(&mistakes, "%s, alone %q, in a book %q: %s\n%s\n\n", language, alone, inBook[i], l.source, l.code)
			}
		}
		fmt.Fprintf(&table, "%-12s %s | %s | %s\n", language, m.alone, m.inBook, m.short)
	}
	t.Logf("%s\n%-12s %-17s | %-17s | %-17s\n%-12s %s\n%s%-12s %s | %s | %s\n\n%s", half,
		"", "alone", "in a book", "2 to 4 lines", "", strings.Repeat("right plain wrong | ", 3), table.String(),
		"all", total.alone, total.inBook, total.short, mistakes.String())
	return total
}

func TestLanguagesOfRealListings(t *testing.T) {
	for _, folder := range []string{publicListings, privateListings} {
		listings := readListings(t, folder)
		for _, half := range []string{"rules", "check"} {
			t.Run(filepath.Base(filepath.Dir(folder))+"/"+half, func(t *testing.T) {
				if len(listings) == 0 {
					t.Skip("this folder is not on this computer")
				}
				total := measure(t, listings, half)
				for name, r := range map[string]result{"alone": total.alone, "in a book": total.inBook, "2 to 4 lines": total.short} {
					if r.wrongShare() >= mostWrong {
						t.Errorf("%s: %.1f percent of the languages are wrong", name, r.wrongShare()*100)
					}
				}
			})
		}
	}
}
