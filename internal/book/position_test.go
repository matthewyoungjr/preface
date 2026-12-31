package book

import (
	"strings"
	"testing"
)

func section(id string, texts ...string) Section {
	s := Section{ID: id}
	for _, text := range texts {
		s.Blocks = append(s.Blocks, Block{Kind: Text, Text: text})
	}
	return s
}

func TestNewPosition(t *testing.T) {
	long := strings.Repeat("é", 200)
	s := section("s", "Größe 🙂 matters", long)
	tests := []struct {
		name          string
		block, offset int
		want          Position
	}{
		{"offset counts code points", 0, 6, Position{"s", 0, 6, "🙂 matters"}},
		{"long quote is cut", 1, 10, Position{"s", 1, 10, strings.Repeat("é", quoteLength)}},
		{"offset past the end", 0, 99, Position{"s", 0, 15, ""}},
		{"block past the end", 7, 199, Position{"s", 1, 199, "é"}},
		{"negative values", -1, -1, Position{"s", 0, 0, "Größe 🙂 matters"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NewPosition(s, test.block, test.offset); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
	if got := NewPosition(Section{ID: "empty"}, 3, 3); got != (Position{SectionID: "empty"}) {
		t.Errorf("empty section: got %+v", got)
	}
}

func TestFind(t *testing.T) {
	b := Book{Sections: []Section{
		section("one", "The start.", "Yes. Go on.", "A 🙂 middle.", "Yes. The end."),
		section("two", "Second start.", "Only here."),
	}}
	tests := []struct {
		name  string
		saved Position
		want  Position
	}{
		{"same place", Position{"one", 2, 4, "middle."}, Position{"one", 2, 4, "middle."}},
		{"empty quote at a valid place", Position{"one", 1, 0, ""}, Position{"one", 1, 0, ""}},
		{"moved in the section", Position{"one", 0, 0, "middle."}, Position{"one", 2, 4, "middle."}},
		{"closest repeat wins", Position{"one", 9, 0, "Yes."}, Position{"one", 3, 0, "Yes."}},
		{"moved to another section", Position{"one", 1, 0, "Only"}, Position{"two", 1, 0, "Only"}},
		{"section is gone", Position{"old", 1, 0, "Only"}, Position{"two", 1, 0, "Only"}},
		{"quote is gone", Position{"two", 1, 0, "Lost"}, Position{"two", 0, 0, "Second start."}},
		{"all is gone", Position{"old", 1, 0, "Lost"}, Position{"one", 0, 0, "The start."}},
		{"bad block, no quote", Position{"two", -4, 0, ""}, Position{"two", 0, 0, "Second start."}},
		{"bad offset", Position{"two", 1, 99, "Only"}, Position{"two", 1, 0, "Only"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := b.Find(test.saved); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
	if got := (Book{}).Find(Position{SectionID: "one"}); got != (Position{}) {
		t.Errorf("empty book: got %+v", got)
	}
}

func TestCharCountLeavesNotesOut(t *testing.T) {
	s := section("s", "añb", "cd")
	s.Blocks = append(s.Blocks, Block{Kind: Note, Text: "a note"})
	b := Book{Sections: []Section{s, section("t", "e")}}
	if got := b.CharCount(); got != 6 {
		t.Errorf("got %d, want 6", got)
	}
}

func TestFindFromUsesThePrintedPage(t *testing.T) {
	text := func(page int, text string) Block { return Block{Kind: Text, Page: page, Text: text} }
	old := Book{Sections: []Section{{ID: "s", Blocks: []Block{
		text(1, "Example"), text(2, "Example"), {Kind: Image, Page: 2}, {Kind: Image, Page: 3},
		text(4, "Example"), text(4, "Example"), text(5, "Only here"), text(6, "Gone"),
	}}}}
	next := Book{Sections: []Section{{ID: "s", Blocks: []Block{
		text(1, "Example"), text(2, "Example"), {Kind: Code, Page: 2, Text: "a"}, {Kind: Code, Page: 2, Text: "b"},
		{Kind: Code, Page: 3, Text: "c"}, {Kind: Code, Page: 3, Text: "d"}, text(3, "Example"),
		text(4, "One Example"), text(4, "Only here"), text(6, "New"),
	}}}}
	tests := map[string]struct{ block, want, offset int }{
		"same place":                     {1, 1, 0},
		"repeated text on its page":      {4, 7, 4},
		"text that moved to a near page": {6, 8, 0},
		"picture that is now text":       {3, 4, 0},
		"text that is gone":              {7, 9, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := next.FindFrom(old, NewPosition(old.Sections[0], test.block, 0))
			if got.Block != test.want || got.Offset != test.offset {
				t.Errorf("got %+v, want block %d", got, test.want)
			}
		})
	}
}
