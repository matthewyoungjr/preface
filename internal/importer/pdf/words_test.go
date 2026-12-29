package pdf

import (
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
)

func TestFindWords(t *testing.T) {
	path := writePDF(t,
		new(sheet).lines(500, prose...).lines(100,
			"She walked down to the pier with the letter in her hand and she looked for",
			"the boat that would take her over the bay before the weath-"),
		new(sheet).lines(500, "er turned, as it always did in that season of the year when the wind came", "from the north.").lines(400, prose...))
	result, _ := convertFile(t, path)
	file, err := engine.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	blocks := blocksOf(result)

	var pages [2]string
	for i := range pages {
		words, err := file.FindWords(i+1, blocks)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range words {
			pages[i] += w.Text
			if text := []rune(blocks[w.Block].Text); string(text[w.Start:w.Start+len([]rune(w.Text))]) != w.Text {
				t.Errorf("%q is not at %d in block %d", w.Text, w.Start, w.Block)
			}
			if w.Left < 0.12 || w.Left+w.Width > 1 || w.Top < 0.15 || w.Top > 0.9 || w.Width <= 0 {
				t.Errorf("%q has a wrong place: %+v", w.Text, w)
			}
		}
	}
	if !strings.HasSuffix(pages[0], "before the weath") || !strings.HasPrefix(pages[1], "er turned") {
		t.Errorf("page 1 ends with %q, page 2 starts with %q", pages[0][len(pages[0])-20:], pages[1][:20])
	}
}

func TestFindWordsLeavesAForbiddenTextUnread(t *testing.T) {
	file, err := engine.Open("../../../testdata/books/no-copy.pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	words, err := file.FindWords(1, []book.Block{{Kind: book.Image, Page: 1}})
	if err != nil || len(words) != 0 {
		t.Errorf("got %v, %v", words, err)
	}
}
