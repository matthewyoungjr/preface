package highlight

import (
	"regexp"
	"slices"
	"strings"
)

// evidence is what one listing shows about its language.
type evidence struct {
	// language is empty when the listing is not clear.
	language string
	// either is a close relative that can also be the language. It is empty when language is certain.
	either string
	// possible are the languages with a sign for them and none against them, for a listing that is not clear.
	possible []string
	isOutput bool
}

// relatives are two languages that share most of their code. The older one has the signs that both have.
type relatives struct {
	older, newer string
	// onlyOlder are signs that the newer language does not have, or almost never.
	onlyOlder []*regexp.Regexp
}

var families = []relatives{
	{"javascript", "typescript", signs(
		`\brequire\(|\bmodule\.exports\b|^\s*exports\.\w+ = |\.prototype\.`,
	)},
	{"c", "cpp", signs(
		`^\s*#\s*include <(stdio|stdlib|string|unistd|errno|signal|math|stdint|stdbool|ctype|assert)\.h>`,
		`\btypedef (struct|enum|union)\b|\(void\)\s*[;{]|\bstruct \w+ \*`,
		`= (\(\w+ \*\) ?)?(malloc|calloc|realloc)\(|\bNULL\b`,
		`\b(char|void|int) \*\w`,
	)},
}

// examine looks for the signs of all languages in one listing.
func examine(text string) evidence {
	if found, ok := byForm(text); ok {
		return found
	}
	code := withoutWords(text)
	switch markup := markupOf(code); {
	case markup != "":
		return evidence{language: markup}
	case matchesAny(unknown, code), rArrow.MatchString(code) && !matchesAny(goSure, code):
		return evidence{}
	}
	return compare(code)
}

// byForm knows sessions, diffs and output by their form.
func byForm(text string) (found evidence, ok bool) {
	switch {
	case startsWithPrompt.MatchString(text):
		return evidence{language: "shell"}, true
	case isDiff.MatchString(text):
		return evidence{language: "diff"}, true
	case isOutput(text):
		return evidence{isOutput: true}, true
	case addsLines.MatchString(text) && removesLines.MatchString(text):
		return evidence{language: "diff"}, true
	}
	return evidence{}, false
}

// compare counts the signs of each language. Sure signs win over weak ones.
func compare(code string) evidence {
	var sure, likely, possible []string
	for _, l := range languages {
		if matchesAny(l.against, code) {
			continue
		}
		isSure, weak := matchesAny(l.sure, code), countMatches(l.weak, code)
		if isSure {
			sure = append(sure, l.name)
		}
		if weak >= 2 {
			likely = append(likely, l.name)
		}
		if isSure || weak > 0 {
			possible = append(possible, l.name)
		}
	}
	if len(sure) > 0 {
		return clearest(sure, possible, code)
	}
	return clearest(likely, possible, code)
}

// clearest returns the only candidate, or the one of two relatives. More candidates are not clear.
func clearest(candidates, possible []string, code string) evidence {
	for _, f := range families {
		if !isSubset(candidates, f.older, f.newer) {
			continue
		}
		switch {
		case slices.Contains(candidates, f.newer):
			return evidence{language: f.newer}
		case matchesAny(f.onlyOlder, code):
			return evidence{language: f.older}
		}
		return evidence{language: f.older, either: f.newer}
	}
	if len(candidates) == 1 {
		return evidence{language: candidates[0]}
	}
	return evidence{possible: possible}
}

// isSubset is true when there are candidates, and each of them is one of the names.
func isSubset(candidates []string, names ...string) bool {
	return len(candidates) > 0 && !slices.ContainsFunc(candidates, func(c string) bool { return !slices.Contains(names, c) })
}

func matchesAny(patterns []*regexp.Regexp, text string) bool { return countMatches(patterns, text) > 0 }

func countMatches(patterns []*regexp.Regexp, text string) int {
	count := 0
	for _, pattern := range patterns {
		if pattern.MatchString(text) {
			count++
		}
	}
	return count
}

