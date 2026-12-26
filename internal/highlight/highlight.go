// Package highlight detects the language of code blocks, colours them and marks their lines.
package highlight

import (
	"html"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"bookreader/internal/book"
)

// Colour names the language of every code block and marks its parts with classes. The text does not change.
func Colour(b *book.Book) {
	var listings []*book.Block
	for i := range b.Sections {
		for j := range b.Sections[i].Blocks {
			if block := &b.Sections[i].Blocks[j]; block.Kind == book.Code {
				listings = append(listings, block)
			}
		}
	}
	languages := languagesOf(listings)
	for i, block := range listings {
		colour(block, languages[i])
		block.HTML = markLines(block.HTML)
	}
}

// languagesOf prefers what the book says, then what the listing shows, then the main language of the book.
func languagesOf(listings []*book.Block) []string {
	languages := make([]string, len(listings))
	counts, known := map[string]int{}, 0
	for i, block := range listings {
		languages[i] = block.Language
		if languages[i] == "" {
			languages[i] = detect(block.Text)
		}
		if languages[i] != "" {
			counts[languages[i]]++
			known++
		}
	}
	for language, count := range counts {
		if count < 10 || count*2 < known {
			continue
		}
		for i, block := range listings {
			if languages[i] == "" && fits(block.Text, language) {
				languages[i] = language
			}
		}
	}
	return languages
}

// fits is true when a listing has a sign of the language, and no other language has more.
func fits(code, language string) bool {
	scores := score(code)
	own := scores[language]
	delete(scores, language)
	for _, other := range scores {
		if other >= own {
			return false
		}
	}
	return own > 1
}

// names are the labels in the reader where chroma has a longer or another one.
var names = map[string]string{
	"Bash": "Shell", "Bash Session": "Shell", "PowerShell": "PowerShell", "plaintext": "", "react": "JavaScript",
}

func colour(block *book.Block, language string) {
	block.Language = ""
	lexer := lexers.Get(language)
	if language == "" || lexer == nil {
		return
	}
	block.Language = lexer.Config().Name
	if name, ok := names[block.Language]; ok {
		block.Language = name
	}
	if block.Language == "" || !canColour(block.HTML) {
		return
	}
	if block.Language == "Shell" && startsWithPrompt.MatchString(block.Text) {
		lexer = lexers.Get("console")
	}
	if marked, ok := mark(lexer, block.Text); ok {
		block.HTML = "<pre><code>" + marked + "</code></pre>"
	}
}

var hasMeaning = regexp.MustCompile(`<(a|img)\b`)

// canColour is false for a listing with links or images, because new marks would remove them.
func canColour(content string) bool { return !hasMeaning.MatchString(content) }

// mark returns the code as HTML. It fails when the lexer changes the text, because positions count in it.
func mark(lexer chroma.Lexer, code string) (string, bool) {
	tokens, err := chroma.Tokenise(lexer, &chroma.TokeniseOptions{State: "root"}, code)
	if err != nil {
		return "", false
	}
	var marked, text strings.Builder
	open := ""
	for i, token := range tokens {
		text.WriteString(token.Value)
		class := classOf(token.Type)
		if isCall(tokens, i) {
			class = "f"
		}
		if class != open {
			marked.WriteString(change(open, class))
			open = class
		}
		marked.WriteString(html.EscapeString(token.Value))
	}
	marked.WriteString(change(open, ""))
	return marked.String(), text.String() == code
}

func change(from, to string) string {
	markup := ""
	if from != "" {
		markup = "</span>"
	}
	if to != "" {
		markup += `<span class="` + to + `">`
	}
	return markup
}

// classOf returns the class of a token: keyword, string, number, function, comment or nothing.
func classOf(t chroma.TokenType) string {
	switch {
	case t.InSubCategory(chroma.CommentPreproc), t.InCategory(chroma.Keyword), t == chroma.OperatorWord, t == chroma.NameTag:
		return "k"
	case t.InCategory(chroma.Comment):
		return "c"
	case t.InSubCategory(chroma.LiteralString), t == chroma.GenericInserted:
		return "s"
	case t.InSubCategory(chroma.LiteralNumber), t == chroma.GenericDeleted:
		return "n"
	case t == chroma.NameFunction, t == chroma.NameFunctionMagic, t == chroma.NameDecorator, t == chroma.NameAttribute:
		return "f"
	}
	return ""
}

// The SQL lexer calls these functions keywords.
var sqlFunction = regexp.MustCompile(`(?i)^(count|sum|avg|min|max|coalesce)$`)

// isCall finds a name with a bracket directly after it.
func isCall(tokens []chroma.Token, i int) bool {
	isName := tokens[i].Type.InCategory(chroma.Name) || sqlFunction.MatchString(tokens[i].Value)
	return isName && i+1 < len(tokens) && strings.HasPrefix(tokens[i+1].Value, "(")
}
