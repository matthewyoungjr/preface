package epub

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer"
)

const container = `<?xml version="1.0"?>
<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="OEBPS/book.opf"/></rootfiles></container>`

const png = "\x89PNG\r\n\x1a\n the rest does not matter here"

// epubFiles returns a small EPUB 3. Each page is the content of a body element.
func epubFiles(pages ...string) map[string]string {
	files := map[string]string{"META-INF/container.xml": container}
	var manifest, spine strings.Builder
	for i, page := range pages {
		name := fmt.Sprintf("p%d", i+1)
		files["OEBPS/"+name+".xhtml"] = `<?xml version="1.0"?><html xmlns="http://www.w3.org/1999/xhtml" ` +
			`xmlns:epub="http://www.idpf.org/2007/ops"><head><title/></head><body>` + page + `</body></html>`
		fmt.Fprintf(&manifest, `<item id="%s" href="%s.xhtml" media-type="application/xhtml+xml"/>`, name, name)
		fmt.Fprintf(&spine, `<itemref idref="%s"/>`, name)
	}
	files["OEBPS/book.opf"] = `<package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/">
<metadata><dc:title>Test &amp; Book</dc:title><dc:creator>A. Writer</dc:creator><dc:language>en</dc:language></metadata>
<manifest>` + manifest.String() + `<!--items--></manifest><spine>` + spine.String() + `</spine></package>`
	return files
}

func addItem(files map[string]string, item string) {
	files["OEBPS/book.opf"] = strings.Replace(files["OEBPS/book.opf"], "<!--items-->", item+"<!--items-->", 1)
}

