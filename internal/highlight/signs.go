package highlight

import "regexp"

// language has the signs of one code language. The signs look at code without the words in strings and comments.
type language struct {
	name string
	// One sure sign is enough.
	sure []*regexp.Regexp
	// Two weak signs are needed.
	weak []*regexp.Regexp
	// One sign against rules the language out.
	against []*regexp.Regexp
}

func signs(patterns ...string) []*regexp.Regexp {
	compiled := make([]*regexp.Regexp, len(patterns))
	for i, pattern := range patterns {
		compiled[i] = regexp.MustCompile(`(?m)` + pattern)
	}
	return compiled
}

const sqlThings = `(table|index|view|function|database|extension|schema|policy|trigger|type|role|user|procedure|sequence|publication|domain)`

// A call with the name of an argument is in Swift, Dart, C# and others.
const namedArgument = `\w\(\s*\w+: (""|''|[A-Z]\w+\.\w+)`

var goSure = signs(
	`^package \w+$`,
	`^\s*func \((\w+ )?\*?\w[\w.\[\], ]*\) \w+\(|= iota\b`,
	`^func \w+(\[[^\]]*\])?\([^:]*\)[^:\n]*\{$`,
	`:= range |\bif err != nil\b|\bchan<- |<-chan |\bchan \w+\b|\bmap\[[\w.]+\][\w*\[{]|\binterface ?\{\}|\bgo func\(`,
	`^\s*type \w+(\[[^\]]*\])? (struct|interface|func|map|\[|(string|int|byte)$)|^(const|var) \($`,
	`\[\]\*?(struct ?\{|(string|byte|int|error|any)\b)|\bfunc\(\w+ \*?\w+\.\w+|\bfmt\.[A-Z]\w+\(`,
	`^import \($|^\s*\w+, (err|ok|_) :?= |, (err|ok) := `,
)

