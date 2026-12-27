package highlight

import "github.com/alecthomas/chroma/v2/lexers"

// FenceName returns the short name of a language label for a fenced block in Markdown, such as "cpp" for "C++".
func FenceName(label string) string {
	lexer := lexers.Get(label)
	if label == "" || lexer == nil || len(lexer.Config().Aliases) == 0 {
		return ""
	}
	return lexer.Config().Aliases[0]
}