func writeEPUB(t *testing.T, files map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.epub")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		entry, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func ignoreProgress(int, int) {}

func convert(t *testing.T, files map[string]string) (book.Book, error) {
	t.Helper()
	return Convert(t.Context(), writeEPUB(t, files), t.TempDir(), importer.DefaultLimits, ignoreProgress)
}

func mustConvert(t *testing.T, files map[string]string) book.Book {
	t.Helper()
	result, err := convert(t, files)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestBlocks(t *testing.T) {
	tests := []struct {
		name string
		page string
		want []book.Block
	}{
		{"headings and paragraphs", "<section>\n<h1 class='x'>One</h1>\n<p style='color:red'>Some <em>good</em>\n  text.</p></section>", []book.Block{
			{Kind: book.Heading, HTML: "<h1>One</h1>", Text: "One"},
			{Kind: book.Text, HTML: "<p>Some <em>good</em> text.</p>", Text: "Some good text."},
		}},
		{"loose text", "before<div>inside</div>after", []book.Block{
			{Kind: book.Text, HTML: "<p>before</p>", Text: "before"},
			{Kind: book.Text, HTML: "<p>inside</p>", Text: "inside"},
			{Kind: book.Text, HTML: "<p>after</p>", Text: "after"},
		}},
		{"line breaks", "<p>roses<br/>\n violets</p>", []book.Block{
			{Kind: book.Text, HTML: "<p>roses<br/>\nviolets</p>", Text: "roses\nviolets"},
		}},
		{"empty paragraphs", "<p>&#160;</p><p> </p><p>x</p>", []book.Block{
			{Kind: book.Text, HTML: "<p>x</p>", Text: "x"},
		}},
		{"list", "<ul> <li>a</li> <li>b<ul><li>c</li></ul></li> </ul>", []book.Block{
			{Kind: book.Text, HTML: "<ul><li>a</li>\n<li>b\n<ul><li>c</li></ul></li></ul>", Text: "a\nb\nc"},
		}},
		{"code keeps its spaces", "<pre class='language-Go'><code>if x {\n\t  y()  \n\n}<br/>z &lt; 1\n</code></pre>", []book.Block{
			{Kind: book.Code, GivenLanguage: "go", HTML: "<pre><code>if x {\n\t  y()  \n\n}\nz &lt; 1\n</code></pre>", Text: "if x {\n\t  y()  \n\n}\nz < 1\n"},
		}},
		{"code with non-breaking spaces", "<pre>DROP&#160;TABLE a;\n&#160; b</pre>", []book.Block{
			{Kind: book.Code, HTML: "<pre><code>DROP TABLE a;\n  b</code></pre>", Text: "DROP TABLE a;\n  b"},
		}},
		{"page white space around code", "<pre>\n   <code>a:\n  b\n</code>\n </pre>", []book.Block{
			{Kind: book.Code, HTML: "<pre><code>a:\n  b\n</code></pre>", Text: "a:\n  b\n"},
		}},
		{"code elements on their own lines", "<pre><code>a:</code>\n  <code>b</code></pre>", []book.Block{
			{Kind: book.Code, HTML: "<pre><code>a:\n  b</code></pre>", Text: "a:\n  b"},
		}},
		{"a block for each line of code", "<pre><code><div>a:</div><div>  b</div><div><br/></div><div>c</div></code></pre>", []book.Block{
			{Kind: book.Code, HTML: "<pre><code>a:\n  b\n\nc\n</code></pre>", Text: "a:\n  b\n\nc\n"},
		}},
		{"line blocks that have line breaks", "<pre><div>a:\n</div><div><span>  b</span>\n</div></pre>", []book.Block{
			{Kind: book.Code, HTML: "<pre><code>a:\n  b\n</code></pre>", Text: "a:\n  b\n"},
		}},
		{"code language in a data attribute", "<pre data-type='programlisting' data-code-language='java'>a</pre><pre data-type='programlisting'>b</pre><pre data-type='python'>c</pre>", []book.Block{
			{Kind: book.Code, GivenLanguage: "java", HTML: "<pre><code>a</code></pre>", Text: "a"},
			{Kind: book.Code, HTML: "<pre><code>b</code></pre>", Text: "b"},
			{Kind: book.Code, GivenLanguage: "python", HTML: "<pre><code>c</code></pre>", Text: "c"},
		}},
		{"code in a list", "<ol start='3'><li>a<pre>x</pre>b</li><li>c</li></ol>", []book.Block{
			{Kind: book.Text, HTML: `<ol start="3"><li><p>a</p></li></ol>`, Text: "a"},
			{Kind: book.Code, HTML: "<pre><code>x</code></pre>", Text: "x"},
			{Kind: book.Text, HTML: `<ol><li class="continued"><p>b</p></li></ol>`, Text: "b"},
			{Kind: book.Text, HTML: `<ol start="4"><li><p>c</p></li></ol>`, Text: "c"},
		}},
		{"quote", "<blockquote><p>a</p><p>b</p></blockquote>", []book.Block{
			{Kind: book.Text, HTML: "<blockquote><p>a</p>\n<p>b</p></blockquote>", Text: "a\nb"},
		}},
		{"table", "<table>\n<tr><th colspan='2'>a</th></tr><tr><td>b</td><td>c</td></tr></table>", []book.Block{
			{Kind: book.Table, HTML: "<table><tbody><tr><th colspan=\"2\">a</th>\n</tr><tr><td>b</td>\n<td>c</td></tr></tbody></table>", Text: "a\nb\nc"},
		}},
		{"short empty tags", "<p><a id='x'/>text</p><script src='x'/><div/><p>more</p>", []book.Block{
			{Kind: book.Text, HTML: "<p>text</p>", Text: "text"},
			{Kind: book.Text, HTML: "<p>more</p>", Text: "more"},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := mustConvert(t, epubFiles(test.page)).Sections[0].Blocks
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("got\n%s\nwant\n%s", describe(got), describe(test.want))
			}
		})
	}
}

func describe(blocks []book.Block) string {
	var lines []string
	for _, block := range blocks {
		lines = append(lines, fmt.Sprintf("%+v", block))
	}
	return strings.Join(lines, "\n")
}

func TestGivenLanguage(t *testing.T) {
	tests := []struct{ name, listing, want string }{
		{"language class", `<pre><code class="language-go">x</code></pre>`, "go"},
		{"short class", `<pre class="listing lang-Rust">x</pre>`, "rust"},
		{"pandoc", `<div class="sourceCode"><pre class="sourceCode numberLines zig"><code>x</code></pre></div>`, "zig"},
		{"sphinx", `<div class="highlight-python notranslate"><div class="highlight"><pre>x</pre></div></div>`, "python"},
		{"github", `<div class="highlight highlight-source-shell"><pre>x</pre></div>`, "shell"},
		{"syntax highlighter", `<pre class="brush: php; gutter: false">x</pre>`, "php"},
		{"data attribute", `<pre class="snippet" data-language="javascript">x</pre>`, "javascript"},
		{"other classes", `<div class="chapter"><pre class="code highlight listing">x</pre></div>`, ""},
		{"none", `<pre>x</pre>`, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			block := mustConvert(t, epubFiles(test.listing)).Sections[0].Blocks[0]
			if block.GivenLanguage != test.want {
				t.Errorf("got %q, want %q", block.GivenLanguage, test.want)
			}
		})
	}
}

