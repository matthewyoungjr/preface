package book

import "testing"

func TestNewPassage(t *testing.T) {
	s := section("s", "Größe 🙂 matters. ", "A note.", " Second one.", "")
	s.Blocks[1].Kind = Note
	tests := []struct {
		name string
		in   Passage
		want Passage
		ok   bool
	}{
		{"in one block", Passage{StartOffset: 6, EndOffset: 7}, Passage{"s", 0, 6, 0, 7, "🙂"}, true},
		{"spaces around it", Passage{StartOffset: 5, EndOffset: 8}, Passage{"s", 0, 6, 0, 7, "🙂"}, true},
		{"over a note", Passage{StartOffset: 8, EndBlock: 2, EndOffset: 7}, Passage{"s", 0, 8, 2, 7, "matters.\nSecond"}, true},
		{"ends in an empty block", Passage{StartBlock: 2, StartOffset: 8, EndBlock: 9, EndOffset: 9}, Passage{"s", 2, 8, 2, 12, "one."}, true},
		{"only spaces", Passage{StartOffset: 5, EndOffset: 6}, Passage{}, false},
		{"end before start", Passage{StartOffset: 9, EndOffset: 2}, Passage{}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := NewPassage(s, test.in)
			if ok != test.ok || ok && got != test.want {
				t.Errorf("got %+v, %v", got, ok)
			}
		})
	}
}

func TestFindPassage(t *testing.T) {
	b := Book{Sections: []Section{
		section("one", "Go on. Go on.", "A well-known way", "to do it."),
		section("two", "Go on.", "Only here."),
	}}
	tests := []struct {
		name  string
		saved Passage
		want  Passage
		ok    bool
	}{
		{"same place", Passage{"one", 0, 7, 0, 13, "Go on."}, Passage{"one", 0, 7, 0, 13, "Go on."}, true},
		{"closest block", Passage{"one", 5, 0, 5, 6, "Go on."}, Passage{"one", 0, 0, 0, 6, "Go on."}, true},
		{"blocks split again", Passage{"one", 1, 2, 1, 23, "wellknown way to do it."}, Passage{"one", 1, 2, 2, 9, "well-known way\nto do it."}, true},
		{"another section", Passage{"one", 1, 0, 1, 4, "Only"}, Passage{"two", 1, 0, 1, 4, "Only"}, true},
		{"section is gone", Passage{"old", 1, 0, 1, 4, "Only"}, Passage{"two", 1, 0, 1, 4, "Only"}, true},
		{"text is gone", Passage{"one", 1, 0, 1, 4, "Lost"}, Passage{"one", 1, 0, 1, 4, "Lost"}, false},
		{"no text", Passage{"old", 0, 0, 0, 0, ""}, Passage{"old", 0, 0, 0, 0, ""}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, ok := b.FindPassage(test.saved); got != test.want || ok != test.ok {
				t.Errorf("got %+v, %v", got, ok)
			}
		})
	}
}
