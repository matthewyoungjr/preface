// Package highlight detects the language of code blocks, colours them and marks their lines.
package highlight

import (
	"cmp"
	"html"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/matthewyoungjr/preface/internal/book"
)

// Version changes with the rules, so that the app colours old books again.
const Version = 1

// Output is the found language of program output and error messages. The reader shows them as plain text.
const Output = "output"

// Color finds the language of every code block and marks its parts with classes. The text does not change.
func Color(b *book.Book) {
	for _, block := range Find(b) {
		colorBlock(block, block.FoundLanguage)
		block.HTML = markLines(block.HTML)
	}
}

// Find sets the found language of every code block, and returns these blocks. It does not change what the reader shows.
func Find(b *book.Book) []*book.Block {
	var listings []*book.Block
	for i := range b.Sections {
		for j := range b.Sections[i].Blocks {
			if block := &b.Sections[i].Blocks[j]; block.Kind == book.Code {
				listings = append(listings, block)
			}
		}
	}
	languages := languagesOf(listings, strings.Join(append([]string{b.Title}, b.Subjects...), "\n"))
	for i, block := range listings {
		block.FoundLanguage = languages[i]
	}
	return listings
}

// Recolor shows a code block that has colours in another language. The text does not change.
func Recolor(block *book.Block, language string) {
	if !canColor(block.HTML) {
		colorBlock(block, language)
		return
	}
	block.HTML = "<pre><code>" + html.EscapeString(block.Text) + "</code></pre>"
	colorBlock(block, language)
	block.HTML = markLines(block.HTML)
}

// Label returns the name of a found language in the reader. It is empty for plain text.
func Label(language string) string {
	lexer := lexers.Get(language)
	if language == "" || lexer == nil {
		return ""
	}
	return labelOf(lexer)
}

// Labels returns the languages that the app can find, by name.
func Labels() []string {
	labels := []string{Label("html"), Label("xml"), Label("diff")}
	for _, l := range languages {
		labels = append(labels, Label(l.name))
	}
	slices.SortFunc(labels, func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return labels
}

// languagesOf prefers what the book says, then what the listing shows, then the main language of the book.
// The title and the subjects are in about.
func languagesOf(listings []*book.Block, about string) []string {
	languages := make([]string, len(listings))
	found := make([]evidence, len(listings))
	for i, block := range listings {
		languages[i] = givenLanguage(block.GivenLanguage)
		if languages[i] == "" {
			found[i] = examine(block.Text)
		} else {
			found[i] = evidence{language: tableName(languages[i])}
		}
	}
	context := contextOf(found, about)
	for i := range languages {
		switch {
		case found[i].isOutput:
			languages[i] = Output
		case languages[i] == "":
			languages[i] = context.choose(found[i])
		}
	}
	return languages
}

const plainText = "plaintext"

var (
	givenAsPlain  = regexp.MustCompile(`^(text|txt|plain|plaintext|none|nohighlight|no-highlight)$`)
	givenAsOutput = regexp.MustCompile(`^(console-)?output$`)
)

// givenLanguage returns the name that the book gives, or nothing when no lexer knows it.
func givenLanguage(name string) string {
	switch {
	case givenAsPlain.MatchString(name):
		return plainText
	case givenAsOutput.MatchString(name):
		return Output
	case name == "" || lexers.Get(name) == nil:
		return ""
	}
	return name
}

// tableName returns the name in the tables of signs. A book can also say "golang" or "js".
func tableName(given string) string {
	label := Label(given)
	for _, l := range languages {
		if Label(l.name) == label {
			return l.name
		}
	}
	return ""
}

// names are the labels in the reader where chroma has a longer or another one.
var names = map[string]string{
	"Bash": "Shell", "Bash Session": "Shell", "PowerShell": "PowerShell", "plaintext": "", "react": "JavaScript",
}

func labelOf(lexer chroma.Lexer) string {
	name := lexer.Config().Name
	if label, ok := names[name]; ok {
		return label
	}
	return name
}

func colorBlock(block *book.Block, language string) {
	block.Language = Label(language)
	if block.Language == "" || !canColor(block.HTML) {
		return
	}
	lexer := lexers.Get(language)
	if block.Language == "Shell" && startsWithPrompt.MatchString(block.Text) {
		lexer = lexers.Get("console")
	}
	if marked, ok := mark(lexer, block.Text); ok {
		block.HTML = "<pre><code>" + marked + "</code></pre>"
	}
}

var hasMeaning = regexp.MustCompile(`<(a|img)\b`)

// canColor is false for a listing with links or images, because new marks would remove them.
func canColor(content string) bool { return !hasMeaning.MatchString(content) }

// mark returns the code as HTML. It fails when the lexer changes the text, because positions count in it.
func mark(lexer chroma.Lexer, code string) (string, bool) {
	tokens, err := chroma.Tokenise(lexer, &chroma.TokeniseOptions{State: "root"}, code)
	if err != nil {
		slog.Warn("colour code", "language", lexer.Config().Name, "error", err)
		return "", false
	}
	var marked, text strings.Builder
	open := ""
	for i, token := range tokens {
		text.WriteString(token.Value)
		class := classOf(token.Type)
		switch {
		case isCall(tokens, i):
			class = "f"
		case isComment(token):
			class = "c"
		}
		if class != open {
			marked.WriteString(switchClass(open, class))
			open = class
		}
		marked.WriteString(html.EscapeString(token.Value))
	}
	marked.WriteString(switchClass(open, ""))
	return marked.String(), text.String() == code
}

var directive = regexp.MustCompile(`^//([a-z0-9]+:[a-z0-9]|(line|export|extern) )`)

// isComment finds a comment without a space after its slashes. The Go lexer calls every such comment a directive.
func isComment(token chroma.Token) bool {
	return token.Type == chroma.CommentPreproc && strings.HasPrefix(token.Value, "//") && !directive.MatchString(token.Value)
}

func switchClass(from, to string) string {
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