func TestMetadataAndProgress(t *testing.T) {
	files := epubFiles("<p>a</p>", "<p>b</p>")
	files["OEBPS/book.opf"] = strings.Replace(files["OEBPS/book.opf"], "</metadata>",
		`<dc:creator id="t">A Translator</dc:creator><meta refines="#t" property="role">trl</meta><dc:creator>B. Writer</dc:creator>`+
			`<dc:subject>Go (Computer
			program language)</dc:subject><dc:subject> </dc:subject></metadata>`, 1)
	var steps []string
	result, err := Convert(t.Context(), writeEPUB(t, files), t.TempDir(), importer.DefaultLimits,
		func(done, total int) { steps = append(steps, fmt.Sprintf("%d/%d", done, total)) })
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != "Test & Book" || result.Author != "A. Writer, B. Writer" || result.Language != "en" {
		t.Errorf("got %q, %q, %q", result.Title, result.Author, result.Language)
	}
	if !slices.Equal(result.Subjects, []string{"Go (Computer program language)"}) {
		t.Errorf("subjects = %q", result.Subjects)
	}
	if !slices.Equal(steps, []string{"1/2", "2/2"}) {
		t.Errorf("progress = %v", steps)
	}
}

func TestLinksAndNotes(t *testing.T) {
	result := mustConvert(t, epubFiles(
		`<p><a href="p2.xhtml#deep">go</a> <a href="p2.xhtml#none">lost</a> <a href="https://example.com/">web</a>`+
			`<a epub:type="noteref" href="#fn">1</a></p>
		<aside epub:type="footnote" id="fn"><p>A note.</p></aside>
		<aside epub:type="footnote" id="alone"><p>No marker.</p></aside>`,
		`<p>first</p><section id="deep"><p>second <a href="p1.xhtml">back</a></p></section>`,
	))
	blocks := result.Sections[0].Blocks
	want := `<p><a href="#1.1">go</a> <a>lost</a> <a href="https://example.com/">web</a><a data-note="n1" href="#n1">1</a></p>`
	if blocks[0].HTML != want {
		t.Errorf("got  %s\nwant %s", blocks[0].HTML, want)
	}
	if blocks[1].Kind != book.Note || blocks[1].NoteKey != "n1" {
		t.Errorf("note = %+v", blocks[1])
	}
	if blocks[2].Kind != book.Text || blocks[2].NoteKey != "" {
		t.Errorf("a note without a marker must stay in the text: %+v", blocks[2])
	}
	if got := result.Sections[1].Blocks[1].HTML; got != `<p>second <a href="#0.0">back</a></p>` {
		t.Errorf("back link = %s", got)
	}
}

