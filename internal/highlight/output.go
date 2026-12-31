package highlight

import "regexp"

// outputSigns are lines that programs write, and people do not. They look at the text as it is.
var outputSigns = signs(
	`^Traceback \(most recent call last\)|^[\w.]*(Error|Exception|Warning): |^panic: |^goroutine \d+ `,
	`^\s+at [\w.$<>\[\] ]+ ?\(|^\s+at .*:\d+(:\d+)?\)?$`,
	`^(fatal )?(error|warning|note)(\[\w+\])?: \S`,
	`^\s*\S+:\d+(:\d+)?: \S|^\s*--> \S+:\d+`,
	`^=== RUN |^\s*(PASS|FAIL|FAILED|ok|--- (PASS|FAIL))[ :\t]`,
	`^[=_]{5,} .* [=_]{5,}$|^\+[-=+]{5,}\+$|^[ \t]*[-+| ]*-{3,}(\+|\|)-{3,}`,
	`^\s*[│├└┌]|^\s*[✓✔✗✘●✖×] `,
	`^Tests?( Suites| Files)?: +\d|\b\d+ (passed|failed)\b|^running \d+ tests?`,
	`^\[?\d{4}-\d\d-\d\d[T ]\d\d:\d\d`,
	`^npm (ERR|WARN)|\A[Uu]sage: \S|^Segmentation fault|^#\d+ `,
	`^[\da-f]{6,8}:? ([\da-f]{2,4} )+`,
	`^\s*(Expected|Actual|Value of)(: |:$)`,
	`\A\s*-{5,}$`,
	`\A[^\n]*\n-[- ]{4,}$`,
	// A list of files.
	`\A(\.(/[\w.-]+)*\n?){2,}\z`,
)

var startsAsSession = regexp.MustCompile(`\A\s*((\$|%|>>>|#!) ?\S|(?i:select|explain)\s)`)

// isOutput is true for program output and error messages. A session starts with a command or a query, so it is not only output.
func isOutput(text string) bool {
	return !startsAsSession.MatchString(text) && matchesAny(outputSigns, text)
}
