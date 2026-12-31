package book

import "testing"

// pageSection puts every block on the printed page after the one before it.
func pageSection(id string, texts ...string) Section {
	s := section(id, texts...)
	for i := range s.Blocks {
		s.Blocks[i].Page = i + 1
	}
	return s
}

func TestFinder(t *testing.T) {
	long := "The first words of a long highlight are here. "
	end := " And here are the last words of the same highlight."
	old := Book{Sections: []Section{pageSection("s",
		"get err now, set err then",
		"1  open(file)\n2  read(file)\n3  close(file)",
		long+"One."+end,
		"7  twice()",
		"gone",
		"filler",
		"far away",
	)}}
	next := Book{Sections: []Section{pageSection("s",
		"New. get err now, set err then",
		"open(file)\nread(file)\nclose(file)",
		long+"One. The sentence that was lost."+end,
		"twice() and twice()",
		"",
		"",
		"far away",
		"",
		"gone",
	)}}
	tests := []struct {
		name            string
		block, from, to int
		want            string
		at              int
		ok              bool
	}{
		{"same text around it", 0, 17, 20, "err", 22, true},
		{"line numbers", 1, 0, 43, "open(file)\nread(file)\nclose(file)", 0, true},
		{"from the middle of a line", 1, 3, 27, "open(file)\nread(file)", 0, true},
		{"start and end", 2, 0, 101, long + "One. The sentence that was lost." + end, 0, true},
		{"two places", 3, 0, 10, "7  twice()", 0, false},
		{"only far away", 4, 0, 4, "gone", 0, false},
		{"unchanged", 6, 0, 8, "far away", 0, true},
	}
	finder := NewFinder(old, next)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			saved, _ := NewPassage(old.Sections[0], Passage{StartBlock: test.block, StartOffset: test.from, EndBlock: test.block, EndOffset: test.to})
			got, ok := finder.Find(saved)
			if got.Quote != test.want || got.StartOffset != test.at || ok != test.ok {
				t.Errorf("got %+v, %v", got, ok)
			}
		})
	}
}

func TestIndexAll(t *testing.T) {
	if got := indexAll("🙂aaa", "aa"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("got %v", got)
	}
}