func TestNotesWithoutAName(t *testing.T) {
	result := mustConvert(t, epubFiles(
		`<p>Text.<a id="m1" href="p2.xhtml#n1"><sup>[1]</sup></a> <a href="p2.xhtml#far">2</a></p>`,
		`<h2 id="far"><a href="p1.xhtml">Notes</a></h2><p id="n1"><a href="p1.xhtml#m1">1</a> The note.</p>`,
	))
	want := `<p>Text.<a data-note="n1" href="#n1"><sup>[1]</sup></a> <a href="#1.0">2</a></p>`
	if got := result.Sections[0].Blocks[0].HTML; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	note := result.Sections[1].Blocks[1]
	if note.Kind != book.Text || note.NoteKey != "n1" || note.HTML != `<p><a href="#0.0">1</a> The note.</p>` {
		t.Errorf("note = %+v", note)
	}
}

func TestExternalLinks(t *testing.T) {
	tests := []struct{ href, want string }{
		{"http://a.test/x?b=1&amp;c=2#d", `<a href="http://a.test/x?b=1&amp;c=2#d">text</a>`},
		{" HTTPS://a.test ", `<a href="https://a.test">text</a>`},
		{"https://a.test/a b", `<a href="https://a.test/a%20b">text</a>`},
		{"//a.test/x", "text"},
		{"https:a.test", "text"},
		{"https://", "text"},
		{"mailto:a@a.test", "text"},
		{"ftp://a.test/x", "text"},
		{"file:///etc/passwd", "text"},
		{"javascript:x()", "text"},
		{"java&#9;script:x()", "text"},
		{"vscode://a.test/x", "text"},
	}
	for _, test := range tests {
		t.Run(test.href, func(t *testing.T) {
			result := mustConvert(t, epubFiles(`<p><a href="`+test.href+`">text</a></p>`))
			if got := result.Sections[0].Blocks[0].HTML; got != "<p>"+test.want+"</p>" {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestContents(t *testing.T) {
	pages := []string{"<h1>One</h1><h3>Deep</h3><p>x</p>", "<h1 id='two'>Two</h1><p id='end'>x</p>"}
	fromHeadings := []book.ContentsEntry{{Title: "One"}, {Title: "Deep", Depth: 1, Block: 1}, {Title: "Two", Section: 1}}

	navigation := epubFiles(pages...)
	addItem(navigation, `<item id="nav" href="nav/nav.xhtml" properties="nav"/>`)
	navigation["OEBPS/nav/nav.xhtml"] = `<html><body><nav epub:type="toc"><h2>Contents</h2><ol>
		<li><span>Part I</span><ol><li><a href="../p1.xhtml">First</a></li></ol></li>
		<li><a href="../p2.xhtml#end">End</a></li><li><a href="../gone.xhtml">Gone</a></li></ol></nav></body></html>`

	ncx := epubFiles(pages...)
	addItem(ncx, `<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>`)
	ncx["OEBPS/toc.ncx"] = `<ncx><navMap><navPoint><navLabel><text>First</text></navLabel><content src="p1.xhtml"/>
		<navPoint><navLabel><text>Second</text></navLabel><content src="p2.xhtml#missing"/></navPoint></navPoint></navMap></ncx>`

	tests := []struct {
		name  string
		files map[string]string
		want  []book.ContentsEntry
		title string
	}{
		{"headings", epubFiles(pages...), fromHeadings, "One"},
		{"navigation document", navigation, []book.ContentsEntry{
			{Title: "Part I"}, {Title: "First", Depth: 1}, {Title: "End", Section: 1, Block: 1}}, "Part I"},
		{"ncx", ncx, []book.ContentsEntry{{Title: "First"}, {Title: "Second", Depth: 1, Section: 1}}, "First"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := mustConvert(t, test.files)
			if !slices.Equal(result.Contents, test.want) {
				t.Errorf("got  %+v\nwant %+v", result.Contents, test.want)
			}
			if result.Sections[0].Title != test.title {
				t.Errorf("section title = %q, want %q", result.Sections[0].Title, test.title)
			}
		})
	}
}

func TestImages(t *testing.T) {
	files := epubFiles(`<p><img src="a%20b.png" alt="A"/></p>
		<svg xmlns:xlink="http://www.w3.org/1999/xlink"><image xlink:href="a b.png"/></svg>
		<figure><img src="ok.svg" alt=""/><figcaption>Cap</figcaption></figure>
		<p><img src="bad.svg" alt="Bad"/><img src="https://example.com/x.png" alt="Remote"/><img src="page.png" alt="Fake"/></p>
		<svg viewBox="0 0 1 1"><path d="M0 0"/></svg><svg onload="x()"><path d="M0 0"/></svg>`)
	addItem(files, `<item id="c" href="a%20b.png" media-type="image/png" properties="cover-image"/>`)
	files["OEBPS/a b.png"] = png
	files["OEBPS/ok.svg"] = `<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`
	files["OEBPS/bad.svg"] = `<svg xmlns="http://www.w3.org/2000/svg"><script>x()</script></svg>`
	files["OEBPS/page.png"] = `<html><script>x()</script></html>`

	dir := t.TempDir()
	result, err := Convert(t.Context(), writeEPUB(t, files), dir, importer.DefaultLimits, ignoreProgress)
	if err != nil {
		t.Fatal(err)
	}
	want := []book.Block{
		{Kind: book.Image, HTML: `<img src="images/0001.png" alt="A"/>`},
		{Kind: book.Image, HTML: `<img src="images/0001.png" alt=""/>`},
		{Kind: book.Image, HTML: "<figure><img src=\"images/0002.svg\" alt=\"\"/>\n<figcaption>Cap</figcaption></figure>", Text: "\nCap"},
		{Kind: book.Text, HTML: "<p>BadRemoteFake</p>", Text: "BadRemoteFake"},
		{Kind: book.Image, HTML: `<img src="images/0003.svg" alt=""/>`},
	}
	if got := result.Sections[0].Blocks; !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", describe(got), describe(want))
	}
	if result.Cover != "0001.png" {
		t.Errorf("cover = %q", result.Cover)
	}
	stored, err := os.ReadDir(dir)
	if err != nil || len(stored) != 3 {
		t.Errorf("stored %v, error %v", stored, err)
	}
}

func TestUnsafeSVG(t *testing.T) {
	inside := func(content string) string { return `<svg xmlns="http://www.w3.org/2000/svg">` + content + `</svg>` }
	unsafe := []string{
		inside(`<a href="https://example.com"/>`),
		inside(`<image href="file:///etc/passwd"/>`),
		inside(`<rect onclick="x()"/>`),
		inside(`<foreignObject/>`),
		inside(`<style>@import "x.css";</style>`),
		inside(`<rect fill="url(https://example.com/x)"/>`),
		inside(`<style>a{background:u\72l(x)}</style>`),
		inside(`<set to="javascript:x()"/>`),
		`<?xml-stylesheet href="x.css"?>` + inside(""),
		`<!DOCTYPE svg [<!ENTITY a "b">]>` + inside(""),
		`<svg><g></svg>`,
		`<html/>`,
		``,
	}
	for _, data := range unsafe {
		if isSafeSVG([]byte(data)) {
			t.Errorf("accepted %s", data)
		}
	}
	safe := inside(`<defs><linearGradient id="g"/></defs><rect fill="url(#g)"/><use href="#g"/>`)
	if !isSafeSVG([]byte(safe)) {
		t.Errorf("rejected %s", safe)
	}
}

func TestHostileMarkupIsRemoved(t *testing.T) {
	result := mustConvert(t, epubFiles(`<p onclick="x()">a<script>x()</script></p>
		<p><a href="javascript:x()">b</a><a href="data:text/html,x">c</a><a href="//example.com/x">d</a></p>
		<iframe src="https://example.com"></iframe><a href="https://ok.test" onclick="x()" target="_blank" ping="https://example.com">h</a><object data="x"></object><video src="x"></video>
		<form action="https://example.com"><input name="x"/><p>e</p></form>
		<p style="background:url(https://example.com/x)">f</p><link rel="stylesheet" href="https://example.com"/>
		<p>&lt;a href="#link-0"&gt;&lt;script&gt;</p><math><mi xlink:href="https://example.com">g</mi></math>
		<img src="x" onerror="x()"/><base href="https://example.com/"/>`))
	for _, block := range result.Sections[0].Blocks {
		if strings.Contains(block.HTML, "&lt;") {
			continue
		}
		for _, bad := range []string{"script", "example.com", "onclick", "onerror", "iframe", "style", "form", "x()", "data:"} {
			if strings.Contains(block.HTML, bad) {
				t.Errorf("%q survived in %s", bad, block.HTML)
			}
		}
	}
}

func TestEncodings(t *testing.T) {
	files := epubFiles("<p>a</p>")
	page := []byte{0xFF, 0xFE}
	for _, r := range `<?xml version="1.0" encoding="UTF-16"?><html><body><p>é</p></body></html>` {
		page = append(page, byte(r), byte(r>>8))
	}
	files["OEBPS/p1.xhtml"] = string(page)
	if got := mustConvert(t, files).Sections[0].Blocks[0].Text; got != "é" {
		t.Errorf("got %q", got)
	}
}

func TestBadBooks(t *testing.T) {
	edit := func(change func(files map[string]string)) map[string]string {
		files := epubFiles("<p>text</p>")
		change(files)
		return files
	}
	encryption := func(algorithm string) string {
		return `<encryption><EncryptedData><EncryptionMethod Algorithm="` + algorithm + `"/></EncryptedData></encryption>`
	}
	tests := []struct {
		name  string
		files map[string]string
		want  error
	}{
		{"no package file", edit(func(f map[string]string) { delete(f, "OEBPS/book.opf") }), importer.ErrDamaged},
		{"broken package file", edit(func(f map[string]string) { f["OEBPS/book.opf"] = "<package" }), importer.ErrDamaged},
		{"no pages", edit(func(f map[string]string) { delete(f, "OEBPS/p1.xhtml") }), importer.ErrDamaged},
		{"empty page", epubFiles("<p> </p>"), importer.ErrDamaged},
		{"deep nesting", epubFiles(strings.Repeat("<div>", 10_000)), importer.ErrDamaged},
		{"path escape", edit(func(f map[string]string) { f["../evil.txt"] = "x" }), importer.ErrDamaged},
		{"absolute path", edit(func(f map[string]string) { f["/etc/evil"] = "x" }), importer.ErrDamaged},
		{"protected", edit(func(f map[string]string) {
			f["META-INF/encryption.xml"] = encryption("http://www.w3.org/2001/04/xmlenc#aes128-cbc")
		}), importer.ErrProtected},
		{"protected by an unknown method", edit(func(f map[string]string) {
			f["META-INF/encryption.xml"] = `<encryption><EncryptedData/></encryption>`
		}), importer.ErrProtected},
		{"obfuscated font", edit(func(f map[string]string) {
			f["META-INF/encryption.xml"] = encryption("http://www.idpf.org/2008/embedding")
		}), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := convert(t, test.files); !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestLimits(t *testing.T) {
	files := epubFiles("<p>" + strings.Repeat("a", 5000) + "</p><img src='big.png'/>")
	files["OEBPS/big.png"] = png + strings.Repeat("a", 5000)
	path := writeEPUB(t, files)
	tests := []struct {
		name   string
		change func(l *importer.Limits)
	}{
		{"number of files", func(l *importer.Limits) { l.ArchiveFiles = 2 }},
		{"page", func(l *importer.Limits) { l.HTMLBytes = 4000 }},
		{"image", func(l *importer.Limits) { l.ImageBytes = 4000 }},
		{"total", func(l *importer.Limits) { l.UnpackedBytes = 8000 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			limits := importer.DefaultLimits
			test.change(&limits)
			_, err := Convert(t.Context(), path, t.TempDir(), limits, ignoreProgress)
			if !errors.Is(err, importer.ErrTooLarge) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestStop(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	path := writeEPUB(t, epubFiles("<p>a</p>", "<p>b</p>"))
	_, err := Convert(ctx, path, t.TempDir(), importer.DefaultLimits, func(int, int) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}