// languages does not have HTML and XML, because their tags are enough. See markupOf.
var languages = []language{
	{
		name: "go",
		sure: goSure,
		weak: signs(
			`(^|\s)\w+(, \w+)* := `,
			`\bnil\b`,
			`^\s*(for|if|switch) [^(\n].*\{$`,
			`\bfunc\(`,
			`\bmake\(|\bappend\(|\bdefer \w`,
			`\w\.[A-Z]\w*\(`,
			`^\s*var \w+ [\w*\[]`,
			`&\w+(\.\w+)?\{`,
			`^\s*(return|case) .*\bnil\b|^\s*""$`,
		),
		against: signs(`;$`, `=> `, `\blet \w`, `\bfunc \w+.*->`, `\$\w+ = `),
	},
	{
		name: "python",
		sure: signs(
			`^\s*(async )?def \w+(\[.*\])?\([^{}]*\)( -> [^\n]+)?:( |$)`,
			`^>>> \S`,
			`^\s*from [\w.]+ import [\w(*]`,
			`^\s*(elif .*|except.*|finally|if __name__ == .*):$`,
			`^\s*class \w+(\[.*\])?(\([^()]*\))?:$`,
			`^\s*(async )?with .+ as \w+:$|^\s*(async )?for \w+(, \w+)* in .+:$|\blambda( \w+(, \w+)*)?: `,
			`^import \w+ as \w+$`,
		),
		weak: signs(
			`^\s*import [a-z][\w.]*(, \w+)*$`,
			`\b(None|True|False)\b`,
			`\bself\.\w|\bcls\b`,
			`\bprint\(`,
			`^\s*(if|while|else|try|with)\b.*:$`,
			`\bnot in\b|\bis not\b|\bis None\b`,
			`\b(len|range|isinstance|dict|list|str|enumerate|super)\(`,
			`^\s*(raise|assert|yield|pass|async with)\b`,
			`\bfor \w+(, \w+)* in `,
			`^\s*@\w+(\.\w+)*(\(.*\))?$`,
			`\bimport \w+; `,
		),
		against: signs(`\{$\n.*;$`, `;$`, `\b(var|let|const|val|fun|func|function) \w`, `^\s*end$`, `=> `, `^\s*\} `),
	},
	{
		// These signs are also in TypeScript. See relatives.
		name: "javascript",
		sure: signs(
			`(^|[^=!])[!=]==([^=]|$)`,
			`\bconsole\.(log|error|warn|info|table|dir)\(`,
			`\b(document|window|globalThis|process)\.\w`,
			`^\s*(export )?(const|let|var) (\{[^}]*\}|\[[^\]]*\]) = `,
			`= require\(|\bmodule\.exports\b|^exports\.\w+ = |\bimport\(`,
			`^\s*(export )?(default )?async function|\basync (\w+|\([^)]*\)) => |\bfunction ?\([^)]*\) ?\{|^\s*function\*? \w+\(\w[^)]*\) ?\{`,
			`^\s*export (const|default|function|class|async|let|\{)`,
			`^\s*import ([\w*{][^;"']*from )(""|'')|^\s*import (""|'');?$`,
			`\bPromise\.(all|race|resolve|reject)|\bnew Promise\(`,
			`^\s*(const|let|var) \w+ = (await |async |new |function|\(.*\) =>|`+"``"+`)`,
			`\.(addEventListener|querySelector(All)?|getElementById|appendChild)\(`,
			`\.prototype\.|\bconstructor\(`,
		),
		weak: signs(
			`^\s*(const|let|var) \w+ = `,
			`\) => |\b\w+ => `,
			`\bawait \w`,
			`\bnull\b|\bundefined\b`,
			`\bnew [A-Z]\w*\(`,
			`\bthis\.\w`,
			`\.(forEach|map|filter|then|reduce|push|join)\(`,
			`\btypeof \w|\binstanceof \w`,
			`^\s*class \w+( extends [\w.]+)? \{`,
			`^\s*function\*? \w+\(\) ?\{`,
			`^\s*(if|for|while) \(.*\) \{$`,
			"``",
		),
		against: signs(`:= `, `\bfn \w`, `\bfn\([\w, ]*\) \{`, `^(const|var|import|type) \($`, `\blet mut\b`, `^\s*func `, `\w->\w`, `^\s*(export |extern )?var \w+ \w`, `@import\(`, `^\s*#include`,
			`^\s*using `, `\w::\w`, `\$\w+(->| = |, |\))`, `\|\w+\| \{`, `\b(try|orelse) \w+\.`, namedArgument, `\blet \w+ = try\b`, `^\s*(final|val|fun) \w`,
			`^\s*(public |private |protected |static |final )+[\w<>]+ \w+ ?[=;(]`),
	},
	{
		name: "typescript",
		sure: signs(
			`[\w?)\]]: (string|number|boolean|void|any|unknown|never|undefined|null)(\[\])?( ?[;,)=|&]| \{)`,
			`^\s*(export )?(declare )?type \w+(<.*>)? =( |$)`,
			`^\s*(export )?interface \w+(<.*>)?( extends [\w<>, ]+)? \{\n\s*(readonly )?(""|''|\w+)\??: `,
			`\bas (const|any|unknown|string|number)\b|\bsatisfies \w|\bkeyof \w|\binfer \w`,
			`\b(private|public|protected|readonly) (readonly )?\w+\??: \w`,
			`^\s*(export )?declare (const|module|function|let|global|class|namespace)\b`,
			`\b(Promise|Array|Record|Partial|Readonly|Set|Map|Pick|Omit)<[\w{\[]`,
			`\b(const|let) \w+: [\w<>\[\]{(|" ]+ = `,
			`^\s*import type |<typeof \w|\w!\.\w|\w \}: (\{|[A-Z])`,
			`\(\w+\??: [A-Z]\w*(<.*>)?(\[\])?(, |\)).*(\{|=>)`,
			`\bconstructor\((public|private|protected|readonly) |\b(public|private|protected) (get|set|constructor)\b|^\s*import \w+ = require\(|^\s*(async )?function \w+<\w`,
		),
		against: signs(`:= `, `\bfn \w`, `\blet mut\b`, `^\s*(suspend )?(func|fun) `, `\$\w+( = |->|, |\))`, `\w->\w`, `^\s*#include`, `\w::\w`, `\bval \w`, `^\s*using `,
			`\) -> `, `\blet \w+: (\w+|\[\w+\]) = .*[^;,{(\[\s]\s*$`, `^\s*(final|late) `, `\w<[\w<>, ]+> \w+\(`, namedArgument),
	},
	{
		name: "css",
		sure: signs(
			`^([^\n{};=]|\[[^\]\n]*\])*[^\n{};=( ] ?\{\s*\n?\s*(--)?[a-z][\w-]*\s*:[^{};=]+;`,
			`\A(\s*(--|-)?[a-z][\w-]*: [^;{}=]+;)+\s*\z`,
			`^\s*@(import|source|plugin|config|reference) (""|'')`,
			`^\s*@(media|supports|keyframes|font-face|charset|layer|container|property|page|tailwind|apply)\b[^\n]*[{;]$`,
			`^\s*[a-z]+(-[a-z]+)+: [^;{}]+;$`,
			`\A\s*([.#:]?[a-z][\w-]*|\*|&)([ >+~,.:#\[(][^\n{};=|]*)?\{\s*\}`,
		),
		against: signs(`\b(interface|class|function|const|let|var|type|struct|enum|return|new|void|public|private|namespace)\b |\b(function|return|if|while) ?\(`, `^\s*(while|if|for|switch|else|try|do)\b`, `\w\(\);`, `:= `, `\$\w+->`, `^\w+\.[A-Z]\w*\{`),
	},
	{
		name: "rust",
		sure: signs(
			`^\s*(pub(\([\w ]+\))? )?(const |async |unsafe |extern (""|'') )*fn \w+(<[^\n]*>)?\([^)]*\)( ->[^\n]*)?\s*(\{|where\b|;)`,
			`\blet mut \w|\bfor<'\w+>|&'\w+ |&mut \w|&self\b|&str\b|<'\w+>`,
			`^\s*(unsafe )?impl\b(<[^\n]*>)? [\w<>:&' ]+.*\{`,
			`\b(println|print|eprintln|vec|format|assert|assert_eq|assert_ne|panic|write|writeln|matches|todo|unimplemented|macro_rules)! ?[(\[{]?`,
			`^\s*#!?\[(derive|cfg|test|tokio|allow|deny|warn|arg|command|macro|inline|repr|must_use|doc|feature|global|path|clap|serde)\w*`,
			`^\s*(pub )?use (std|crate|super|self|core|alloc)::`,
			`^\s*(pub )?use [a-z]\w*(::\w+)*::(\{|\*|\w+;)`,
			`\bpub\((crate|super)\)|\.await\b|\.unwrap\(\)|\.iter\(\)|::<\w|\.collect\(\)|\bdyn [A-Z]`,
			`\) -> (Self|Result|Option|Box|impl|Vec|String)\b`,
		),
		weak: signs(
			`\blet \w+(: [^=\n]+)? = `,
			`\bmatch [^\n]*\{$`,
			`^\s*(\w+(::\w+)*(\(.*\))?|_) => `,
			`\b(Some|None|Ok|Err)\b([(),;]| =>|$)`,
			`\b(Vec|Option|Result|Box|Rc|Arc|HashMap)<`,
			`^\s*(pub )?(struct|enum|trait|mod) \w`,
			`\b([iu](8|16|32|64|128|size)|f(32|64))\b`,
			`\w+::\w+`,
			`\?;$`,
			`\bpub \w`,
			`\bfn \w+`,
			`^\s*(pub )?(const|static|type) [A-Z]\w*(: | = )`,
			`\bString::|\.to_string\(\)|\.into\(\)|\bself\.\w`,
		),
		against: signs(`@\w+\(`, `^\s*(pub )?(const|var) \w+ = `, `\bcomptime\b`, `\$\w+->`, `^\s*#include`, `^\s*using `, `\b(std|fmt)::(string|cout|vector|format|print)\b.*<<`,
			`^\s*(public|private|protected)\b`, `\) ![\w]+ \{`, `\bnew \w+`, `\bfunction\b`),
	},
	{
		// These signs are also in C++. See relatives.
		name: "c",
		sure: signs(
			`^\s*#\s*include\s*(<|"")`,
			`^\s*#\s*(define \w|ifdef|ifndef|endif|undef|pragma)`,
			`\b(char|void|int|float|double|FILE|size_t|struct \w+|\w+_t) ?\*+ ?\*?\w`,
			`^\s*typedef (struct|enum|union|unsigned|int|char|void)\b`,
			`\b(malloc|calloc|realloc|strlen|strcmp|strncmp|strcpy|strncpy|memcpy|memset|fprintf|snprintf|sprintf|strdup)\(`,
			`\bconst \w+ \*\w|\bunsigned (int|char|long|short)\b|\bsizeof\(`,
			`\bint main\(`,
			`\bstruct \w+ \w+( = \{|;|\[)`,
		),
		weak: signs(
			`^(static |inline |const |extern |unsigned )*(void|int|char|float|double|long|bool|size_t|\w+_t) \w+\(`,
			`\w->\w`,
			`\bprintf\(""`,
			`\bNULL\b`,
			`^\s*(int|char|float|double|long|short|\w+_t) \w+(\[.*\])?( = [^\n]*)?;`,
			`\bgoto \w+;|^\w+:$`,
			`[(,] ?&\w+[),.\[]`,
			`^\s*(if|for|while) \(.*\) ?\{?$`,
			`^\s*(static|struct|enum) \w`,
			`^\s*free\(`,
			`\breturn -?\d+;`,
		),
		against: signs(`\$\w`, `^\s*using [A-Z]`, `\bfunction\b`, `^\s*import `, `\bpublic (class|static|void)\b`, `\bString\b`, `=> `, `\bfn \w`,
			`\b(const|let|var) \w+ = `, `:= `, `\bnew \w+\(`, `\bawait\b`, `\bfinal\b`),
	},
	{
		name: "cpp",
		sure: signs(
			`\bstd::\w+(<|::|\(|&| \w|;|,|\))|\bcout ?<<|\bcerr ?<<|\bnullptr\b|\bstatic_cast<|\breinterpret_cast<|\bdynamic_cast<`,
			`^\s*template ?<`,
			`^\s*#include <\w+>|^\s*#include (<[\w/]+|"")\.hpp`,
			`^\s*#include <[\w/]+\.hpp>`,
			`^\s*using namespace \w|^\s*using (::)?[a-z]\w*(::\w+)+;`,
			`^\s*(public|private|protected):$`,
			`\bconst [\w:<>]+ ?& ?\w|\bbenchmark::|\btesting::|\bnlohmann::`,
			`\bauto( |[&*]+ ?| [&*]+)\w+ (=|:) `,
			`\bvirtual \w[^\n]*(= 0;|override|\);)|\bnoexcept\b|\bconstexpr\b|\bconsteval\b|\boperator ?(\[\]|\(\)|[=+\-*/<>!]{1,2}|\w+) ?\(|~\w+\(\)`,
			`\b(EXPECT|ASSERT)_[A-Z_]+\(|^\s*TEST(_F|_P)?\(|\bMOCK_METHOD\(|\bON_CALL\(|^\s*BENCHMARK\w*\(`,
			`\benum class \w|\bnew \w+\[|\bdelete(\[\])? \w`,
			`\w& \w+[,)]`,
			`^(class|struct) \w+ (final )?: (public|private) `,
			`\b(int|void|bool|char|double|\w+_t|std::\w+) \w+::~?\w+\(`,
		),
		weak: signs(
			`\b[a-z]\w*::\w+\(`,
			`^\s*using \w`,
			`\bclass \w+`,
			`\.(push_back|size|begin|end|c_str|at)\(`,
			`^\s*(const |static )*[a-z]\w*::\w+ \w+`,
			`^\s*\w+ \w+;$`,
		),
		against: signs(`\$\w`, `^\s*using [A-Z][\w.]*;`, `\bfunction\b`, `^\s*import `, `\blet \w`, `\bfn \w`, `\bimpl\b`, `=> `, `^\s*use \w`,
			`\bpublic (class|static|void)\b`, `:= `, `\bnew \w+\(\)$`, `^\s*#!?\[`, `\bfinal \w+ \w+ =`),
	},
	{
		name: "php",
		sure: signs(
			`<\?(php\b|=)`,
			`\$\w+->\w`,
			`^\s*(return )?\$\w+(\[.*\])* \.?= [^\n]`,
			`\$this\b`,
			`^\s*use (function )?[A-Z]\w*(\\\w+)+( as \w+)?;`,
			`\b(function|fn) ?&?\w*\([^)]*\$\w`,
			`\b[A-Z]\w*::\w+\([^\n]*\$\w`,
			`^namespace \w+(\\\w+)*;`,
			`\bnew \\?\w+(\\\w+)+`,
			`\bforeach \(\$`,
		),
		weak: signs(
			`\b[A-Z]\w*::\w+`,
			`^\s*->\w+\(`,
			`(""|'') => `,
			`\becho `,
			`\$\w+\b`,
			`\barray\(|\bisset\(|\bcount\(`,
			`^\s*(public|protected|private)( static)? function \w+\(`,
			`\bfunction ?\w*\([^)]*\)(: \??\w+)?`,
			`\bfn ?\([^)]*\) =>`,
			`\b\w+::class\b`,
		),
		against: signs(`\A\s*<[^?]`, `^\s*[$#%] \w`, `\bmy \$`, `\blet \w`, `\bconst \w+ = \w+\(`, `^\s*(export|local|fi|done|esac)\b`, `^\s*\w+ ?\(\) ?[({]`, `^\s*def \w`),
	},
	{
		name: "zig",
		sure: signs(
			`@(as|import|sizeOf|This|TypeOf|typeInfo|typeName|embedFile|memcpy|memset|compileError|compileLog|panic|min|max|field|hasDecl|call|divTrunc|mod|rem|splat|alignOf|cImport|cInclude|export|extern|\w+(Cast|From\w+|Exact|WithOverflow|Load|Store))\(`,
			`\bcomptime\b|\berrdefer\b`,
			`\) (callconv\(.*\) )?(anyerror)?![\w*\[\]?.]+ (\{|=)`,
			`^\s*(pub )?(export |extern (""|'')? ?|inline |noinline )*fn \w+\([^{};]*\) ([\w.*?\[\]]|const )+\s*[{;]`,
			`\bstd\.(debug|mem|testing|heap|io|ArrayList|fmt|math|os|fs|posix|process)\b`,
			`^\s*test( (""|\w+))? \{`,
			`\b(const|var) \w+: (\?|\*|\[[\w:*]*\]|const )*([iu]\d+|usize|isize|f16|f32|f64|bool|anyerror)\b[^\n]*=`,
			`= (packed |extern )?(struct|enum|union|error|opaque)( ?\([^\n]*\))? ?\{`,
			`\bcatch \|\w+\||\bcatch unreachable|\borelse\b|\bwhile \(.*\) : \(`,
			`\bpub const \w+ = `,
		),
		weak: signs(
			// TypeScript and others declare names in the same way, so this is one sign.
			`^\s*(const|var) \w+( = [^\n]*;$|: )`,
			`\btry \w`,
			`^\s*_ = `,
			`\.\{`,
			`\bunreachable\b|\bundefined\b`,
			`\|\w+(, \w+)?\| \{?`,
			`\b([iu]\d+|usize)\b`,
			`\bfn \w+\(`,
			`\bexpect\(|\bexpectEqual\(`,
			`\berror\.\w`,
			`^\s*defer `,
			`^\s*(pub|export) `,
		),
		against: signs(`\bconsole\.`, `\bfunction\b`, `=== `, `\blet \w`, `\bnew \w`, `\bfn \w+.*->`, `^\s*#include`, `:= `, `\bawait\b`, `\) => \{`),
	},
	{
		name: "sql",
		sure: signs(
			`(?i)\A\s*select\s[^{}]*(\bfrom\b|;\s*$|\n)`,
			`(?i)^\s*insert into \S+|^\s*update \S+\s+set\s|^\s*delete from \S`,
			`(?i)^\s*create (or replace )?(temp(orary)? |unique |materialized |recursive )*`+sqlThings+`\b`,
			`(?i)^\s*(alter|drop) `+sqlThings+`\b`,
			`(?i)^\s*with (recursive )?\w+ as \(|^\s*(grant|revoke) [\w, ]+ on\b|^\s*(begin|commit|rollback);`,
			`^\s*(SELECT|WHERE|GROUP BY|ORDER BY|HAVING|LIMIT \d|UNION|VALUES|((LEFT|RIGHT|INNER|OUTER|FULL|CROSS) )*JOIN|FROM \w+( AS)? \w+$)\b`,
			`^SET (@|GLOBAL|SESSION|LOCAL)`,
			`^(EXPLAIN|TRUNCATE|VACUUM|ANALYZE|PRAGMA|MERGE INTO|CREATE|DROP|ALTER|INSERT|UPDATE|DELETE|SHOW|DESCRIBE|LOCK|FLUSH|REVOKE|GRANT|CALL|DECLARE)( [\w"@.]+)+`,
		),
		weak: signs(
			`(?i)\b(not null|primary key|references \w+|default now\(\)|foreign key)\b`,
			`(?i)\b(varchar|bigint|timestamptz?|serial|jsonb|numeric)\b`,
			`(?i)^\s*(order|group) by\b`,
			`(?i)^\s*(from|where|and|or|on|values|returning|set|limit)\s`,
			`(?i)\b(left|right|inner|outer|cross) join\b`,
			`(?i)^\s*(returns|language|declare|begin|end;)\b`,
			`(?i)^\s*select\b`,
			`(?i)\b(count|sum|avg|max|min|coalesce)\(`,
		),
		against: signs(`^\s*[$%>] `, `\bvar \w+ = `, `^\s*(def|function|class|import) `, `=> \{`, `^FROM \S+:\S+`, `^(RUN|COPY|ENTRYPOINT|CMD) `),
	},
	{
		name: "shell",
		sure: signs(
			`^\s*\$ \S|\A\s*% \w`,
			`^#!.*\b(ba|z|k|da)?sh\b`,
			`^\s*(sudo|apt|apt-get|yum|dnf|apk|brew|npm|npx|pnpm|yarn|bun|deno|pip3?|pipx|uv|curl|wget|chmod|chown|docker|docker-compose|kubectl|helm|git|cargo|rustup|mkdir|rsync|ssh|scp|tar|unzip|systemctl|psql|gcloud|aws|supabase|composer|bundle|gem install|dotnet|terraform|adb|gh|usql|grep|sed|awk|touch|rm|cp|mv|zig|gcc|clang|g\+\+|cmake|rustc|javac)( [^=(\s;{][^;\n]*)$`,
			`^\s*(cd|ls|cat|source|\.) [\w./~$-]+(\s*$| [>|&-])|^\s*(ls|pwd)( -\w+)*$`,
			`^\s*(go (run|build|test|get|install|mod|vet|fmt|tool|generate)|make( [\w-]+)?|node [\w./-]+\.\w+|(sh|bash|zsh) [\w./-]+|python3? (-m )?[\w./-]+|php [\w./-]+|bazel \w+|\./[\w./-]+)( [^=(;{\n]*)?$`,
			`^\s*(if|while|until|elif) (\[|test |!|\w+ -)[^{]*; ?(then|do)$|^\s*(fi|esac|then)$|^\s*for \w+ in .*(; ?|\n\s*)do\b`,
			`^\s*export \w+=|^\s*local \w+=|<<-?(""|'')?[A-Z]{3,}\b`,
			`\| ?(grep|head|tail|sed|awk|sort|jq|sh|bash|xargs|wc|tee|uniq|base64)\b`,
			`^\s*echo (""|''|\$\w)[^;,]*$|^\s*case .* in$`,
		),
		weak: signs(
			`\$\{?\w+\}?`,
			`\$\(\w`,
			` --\w[\w-]+`,
			` && | \|\| `,
			`\\$`,
			`^\s*echo `,
			`^[A-Z_]+=\S*$`,
			` -\w( |$)`,
			`^\s*\w+\(\) \{$`,
		),
		against: signs(`^\s*(const|let|var) `, `^FROM \S`, `^(RUN|COPY|ENTRYPOINT|CMD|ARG) `, `^\s*- \w+: `, `^\s*\w+:$`, `\$\w+->`, `^\s*def \w`, `;$\n\s*\}`, `^\w+ = `, `^load\(`,
			`^\[[\w. -]+\]$`, `<\?php`),
	},
	{
		name: "java",
		sure: signs(
			`\bpublic static void main\(String|\bSystem\.(out|err|nanoTime|currentTimeMillis)\b`,
			`^\s*import (static )?[a-z]\w*(\.\w+)+(\.\*)?;`,
			`^\s*package [a-z][\w.]*;`,
			`^\s*@(Override|Autowired|Test|AutoValue|Nullable|Inject|Provides|Module|Component|Bean|Before|After|SuppressWarnings|Deprecated|Generated|Memoized)\b[^\n]*\n?\s*(@|public|private|protected|abstract|static|class|interface|void|[A-Z]\w+(<.*>)? \w+)`,
			`\bthrows \w+`,
			`\bpublic static final [A-Z]|\bprivate static final |\bprivate final [A-Z]|\bpublic abstract (class \w+|String|int|[A-Z]\w*(<.*>)?)( \w+\(\);| \{)`,
			`^\s*(public |private |protected |static |final )*String(\[\])? \w+( = |\(|;)`,
		),
		weak: signs(
			`^\s*[A-Z]\w*(<.*>)? \w+ = (new )?\w`,
			`\bnew [A-Z]\w*(<.*>)?\(`,
			`\bString\b`,
			`\bfinal [A-Z]?\w+ \w`,
			`\bextends [A-Z]|\bimplements [A-Z]`,
			`^\s*(public|private|protected)( static| final| abstract)* [\w<>\[\], .?]+ \w+ ?\(`,
			`\binstanceof [A-Z]`,
			`\.equals\(|\.get\w*\(\)|\.builder\(\)|\.build\(\)`,
			`^\s*(boolean|int|long|double|char) \w+( = |;)`,
			`^\s*(public )?(class|interface|enum) [A-Z]\w*[^:\n(]*\{$`,
		),
		against: signs(`^\s*using `, `\bfunction\b`, `\$\w`, `\b(val|fun|let|const) \w`, `=> `, `\w::\w+\(`, `^\s*#`, `\bstring \w`, `\basync\b|\bawait\b`, `\{ get;`, `\boverride \w`, `\?\? |\?\.\w`,
			`\blate final\b|\brequired this\b|\bconstructor\(`),
	},
	{
		name: "csharp",
		sure: signs(
			`^\s*using (static )?[A-Z][\w.]*;|^\s*using (var|\() ?\w`,
			`\{ get;|\bConsole\.(Write|Read)`,
			`\basync (Task|ValueTask)\b|\bpublic (static |async |override |virtual )*(Task|ValueTask)\b`,
			`^\s*namespace [A-Z][\w.]*[;{]?$`,
			`\bvar \w+ = await \w+(\.[A-Z]\w+)+[<(]`,
			`\bvar \w+ = new [A-Z]\w*(<.*>)?(\(.*\))?;?$`,
			`\bvar \w+ = \w+(\.[A-Z]\w*)+\(.*;$`,
			`\bawait \w+(\.[A-Z]\w+)+[<(]`,
			`\bpublic (readonly |sealed |partial )+record\b|\brecord struct\b|\b(internal|sealed) (static |sealed |abstract )*(class|record|struct)\b`,
			`\bstatic readonly\b|\(this [A-Z]\w*(<.*>)? \w+`,
			`\bforeach \(var `,
		),
		weak: signs(
			`\bstring\??(\[\])? \w+( =|,|\)|;)`,
			// Many languages have these, so they are one sign together.
			`\bvar \w+ = |^\s*\{$`,
			`\btypeof\([A-Z]`,
			`\.[A-Z]\w*(<.*>)?\(`,
			`^\s*\.[A-Z]\w*\(`,
			`\w+ => \w|=>$`,
			`\bnew [A-Z]\w*(<.*>)?(\(|$)|= new\(`,
			`^\s*[A-Z]\w* = [^;\n]*,$`,
			`\bpublic (static |override |virtual |abstract )*[\w<>?]+ \w+`,
			`^\s*[A-Z]\w*(<.*>)? \w+ = `,
		),
		against: signs(`^\s*import `, `\bfunction\b`, `\$\w+->`, `^\s*var \w+ = \w+\.[A-Z]\w*\(.*\)$`, `\bvar \w+: `, `\b(let|const|val|fun) \w+ = `, `\bfinal \w`, `:= `, `\w::\w`, `^\s*#include`, `===`, `\w->\w`),
	},
	{
		name: "ruby",
		sure: signs(
			`^\s*def (self\.)?\w+[?!=]?( ?\([^:{}]*\))?$(?s:.*)^\s*end\b`,
			`\bdo \|[^|\n]+\|`,
			`^\s*require(_relative)? (""|'')\s*$`,
			`^\s*(attr_accessor|attr_reader|attr_writer|elsif|unless) `,
			`\.each \{ ?\||\{ \|\w+(, \w+)*\| `,
			`^\s*class \w+(::\w+)* < \w`,
			`^\s*puts (""|\w)`,
		),
		weak: signs(
			`^\s*end$`,
			`\bdo$`,
			`\w+\.new\b`,
			`(^|[\s(,])(:\w+)\b`,
			`(^|\s)@\w+ =`,
			`\bnil\b`,
			`^\s*module [A-Z]\w*$`,
			`^\s*(class|module) [A-Z]\w*$`,
			`\w\?( |$|\()`,
			` => `,
		),
		against: signs(`;$`, `\blocal \w`, `\bthen$`, `^\s*(done|fi)$`, `\b(let|const|var|val|fun|func) \w`, `\bdefmodule\b`),
	},
	{
		name: "json",
		sure: signs(`\A\s*(\{\s*""\s*:|\[\s*(\{\s*""\s*:|\]|""\s*,\s*\n))`),
		// The spread, the call and the assignment belong to code.
		against: signs(`;`, `\w\(`, ` = `, `\b(True|False|None)\b`, `''`, "``", `=>`),
	},
	{
		name: "yaml",
		sure: signs(
			`\A---$`,
			`\A(\s*(- )*[\w./-]+:( [^\s][^\n]*)?\n+|\s*- [^\n]*\n+)*[\w./-]+:\n+\s+(- )?[\w./"'$-]+(:( [^\s=][^\n]*)?|"")?$`,
			`^\s*- (name|uses|id|run|image|type): \S`,
			`^(apiVersion|kind|services|jobs|steps|volumes|networks|on|version): ?`,
		),
		against: signs(`;$`, `[{(]$`, `^\s*\}`, `^\s*\w+ = `, `^\s*[\w-]+ - `, `^\s*[A-Z]\w+( \w+)+: `, `:  +\S`, `\breturn\b`, `^\s*(def|class|if|for|else|try|while)\b`, `^\s*\.\w`, `^\s*(mov|sub|ret|call|push|pop)\b`, `^[^\n:]*\w[^\n:]*\n[^\n:-]*\w[^\n:-]*$`),
	},
}

