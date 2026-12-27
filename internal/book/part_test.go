package book

import (
	"slices"
	"testing"
)

func TestPartsAndChapter(t *testing.T) {
	b := Book{
		Sections: []Section{
			{ID: "b-0", Title: "Front", Blocks: []Block{{Kind: Text, Text: "Before."}}},
			{ID: "b-1", Title: "One", Blocks: []Block{
				{Kind: Text, Text: "Read this:"},
				{Kind: Code, Text: "for {\n\tstop()\n}\n", Language: "Go"},
				{Kind: Note, Text: "hidden"},
				{Kind: Text, Text: "Done."},
			}},
		},
		Contents: []ContentsEntry{{Title: "Loops", Section: 1}, {Title: "End", Section: 1, Block: 3}},
	}
	tests := []struct {
		name     string
		selected Passage
		chapter  string
		parts    []Part
	}{
		{"before the first chapter", Passage{EndOffset: 6}, "Front", []Part{{Text: "Before"}}},
		{"text and code", Passage{SectionID: "b-1", StartOffset: 5, EndBlock: 3, EndOffset: 4}, "Loops", []Part{
			{Text: "this:"}, {Text: "for {\n\tstop()\n}", IsCode: true, Language: "Go"}, {Text: "Done"},
		}},
		{"an indented line", Passage{SectionID: "b-1", StartBlock: 1, StartOffset: 7, EndBlock: 1, EndOffset: 13}, "Loops",
			[]Part{{Text: "\tstop()", IsCode: true, Language: "Go"}}},
		{"the middle of a line", Passage{SectionID: "b-1", StartBlock: 1, StartOffset: 3, EndBlock: 1, EndOffset: 5}, "Loops",
			[]Part{{Text: "{", IsCode: true, Language: "Go"}}},
		{"the last block", Passage{SectionID: "b-1", StartBlock: 3, EndBlock: 3, EndOffset: 5}, "End", []Part{{Text: "Done."}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			passage, _ := NewPassage(b.Sections[max(b.sectionIndex(test.selected.SectionID), 0)], test.selected)
			if got := b.ChapterOf(passage); got != test.chapter {
				t.Errorf("chapter %q, want %q", got, test.chapter)
			}
			if got := b.PartsOf(passage); !slices.Equal(got, test.parts) {
				t.Errorf("parts %+v, want %+v", got, test.parts)
			}
		})
	}
}
