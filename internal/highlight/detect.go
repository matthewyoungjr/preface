package highlight

import (
	"regexp"
	"strings"
)

// cue is a sign of one language. A sign with weight 3 almost never appears in another language.
type cue struct {
	language string
	weight   int
	pattern  *regexp.Regexp
}

func newCue(language string, weight int, pattern string) cue {
	return cue{language, weight, regexp.MustCompile(`(?m)` + pattern)}
}

// certain is the lowest score for a label, and the lead that it needs over the next language.
const (
	certain = 3
	lead    = 2
)

var cues = []cue{
	newCue("go", 3, `^package \w+$`),
	newCue("go", 3, `^\s*func (\(\w+ \*?[\w.]+\) )?\w*\([^)]*\) ?(\(?[\w*\[\]., ]+\)? ?)?\{$`),
	newCue("go", 3, `:= range |\bif err != nil\b|\bchan<- |<-chan |\bmap\[\w+\][\w*\[{]|\binterface ?\{|^type \w+ (struct|interface|func|\[\]|map\[)`),
	newCue("go", 2, `\bfmt\.\w+\(|\bmake\(|\[\]\w+\{|\bgo func\(|\bcase \*?\w+\.\w+:$|\bdefer \w`),
	newCue("go", 2, `^\s*\w+(, \w+)* := `),
	newCue("go", 1, `^\s*(for|if|switch) .*\{$|\bnil\b|^\s*(var|const) \w+ `),

	newCue("rust", 3, `^\s*(pub )?(async )?(unsafe )?fn \w+(<[^>]+>)?\(`),
	newCue("rust", 3, `^\s*let mut \w|^\s*impl(<[^>]+>)? .*\{|\b(println|vec|format|assert_eq|panic)!|^\s*#!?\[\w+|^\s*use (std|crate|super)::`),
	newCue("rust", 2, `\) -> [\w&<>:\[\]]+ \{|&mut |&self\b|\bmatch \w.*\{|\w::<|\.unwrap\(\)|::new\(`),
	newCue("rust", 1, `^\s*(pub )?(struct|enum|trait|mod) \w|\blet \w+(: [\w<>&]+)? = |=> `),

	newCue("python", 3, `^\s*(async )?def \w+\(.*\)( -> .+)?:|^>>> |^\s*(elif .*|except.*|if __name__ == .*):$`),
	newCue("python", 3, `^\s*class \w+(\([\w., ]*\))?:$|^from [\w.]+ import |^\s*for \w+(, \w+)* in .+:$`),
	newCue("python", 2, `^import \w+( as \w+)?$|\bself\.\w|^\s*(if|while|else|try|with)\b.*:$|\bprint\(`),
	newCue("python", 1, `\b(None|True|False)\b|\blen\(|\brange\(|^\s*#`),

	newCue("java", 3, `\bpublic static void main\b|\bSystem\.out\.|^import (static )?java|^\s*@(Override|Autowired|Test)\b`),
	newCue("java", 2, `^\s*(public|private|protected)( static)?( final)? [\w<>\[\], ]+ \w+( =.*;|;|\(.*)|^package [\w.]+;|\bthrows \w+Exception|\bextends \w+|\bimplements \w+`),
	newCue("java", 1, `\bnew \w+(<.*>)?\(|\bString\b|\bfinal \w`),

	newCue("csharp", 3, `^using [\w.]+;|\bConsole\.Write|^namespace [\w.]+|\{ get; (private )?(set; )?\}|\basync Task\b`),
	newCue("csharp", 1, `\bvar \w+ = new |\bstring \w|\bpublic (class|override|virtual)\b`),

	newCue("cpp", 3, `\bstd::\w|^\s*template ?<|\bcout ?<<|^#include <(iostream|vector|string|map|memory|algorithm|atomic|thread)>`),
	newCue("c", 3, `^#include ["<][\w/.]+\.h[">]|\bprintf\(".*\\n"|\bmalloc\(|\bsizeof\(|\bstruct \w+ \*\w`),
	newCue("c", 2, `^\s*#(define|ifdef|ifndef|endif)\b|^(static )?(const )?(int|void|char|double|size_t|uint\d+_t) \*?\w+\([^)]*\) ?\{?$|\bchar \*`),
	newCue("c", 1, `^\s*(int|char|float|double|long) \*?\w+( = .*|\[.*\].*)?;|->\w`),

	newCue("typescript", 3, `^\s*(export )?(interface|type) \w+(<\w+>)? (= )?\{|\w\??: (string|number|boolean|void|any)(\[\])?[;,)= ]`),
	newCue("javascript", 3, `\bconsole\.log\(|\bdocument\.\w|\brequire\(['"]|\bmodule\.exports\b|===|^\s*(export )?(async )?function\*? \w*\(.*\{$`),
	newCue("javascript", 2, `^\s*(const|let) (\w+|\{.*\}|\[.*\]) = .*;?$|\) => |\b(async|await) \w|^import .* from ['"]`),
	newCue("javascript", 1, `^\s*var \w+ = |\bnull\b|\bfunction ?\(`),

	newCue("ruby", 3, `^\s*def (self\.)?\w+[?!]?(\(.*\))?$|\bdo \|[\w, ]+\||^\s*require ['"]|^\s*(attr_accessor|attr_reader|elsif)\b|^\s*puts ["\w#]|\.each \{`),
	newCue("ruby", 1, `^\s*end$|^\s*module \w|@\w+ = |\bnil\b`),

	newCue("php", 3, `<\?php|\$this->|^\s*(public |private )?function \w+\(\$`),

	newCue("sql", 3, `(?i)^\s*(select\b[^;]*\bfrom|insert into|update \S+ set|delete from|create (unique |temporary )?(table|index|view|function|database|extension)|alter table|drop (table|index|view)|with \w+ as \()`),
	newCue("sql", 3, `^\s*(SELECT|WHERE|GROUP BY|ORDER BY|(LEFT |RIGHT |INNER )?JOIN|HAVING|LIMIT \d|EXPLAIN|BEGIN;|COMMIT;)`),

	newCue("shell", 3, `^\s*[$%] [\w./~]|^#!.*\b(ba|z)?sh\b|^\s*(sudo|apt-get|brew|npm|pip3?|curl|cd|mkdir|export|echo|chmod|docker|kubectl) \S`),
	newCue("shell", 3, `^(git|go|cargo|python3?|make|yarn) [a-z-]+( [\w./:@<>=-]+)*$`),
	newCue("shell", 1, `\s--?\w[\w-]*( |=|$)|\$\{?\w+|\s\| \w`),

	newCue("json", 3, `\A\s*[\[{]\s*"[^"]+"\s*:\s*[^=]`),
	newCue("yaml", 2, `\A(---\n|(#.*\n)*[\w-]+:( [^{}();]*)?\n(\s*- |\s+)?[\w-]+:)`),
	newCue("yaml", 1, `^\s+- [\w-]+(: |$)|^\s*(apiVersion|kind|version|services|image|name):`),
	newCue("html", 3, `(?i)<!doctype html|^\s*</?(html|head|body|div|p|span|script|style|table|form|input|button|ul|li|a|h\d|img)\b[^>]*>`),
	newCue("xml", 3, `^\s*<\?xml|\bxmlns(:\w+)?=`),
	newCue("css", 3, `^\s*[.#@]?[\w-]+([ ,.:#>][\w-]+)* \{\s*\n?(\s*[\w-]+: [^;{}]+;\s*)+\}`),
	newCue("diff", 3, `^(diff --git |@@ -\d+(,\d+)? \+\d+)`),
}

// score adds the weights of the signs that appear.
func score(code string) map[string]int {
	scores := map[string]int{}
	for _, c := range cues {
		if c.pattern.MatchString(code) {
			scores[c.language] += c.weight
		}
	}
	return scores
}

// detect returns the language of a listing, or nothing when it is not certain. A wrong label is worse than none.
func detect(code string) string {
	switch {
	case startsWithPrompt.MatchString(code):
		return "shell"
	case strings.Contains(code, "\n@@ -"):
		return "diff"
	}
	best, highest, next := "", 0, 0
	for language, points := range score(code) {
		if points > highest {
			best, highest, next = language, points, highest
		} else {
			next = max(next, points)
		}
	}
	if highest < certain || highest-next < lead {
		return ""
	}
	return best
}

var startsWithPrompt = regexp.MustCompile(`\A\s*[$%] [\w./~]`)