// rArrow assigns a value in R, and sends to a channel in Go.
var rArrow = regexp.MustCompile(`\w+ <- `)

// unknown has the signs of languages without a table of their own. Their code stays plain.
var unknown = signs(
	// Kotlin and Scala
	`^\s*((override|suspend|private|public|internal|open|inline|data|sealed) )*(fun|val) [\w<(]`, `\bdata class \w`,
	// Swift
	`\bfunc \w+.*->|\bguard (let|var)\b|\blet \w+ = try\b|\bif let \w+ = [^\n{]*\{$\n[^;]*[^;{},\s]$|^\s*@(State|Published|main|objc)\b`,
	`\blet \w+ = [^\n]*\(\n\s+\w[^;]*\n\)$`, `\{ \$0\b|\bfor await \w+ in\b|\basync throws\b|\btry await\b`,
	// Dart
	`\bFuture<|\bfinal \w+(<.*>)? \w+ =\s*$|^\s*final \w+ = [^\n]*;$|\brequired this\.|^\s*late |\brunApp\(|\bWidget \w`, `^\s*(Widget|void) \w+\(\w* ?\w*\) (async )?\{$\n\s+[A-Z]\w+(\.\w+)?\(`,
	// Lua, Perl and Elixir
	`^\s*local (function )?\w+(, \w+)* ?=? |\bmy [$@%]\w|\bdefmodule \w|\bvim\.(lsp|api|opt|g|cmd)\b`,
	// Dockerfile and Makefile
	`(\A|\n\n)\s*FROM \S+( AS \w+)?$|^(RUN|ENTRYPOINT|COPY|WORKDIR|CMD|EXPOSE) \S|^\.PHONY:|^\w+ \?= `,
	// TOML, INI and HCL
	`^\[{1,2}[\w." -]+\]{1,2}$`, `^(variable|target|resource|provider|group|function|module|output|data) ((""|'') )+\{`,
	// Lisp and Haskell
	`^\((def|require|add|use|set|let|global|with|if|package)[\w!*-]*\b|^\w+ :: \w`,
	// CMake
	`^\s*(target_\w+|add_(subdirectory|executable|library|test)|find_package|cmake_minimum_required|install)\(`,
	// Assembly, GraphQL and Bazel
	`^\s+(mov|movl|movq|lea|ret|push|pop|jmp|xor)\s`, `^\s*(query|mutation|subscription|fragment) \w*[^=\n]*\{$`, `^load\((""|'')|^http_archive\(|^cc_(library|binary|test)\(`,
	// Vim
	`^\s*(augroup|autocmd|let g:|setlocal|nnoremap|call plug)\b`,
)
