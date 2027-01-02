package highlight

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
)

func TestDetect(t *testing.T) {
	tests := []struct{ name, code, want string }{
		{"go", "func (vm *VM) push(o object.Object) error {\n\tif vm.sp >= StackSize {\n\t\treturn nil\n\t}\n}", "go"},
		{"rust", "impl Spinlock {\n    pub fn new() -> Spinlock {\n    }\n}", "rust"},
		{"python", "def area(radius):\n    return math.pi * radius**2", "python"},
		{"java", "@Override\npublic String toString() {\n    return name;\n}", "java"},
		{"c", "#include <stdio.h>\nint main(void) {\n    printf(\"hi\\n\");\n}", "c"},
		{"javascript", "const add = (a, b) => a + b;\nconsole.log(add(1, 2));", "javascript"},
		{"sql", "SELECT name FROM users\nWHERE id = 1;", "sql"},
		{"shell", "$ go test ./vm\nok  monkey/vm  0.039s", "shell"},
		{"json", "{\n  \"name\": \"gull\"\n}", "json"},
		{"typescript", "interface User {\n  name: string;\n}", "typescript"},
		{"html", "<ul class=\"menu\">\n  <li>One</li>\n</ul>", "html"},
		{"xml", "<note>\n  <to>Ann</to>\n</note>", "xml"},
		{"css", ".menu {\n  color: red;\n}", "css"},
		{"cpp", "std::vector<int> v;\nv.push_back(1);", "cpp"},
		{"php", "$user->name = 'Ann';\necho $user->name;", "php"},
		{"zig", "const std = @import(\"std\");\npub fn main() void {}", "zig"},
		{"diff without a header", "- a := 1\n+ a := 2\n  b := 3", "diff"},
		{"code of another language in a string", "print(\"\"\"\nSELECT * FROM users;\n\"\"\")\nx = None", "python"},
		{"code of another language in a comment", "// def run(self):\nfmt.Println(1)", "go"},
		{"one weak sign is not enough", "x := 1", ""},
		{"go without a semicolon", "var EOF = errors.New(\"EOF\")\nreturn nil", "go"},
		{"a language that a book invents", "let add = fn(a, b) {\n  a + b;\n};", ""},
		{"a grammar", "<expression> <infix operator> <expression>", ""},
		{"typescript or zig", "var foo = 123;\nvar bar: foo;", ""},
		{"not C#", "var set = bits.Integer(8).empty();\nvar other: bits.Integer(8) = .empty;", ""},
		{"a console with an object", "> var tokens = lexer.parse(input);\n{\n  type: \"number\"\n}", ""},
		{"a language without a table", "val name = \"Ann\"\nfun main() = println(name)", ""},
		{"go that sends to a channel", "for _, job := range list {\n\tjobs <- job\n}\nclose(jobs)", "go"},
		{"go that sends the result of a call", "func worker(jobs <-chan Job, results chan<- Result) {\n\tfor job := range jobs {\n\t\tresults <- job.Run()\n\t}\n}", "go"},
		{"an R variable", "x <- 5\nprint(x)", ""},
		{"an R function", "f <- function(x) {\n  x + 1\n}", ""},
		{"output", "Trade Placed: 12654A87FR4,BUY,AAPL,1254", ""},
		{"pseudocode", "LISfirst(i):\n  best ← 0\n  for j ← i + 1 to n", ""},
		{"one word", "BidCapture", ""},
		{"empty", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := examine(test.code).language; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestOutputIsNotCode(t *testing.T) {
	tests := []struct {
		name, text string
		want       bool
	}{
		{"error of python", "Traceback (most recent call last):\n  File \"a.py\", line 1\nNameError: name 'x' is not defined", true},
		{"error of a compiler", "error[E0382]: borrow of moved value: `s1`\n --> src/main.rs:5:15", true},
		{"error of node", "TypeError: x is not a function\n    at run (/app/a.js:3:1)", true},
		{"tests of go", "=== RUN   TestAdd\n    add_test.go:9: got 3, want 4", true},
		{"table", "id | name\n---+-----\n 1 | Ann", true},
		{"list of files", ".\n./a.txt\n./b/c.txt", true},
		{"session", "$ go test ./...\nFAIL\tapp 0.1s", false},
		{"python session", ">>> 1/0\nTraceback (most recent call last):\nZeroDivisionError: division by zero", false},
		{"code", "func main() {\n\tpanic(\"no\")\n}", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isOutput(test.text); got != test.want {
				t.Errorf("got %t", got)
			}
		})
	}
}

// JavaScript without types is also TypeScript, so the book decides.
func TestRelatives(t *testing.T) {
	const both, typed = "console.log(name);", "let name: string = \"Ann\";"
	tests := []struct {
		name  string
		codes []string
		want  string
	}{
		{"alone", []string{both}, ""},
		{"with TypeScript", []string{both, typed}, "TypeScript"},
		{"several without types", []string{both, both, both}, "JavaScript"},
		{"with JavaScript", []string{both, "const fs = require('fs');"}, "JavaScript"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var blocks []book.Block
			for _, code := range test.codes {
				blocks = append(blocks, book.Block{Kind: book.Code, Text: code})
			}
			b := book.Book{Sections: []book.Section{{Blocks: blocks}}}
			Color(&b)
			if got := b.Sections[0].Blocks[0].Language; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func colorOne(language, code string) book.Block {
	b := book.Book{Sections: []book.Section{{Blocks: []book.Block{{
		Kind: book.Code, GivenLanguage: language, Text: code, HTML: "<pre><code>" + html.EscapeString(code) + "</code></pre>",
	}}}}}
	Color(&b)
	return b.Sections[0].Blocks[0]
}

func TestColor(t *testing.T) {
	block := colorOne("go", "func run(n int) {\n\tsay(\"a<b\", 12) // go\n}")
	if block.Language != "Go" {
		t.Errorf("language = %q", block.Language)
	}
	for _, part := range []string{
		`<span class="k">func</span>`, `<span class="f">run</span>`, `<span class="k">int</span>`, `<span class="f">say</span>`,
		`<span class="s">&#34;a&lt;b&#34;</span>`, `<span class="n">12</span>`, `<span class="c">// go`,
	} {
		if !strings.Contains(block.HTML, part) {
			t.Errorf("%s is not in %s", part, block.HTML)
		}
	}
}

func TestCommentWithoutASpace(t *testing.T) {
	tests := []struct{ language, code, want string }{
		{"go", "a := 1\n//vs\nb := 2", `<span class="c">//vs</span>`},
		{"go", "//http://example.org", `<span class="c">//http://example.org</span>`},
		{"go", "//go:build darwin", `<span class="k">//go:build darwin</span>`},
		{"go", "//export Run", `<span class="k">//export Run</span>`},
		{"c", "#include <stdio.h>\nint main(void) { printf(\"a\"); }", `<span class="k">#include`},
	}
	for _, test := range tests {
		if got := colorOne(test.language, test.code).HTML; !strings.Contains(got, test.want) {
			t.Errorf("%q: %s is not in %s", test.code, test.want, got)
		}
	}
}

var tag = regexp.MustCompile(`<[^>]*>`)

func TestSQLFunctions(t *testing.T) {
	block := colorOne("sql", "SELECT COUNT(o.id)")
	if !strings.Contains(block.HTML, `<span class="k">SELECT</span>`) || !strings.Contains(block.HTML, `<span class="f">COUNT</span>`) {
		t.Errorf("got %s", block.HTML)
	}
}

// Positions count characters, so colours must never change the text.
func TestColorKeepsTheText(t *testing.T) {
	codes := []string{"a\r\nb", "\n\nx := 1\n\n", "\t\"open", "🙂 := \"é\"", "$ ls -la\ntotal 0\n$ ", "<b>&amp;</b>", "x\x00y"}
	for _, code := range codes {
		for _, language := range []string{"go", "python", "shell", "console", "html", "yaml", "ruby"} {
			block := colorOne(language, code)
			if got := html.UnescapeString(tag.ReplaceAllString(block.HTML, "")); got != code || block.Text != code {
				t.Errorf("%s: %q became %q", language, code, got)
			}
		}
	}
}

func TestUnknownLanguageStaysPlain(t *testing.T) {
	block := colorOne("no-such-language", "a <b>")
	if block.Language != "" || block.HTML != `<pre><code><span class="line">a &lt;b&gt;</span></code></pre>` {
		t.Errorf("got %+v", block)
	}
}

func TestLinksInCodeStay(t *testing.T) {
	b := book.Book{Sections: []book.Section{{Blocks: []book.Block{{
		Kind: book.Code, GivenLanguage: "go", Text: "return x", HTML: `<pre><code>return <a href="https://a.test">x</a></code></pre>`,
	}}}}}
	Color(&b)
	if block := b.Sections[0].Blocks[0]; block.Language != "Go" || !strings.Contains(block.HTML, "<a href") {
		t.Errorf("got %+v", block)
	}
}

func TestMainLanguageOfTheBook(t *testing.T) {
	const goListing, unclear = "package main\n\nfunc main() {\n}", "x := 1"
	tests := []struct {
		name, title string
		subjects    []string
		clear       int
		code, want  string
	}{
		{"enough listings", "", nil, 5, unclear, "Go"},
		{"too few listings", "", nil, 4, unclear, ""},
		{"the title names it", "Writing Programs in Go", nil, 3, unclear, "Go"},
		{"a subject names it", "Programs", []string{"Computers", "Golang"}, 3, unclear, "Go"},
		{"a title alone does not decide", "Writing Programs in Go", nil, 0, unclear, ""},
		{"the title names another one", "Writing Programs in Rust", nil, 3, unclear, ""},
		{"a listing without a sign of it", "", nil, 5, "Total 12", ""},
		{"a sign against it", "", nil, 5, "x := 1;", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks := []book.Block{{Kind: book.Code, Text: test.code}}
			for range test.clear {
				blocks = append(blocks, book.Block{Kind: book.Code, Text: goListing})
			}
			b := book.Book{Title: test.title, Subjects: test.subjects, Sections: []book.Section{{Blocks: blocks}}}
			Color(&b)
			if got := b.Sections[0].Blocks[0].Language; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestTitleDecidesBetweenRelatives(t *testing.T) {
	const both, typed = "console.log(name);", "let name: string = \"Ann\";"
	tests := []struct {
		name, title string
		codes       []string
		want        string
	}{
		{"TypeScript", "Learning TypeScript", []string{both}, "TypeScript"},
		{"JavaScript", "Learning JavaScript", []string{both}, "JavaScript"},
		{"both", "JavaScript and TypeScript", []string{both}, ""},
		{"the listings win", "Learning JavaScript", []string{both, typed}, "TypeScript"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var blocks []book.Block
			for _, code := range test.codes {
				blocks = append(blocks, book.Block{Kind: book.Code, Text: code})
			}
			b := book.Book{Title: test.title, Sections: []book.Section{{Blocks: blocks}}}
			Color(&b)
			if got := b.Sections[0].Blocks[0].Language; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestGivenLanguageWins(t *testing.T) {
	tests := []struct{ name, given, want string }{
		{"a name", "python", "Python"},
		{"another form", "golang", "Go"},
		{"plain text", "text", ""},
		{"output", "output", ""},
		{"an unknown name", "listing-3", "Go"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := colorOne(test.given, "package main").Language; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestMarkLines(t *testing.T) {
	const start, end = `<span class="line">`, `</span>`
	tests := []struct{ name, code, want string }{
		{"two lines", "a\nb", start + "a\n" + end + start + "b" + end},
		{"last line ends", "a\n", start + "a\n" + end},
		{"empty line", "a\n\nb", start + "a\n" + end + start + "\n" + end + start + "b" + end},
		{"mark over two lines", `<span class="c">a` + "\n" + `b</span>`,
			start + `<span class="c">a` + "\n" + `</span>` + end + start + `<span class="c">b</span>` + end},
		{"image and escaped text", `<img src="images/1.png"/>a &lt; b`, start + `<img src="images/1.png"/>a &lt; b` + end},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := markLines("<pre><code>" + test.code + "</code></pre>"); got != "<pre><code>"+test.want+"</code></pre>" {
				t.Errorf("got %s", got)
			}
		})
	}
}
