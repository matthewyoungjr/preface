package epub

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// policy is the last step before HTML is stored. Everything that is not listed here is removed.
var policy = newPolicy()

func newPolicy() *bluemonday.Policy {
	number := regexp.MustCompile(`^\d{1,6}$`)
	p := bluemonday.NewPolicy()
	p.AllowElements(
		"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "hr", "br", "blockquote", "pre", "code",
		"ul", "ol", "li", "dl", "dt", "dd", "figure", "figcaption",
		"table", "caption", "thead", "tbody", "tfoot", "tr", "th", "td",
		"em", "strong", "i", "b", "u", "s", "small", "mark", "cite", "q", "abbr", "dfn",
		"sub", "sup", "kbd", "samp", "var", "ruby", "rt", "rp",
	)
	p.AllowRelativeURLs(true)
	p.AllowURLSchemes("http", "https")
	p.AllowAttrs("href").Matching(regexp.MustCompile(`^(#link-\d+|https?://\S+)$`)).OnElements("a")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^images/\d+\.(png|jpg|gif|webp|svg)$`)).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	p.AllowAttrs("start").Matching(number).OnElements("ol")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^continued$`)).OnElements("li")
	p.AllowAttrs("colspan", "rowspan").Matching(number).OnElements("th", "td")
	return p
}