var (
	startsWithPrompt = regexp.MustCompile(`\A\s*[$%] [\w./~]`)
	isDiff           = regexp.MustCompile(`(?m)^diff --git |^@@ -\d+(,\d+)? \+\d+|^--- \S.*\n\+\+\+ \S`)
	// Books often show a diff without its header.
	addsLines    = regexp.MustCompile(`(?m)^\+\s+\S`)
	removesLines = regexp.MustCompile(`(?m)^-\s+\S`)
)

const htmlTags = `(?i:html|head|body|title|meta|link|script|style|template|slot|div|span|p|a|b|i|em|strong|code|pre|br|hr|h[1-6]|` +
	`ul|ol|li|dl|dt|dd|table|thead|tbody|tfoot|tr|td|th|caption|form|fieldset|legend|label|input|button|select|option|textarea|` +
	`section|article|aside|header|footer|nav|main|figure|figcaption|picture|source|img|video|audio|canvas|iframe|svg|details|summary|dialog|blockquote|` +
	`map|area|progress|meter|ruby|rt|rp|ins|del|mark|kbd|samp|var|abbr|cite|q|sub|sup|time|output|datalist|optgroup|col|colgroup|track|embed|noscript|menu|search|hgroup|address|small|u|s|bdi|bdo|wbr)`

var (
	isHTML    = regexp.MustCompile(`(?i)\A\s*<!doctype html`)
	isXML     = regexp.MustCompile(`\A\s*<\?xml|<[^<>]*\s(xmlns|android|xsi)(:\w+)?=`)
	isPHP     = regexp.MustCompile(`<\?(php\b|=)`)
	firstTag  = regexp.MustCompile(`\A(\s*(\{\{[^\n]*\}\}|\.\.\.))*\s*</?([\w:-]+)[^<]*?/?>?`)
	closedTag = regexp.MustCompile(`</[\w:-]+>|/>|<(meta|input|img|br|link)\b`)
	// Tags with a hyphen are custom elements.
	htmlTag = regexp.MustCompile(`\A(` + htmlTags + `|[a-z]+(-[a-z]+)+)\z`)
)

// markupOf tells HTML from XML by the first tag, and knows PHP inside HTML. It returns nothing for other text.
func markupOf(code string) string {
	tag := firstTag.FindStringSubmatch(code)
	switch {
	case isPHP.MatchString(code):
		return "php"
	case isHTML.MatchString(code):
		return "html"
	case isXML.MatchString(code) && !strings.Contains(code, "<svg"):
		return "xml"
	case tag == nil || !closedTag.MatchString(code):
		return ""
	case htmlTag.MatchString(tag[3]):
		return "html"
	}
	return "xml"
}

// stringsAndComments finds the text that is not code. The groups hold what stays: the text before a comment or a quote.
var stringsAndComments = regexp.MustCompile(`(?m)` + strings.Join([]string{
	`<!--(?s:.*?)-->`,
	// A line of text in Zig.
	`^\s*\\\\.*$`,
	`/\*(?s:.*?)(\*/|\z)`,
	`(?:^|\s)//.*$|(?:[;,{})]) *//.*$`,
	`(?:^|\s)# .*$`,
	`(?:^|\s)-- .*$`,
	`"""(?s:.*?)"""`,
	`"(?:[^"\\\n]|\\.)*"`,
	`(?:^|[\s(\[{,=:+|])'(?:[^'\\\n]|\\.)*'`,
	"`[^`]*`",
}, "|"))

// withoutWords empties strings and removes comments, because their words are not code. The quotes stay.
func withoutWords(text string) string {
	return stringsAndComments.ReplaceAllStringFunc(text, func(found string) string {
		last := found[len(found)-1]
		switch {
		case strings.HasPrefix(found, "/*"), strings.HasPrefix(found, "<!--"):
			return ""
		case found[0] == '"' || found[0] == '`':
			return string([]byte{last, last})
		case last == '\'' && strings.IndexByte(found, '\'') == 1:
			return found[:1] + "''"
		case last == '\'' && found[0] == '\'':
			return "''"
		}
		// A comment. Only the space or the sign before it stays.
		return strings.TrimRight(found[:1], "/#-")
	})
}
