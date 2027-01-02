package parser

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"
)

// foreignForm is a form that other languages have and Able has not. The pattern
// matches one line without comments and with blank texts; its first group is the
// place to report and stands for % in the advice. No correct line may match.
type foreignForm struct {
	pattern *regexp.Regexp
	advice  string
	// unless excludes lines, such as the fields `{ i32 -> i32 }` of a struct.
	unless *regexp.Regexp
}

func form(pattern, advice string) foreignForm {
	return foreignForm{pattern: regexp.MustCompile(pattern), advice: advice}
}

func formUnless(unless, pattern, advice string) foreignForm {
	return foreignForm{regexp.MustCompile(pattern), advice, regexp.MustCompile(unless)}
}

// find returns the place of the form in a line, and nil when it has none.
func (f foreignForm) find(line []byte) []int {
	if f.unless != nil && f.unless.Match(line) {
		return nil
	}
	return f.pattern.FindSubmatchIndex(line)
}

const (
	lambdaAdvice  = "a lambda stands in braces: `{ x => ... }`; as the last argument it follows the call: `xs.map { x => ... }`"
	declareAdvice = "a name is declared with `x := value` or `x: Type := value`"
	commentAdvice = "a comment starts with `##`"
	rangeAdvice   = "a pattern has no ranges; write a guard: `case n if n >= 1 && n <= 3 => ...`"
	tupleAdvice   = "there are no tuples: write a struct such as `Pair { first: a, second: b }`, or an array"
	branchAdvice  = "the branches of an `if` stand in braces: `if a { b } else { c }`"
	caseAdvice    = "a clause of `match` starts with `case`"
	valueAdvice   = "there are no tuples: a function returns one value: a struct such as `Pair { first: a, second: b }`, or an array"
)

var foreignForms = []foreignForm{
	// Declarations.
	form(`^[^#]*\bunion\b[^={]*=[^{]*?(\w+)[ \t]*\{`, "a union lists types; declare `struct % { ... }` by itself and name it here"),
	form(`^[ \t]*\|[ \t]*(\w+)[ \t]*\{`, "a union lists types; declare `struct % { ... }` by itself and name it here"),
	form(`^\s*(?:private\s+)?(union)\s+\w+[^={]*\{`, "a union is declared `union Name = A | B`, each member a type of its own"),
	form(`\bfn\b[^(]*\([^)]*?(\w+)[ \t]*(?::[^,=)]*)?:?=[^)>=]`, "a parameter has no default value; let `%` be a `?T`, which a call may omit at the end, or write a second `fn` without it"),
	form(`\bfn\s+#?\w+[^{]*\)\s*(:)\s*\S`, "the result type follows `->`: `fn f(x: A) -> B { ... }`"),
	form(`\bfn\s+#?\w+(?:<[^>]*>)?\([^()]*\)\s*(?:->\s*[^{=]+)?(=)\s*[^=>]`, "the body of a function stands in braces, without `=`: `fn f(x) { ... }`"),
	form(`\bfn\s+#?\w+(\[)\w`, "type parameters stand in `<...>`: `fn f<T>(x: T)`"),
	form(`\bfn\s+#?\w+(?:<[^>]*>)?\((?:[^()]*,)?\s*([a-z]\w*)\s+\??\w+\s*[,)]`, "a `:` stands between a parameter and its type: `%: Type`"),
	form(`\bfn\b[^{]*:\s*(\[)\w+\]`, "the type of an array is `Array T`"),
	form(`^\s*\w+\s*:\s*(\[)\w+\]\s*:?=`, "the type of an array is `Array T`"),
	form(`\b(?:Array|List|Set|Map|HashMap|HashSet)(\[)\w`, "type arguments follow the type without brackets: `Array i64`, `HashMap String i64`"),
	form(`(?:\bas|:|->)\s*(\w+)\?(?:[\s,)]|$)`, "the type of a value that may be absent is `?%`"),
	form(`\bfn\s+#?\w+(?:<[^>]*>)?\((?:[^()]|\([^()]*\))*\)\s*->\s*[\w ?!]*\w\s*(,)\s*[\w ?!]+\{`, valueAdvice),
	form(`\bfn\s+#?\w+(?:<[^>]*>)?\((?:[^()]|\([^()]*\))*\)\s*->\s*[?!]?(\([^()]*,[^()]*\))\s*\{`, valueAdvice),
	form(`\bstruct\s+\w+(\()`, "the fields of a struct stand in braces: `struct A { x: i64 }` or `struct A { i64, i64 }`"),
	formUnless(`\bderive\b`, `\bstruct\s+\w+[^{]*\{[^}=]*:[^,}=]*(=)`, "a field has no default value; write a function that makes the struct, or update one: `A { ...base, x: 1 }`"),
	form(`\bstruct\s+\w+[^{]*\{[^};]*:[^};]*(;)`, "fields are separated by commas or line breaks"),
	form(`^\s*(impl)\s+\w+\s*\{`, "the methods of a type stand in `methods A { ... }`; an implementation is `impl Interface for A { ... }`"),
	form(`^\s*impl\s+\w+\s*(:)\s*\w+\s*\{`, "an implementation is written `impl Interface for Type { ... }`"),
	form(`^\s*type\s+\w+\s+([^\s=][^=]*)$`, "a type alias is written `type Name = Type`"),
	form(`^\s*(from)\s+[\w.]+\s+import\b`, "write `import a.b.{name}`"),
	form(`^\s*import\s+[\w.]+\s+(as)\b`, "a package is renamed with `::`: `import a.b::name`"),
	form(`^\s*import\s*(")`, "a package is named by its path without quotes: `import a.b`"),
	form(`^\s*(use|require|include)\s+[\w.:"]+\s*;?$`, "a package is imported with `import a.b` or `import a.b.{name}`"),
	form(`(?:^|[{;])\s*(let|var|val|const|mut)\s+\w+`, declareAdvice),
	form(`^\s*(\w+\s*,\s*\w+(?:\s*,\s*\w+)*)\s*:?=[^=>]`, "several names take a struct or an array apart: `{ a, b } := ...`, `[a, b] := ...`"),

	// Statements.
	form(`(else\s+if)\b`, "write `elsif`"),
	form(`\b(?:if|elsif)\s[^{]*[\w)\]"]\s+(then)(?:\s|$)`, branchAdvice),
	form(`\b(elif|elseif)\b`, "write `elsif`"),
	form(`^\s*for\s*(\()[^)]*\bin\b`, "write `for x in xs { ... }` without parentheses"),
	form(`^\s*for\s+([^{;]*;[^{;]*;)`, "`for` goes over values: `for i in 0...n { ... }`, or write `while condition { ... }`"),
	form(`^\s*for\s*(\([^{;]*;[^{;]*;)`, "`for` goes over values: `for i in 0...n { ... }`, or write `while condition { ... }`"),
	form(`\b(?:while|for)\b[^{]*\s(do)\s*\{`, "no `do` stands before the block"),
	form(`(?:^|[{;])\s*(throw)\s+\S`, "an error is raised with `raise error`"),
	form(`\b(try)\s*\{[^}]*\}\s*(?:catch|except|finally)\b`, "write `do { ... } rescue { case e: Error => ... }`, and `ensure { ... }` for what must always happen"),
	form(`\}\s*(catch|except|finally)\b`, "write `do { ... } rescue { case e: Error => ... }`, and `ensure { ... }` for what must always happen"),
	form(`(?:^|[{;])\s*(defer)\s+\w`, "write `do { ... } ensure { ... }`"),
	form(`(?:^|[{;])\s*(go)\s+\w`, "a task is started with `spawn f()`"),
	form(`\b(async)\s+\w`, "a task is started with `spawn f()`; `task.value()` waits for it"),
	form(`(?:^|[^\w.])(await)[ \t]+[\w(\[]`, "`await` is a function: `await(task)`, `await([...])`"),
	form(`^\s*(switch)\b[^{]*\{`, "write `value match { case pattern => ... }`"),
	form(`(?:^|[=({])\s*(match)\s+\w[^{]*\{`, "the value stands before `match`: `value match { case pattern => ... }`"),
	form(`\bmatch\s*\{\s*([\w"'-]+)\s*=>`, caseAdvice),
	form(`^\s*(-?\d[\w.]*|"[^"]*"|'[^']*'|true|false|nil)\s*=>`, caseAdvice),
	form(`\bcase\b[^=|]*(->)[^=]*$`, "`=>` stands between a pattern and its result"),
	form(`\bcase\s+(-?[\w']+\s*\.\.)`, rangeAdvice),
	form(`\bcase\s+(?:["'\d-][^=>|]*|[a-z_][^:=>|]*|[^:=>|]*\}\s*)(\|)[^>]*=>`, "a pattern has no alternatives with `|`; write a clause for each, or a guard: `case x if x == a || x == b => ...`"),
	form(`\{[^{}]*?\b\w+(::)\s*(?:nil|true|false|-?\d|"|')`, "a literal follows its field after one colon: `value: 1`"),
	form(`\{[^{}]*?\b\w+(::)\s*[{[]`, "a nested pattern follows its field without a colon: `field { ... }`"),
	form(`\{[^{}]*?\b(\w+):\s*\{[^{}]*\}[^{}]*\}\s*(?::=|=>)`, "a nested pattern follows its field without a colon: `% { ... }`"),
	form(`\{[^{}]*?\b(\w+):\s*\[[\w, .]*\][^{}]*\}\s*(?::=|=>|in\b)`, "a nested pattern follows its field without a colon: `% [...]`"),
	form(`^\s*return\s+[\w.]+\s*(,)\s*\w`, valueAdvice),
	form(`(?:^|[{;])\s*(print|println|puts|echo)\s+["'\w`+"`]", "a call has parentheses: `print(value)`"),
	form(`\w(\+\+|--)\s*(?:$|[;})])`, "there is no `%`; write `i += 1` or `i -= 1`"),
	form(`\bcontinue\s+('\w+)`, "Labeled continue not supported: `continue` goes on with the innermost loop; `break 'name` leaves a block `breakpoint 'name { ... }`"),
	form(`(?:^[ \t]+|[{;]\s*)(derive)\s+(?:\w+,\s*)*\w+\s+for\b`, "`derive` stands at package level, beside the type, not in a function"),
	form(`(?:\bcase\s[^=]*|^\s*)\[[^\[\]]*(\.\.\.\w*)\s*,[^\[\]]*\][^=]*=(?:[^=]|$)`, "the rest of an array pattern comes last: `[first, second, ...rest]`"),
	form(`\[[^\[\]]*(\.\.\.\s*[\[{"'\d-])[^=]*=(?:[^=]|$)`, "unsupported rest pattern type: a rest is a name or nothing, `...rest` or `...`"),

	// Expressions.
	form(`(?:^|[^\w.])(\d\w*__\w*|\d\w*_|0[xob]_\w*)(?:\W|$)`, "in a number `_` stands between two digits: `1_000`"),
	form(`[\w)\]]\s*(\^=)`, "there is no `%`; write `a = a ^ b`"),
	form(`(<=>)`, "there is no `<=>`; `a.cmp(b)` gives an Ordering"),
	form(`(\?\?|\?:)`, "a value in place of an absent one is written `a or { b }`"),
	form(`\s(\?)\s[^:]*\s:\s`, "write `if condition { a } else { b }`"),
	form(`(?:[:=(]|\bif|\bwhile|\breturn|&&|\|\|)\s*(not)\s+[\w(]`, "write `!x`"),
	form(`\b(?:if|elsif|while)\s[^{]*[\w)\]"]\s+(and)\s+[\w("!]`, "write `a && b`"),
	form(`\b(?:if|elsif|while)\s[^{]*[\w)\]"]\s+(or)\s+[\w("!]`, "write `a || b`"),
	form(`[\w)\]]\s*(\*\*)\s*[\w(]`, "a power is written `a ^ b`"),
	form(`[\w)\]]\s*([!=]==)\s*\S`, "values are compared with `==` and `!=`; `same(a, b)` asks whether they are one object"),
	form(`\s(&)\s`, "the operators on bits are `.&`, `.|`, `.^`, `.~`, `.<<` and `.>>`"),
	form(`\s(<<|>>)\s`, "the operators on bits are `.&`, `.|`, `.^`, `.~`, `.<<` and `.>>`"),
	form(`(?:^|[\s(])(~)\w`, "the operators on bits are `.&`, `.|`, `.^`, `.~`, `.<<` and `.>>`"),
	form(`(\.\.<)`, "`a...b` is the range without b, `a..b` the one with it"),
	form(`\{\s*((?:[A-Z]\w*\s*)?\{[^{}=]*\})\s*(?:,[^{}=]*)?=>`, "a lambda takes names, not patterns: `{ x => { a, b } := x; ... }`, or `{ x => x.a }`"),
	form(`^\s*(?:private\s+)?fn\s+\w+[^{]*\{\s*(\w+(?:\s*,\s*\w+)*\s*=>)`, "these braces are the body of the function; a lambda that it returns has its own: `fn adder(n) { { x => x + n } }`"),
	form(`(?:[=,(])\s*(\(\s*\w+(?:\s*,\s*\w+)*\s*\)\s*=>)`, lambdaAdvice),
	form(`\(\s*(\w+\s*=>)`, lambdaAdvice),
	form(`[({=]\s*(\|[\w, ]*\|)\s*\w`, lambdaAdvice),
	formUnless(`\bstruct\b`, `\{\s*([a-z_]\w*(?:\s*,\s*[a-z_]\w*)*\s*->)\s`, "a lambda has `=>` between its parameters and its body: `{ x => ... }`"),
	form(`:=\s*(\\?\w+\s*->)`, lambdaAdvice),
	form(`\(\s*(\\\w+[\w ]*->)`, lambdaAdvice),
	form(`\bfor\s*(\([^()]*,[^()]*\))\s*in\b`, "there are no tuples: an item is taken apart by its fields, `for { key, value } in map { ... }`"),
	form(`\{\s*(\([^()]*\))\s*=>`, "no parentheses stand around the parameters of a lambda: `{ a, b => ... }`; there are no tuples, so a lambda over a map takes an entry: `{ e => e.key }`"),
	form(`\bcase\s*(\([^()]*,[^()]*\))`, tupleAdvice),
	form(`\b(new)\s+[A-Z]\w*\(`, "a struct is made with its fields, `Point { x: 1, y: 2 }`, or by a function of its type"),
	form(`(?:^\s*|[=({,]\s*|=>\s*|\breturn\s+)([A-Z]\w*)\(\s*\w+\s*:\s*[^:]`, "a struct is made with braces: `% { x: 1, y: 2 }`"),
	form(`[\w)]\s+(is|instanceof)\s+[A-Z]`, "the type of a value is asked with `match`: `x match { case s: String => ..., case _ => ... }`"),
	form(`(?:\bif|&&|\|\|)\s*!?[\w.]+\s+(in)\s+\w`, "write `xs.contains(x)`"),
	form(`\[[^\]]*\s(for)\s[^\]]*\sin\s`, "write `xs.map { x => ... }` and `xs.filter { x => ... }`"),
	form(`[=(,]\s*(\{)\s*"[^"]*"\s*:`, "a map is written `#{ key: value }`"),
	form(`#\{\s*"[^"]*"\s*(=>)`, "a map is written `#{ key: value }`"),
	form(`(?:^|[\s(=,])([a-zA-Z])"`, "values are put into a text between backquotes: `a ${x}`"),
	form(`('\p{L}{2,}')`, "'...' holds one character; a String stands in double quotes"),
	form(`^\s*(//|/\*)`, commentAdvice),
	form(`^\s*(#)(?:\s|$)`, commentAdvice),
}

// unionBar matches a line with a member of a union.
var unionBar = regexp.MustCompile(`^[ \t]*(\|)`)

// lambdaLine matches a line that starts with a lambda.
var lambdaLine = regexp.MustCompile(`^[ \t]*(\{)[ \t]*\w[\w \t,:]*=>`)

// matchOpens matches the line before a clause of a match, and clauseStart a line
// that may be one.
var (
	matchOpens  = regexp.MustCompile(`\bmatch\s*\{$|^\s*case\b.*=>.*,$`)
	clauseStart = regexp.MustCompile(`^\s*([^\s=}][^=]*?)\s*(?:\bif\b[^{]*)?=>`)
	caseWord    = regexp.MustCompile(`^\s*case\b`)
)

// foreignSyntax explains such a form in the line of an error or, as a parser may
// give up far before the cause, in the unreadable text up to end. It returns the
// offset of the form.
func foreignSyntax(source []byte, at, end uint) (string, uint) {
	size := uint(len(source))
	at, end = min(at, size), min(end, size)
	plain := plainText(source)
	start := uint(bytes.LastIndexByte(plain[:at], '\n') + 1)
	for start < size {
		if advice, place := foreignLine(plain, start); advice != "" {
			return advice, place
		}
		next := bytes.IndexByte(plain[start:], '\n')
		if next < 0 || start+uint(next)+1 >= end {
			break
		}
		start += uint(next) + 1
	}
	return "", 0
}

// foreignLine looks at the line of plain that begins at start.
func foreignLine(plain []byte, start uint) (string, uint) {
	line, _, _ := bytes.Cut(plain[start:], []byte("\n"))
	before := bytes.TrimSpace(plain[:start])
	if match := unionBar.FindSubmatchIndex(line); match != nil && bytes.HasSuffix(before, []byte("=")) {
		return "no `|` stands before the first member of a union", start + uint(match[2])
	}
	next := min(start+uint(len(line))+1, uint(len(plain)))
	if match := lambdaLine.FindSubmatchIndex(plain[next:]); match != nil && bytes.HasSuffix(bytes.TrimSpace(line), []byte(")")) && inBrackets(plain[:next]) {
		return "a trailing lambda starts on the line where its call ends: `xs.map(...) { x => ... }`", next + uint(match[2])
	}
	if match := clauseStart.FindSubmatchIndex(line); match != nil && !caseWord.Match(line) && matchOpens.Match(before[bytes.LastIndexByte(before, '\n')+1:]) {
		return caseAdvice, start + uint(match[2])
	}
	if advice, place := wrongNumber(line); advice != "" {
		return advice, start + uint(place)
	}
	for _, form := range foreignForms {
		if match := form.find(line); match != nil {
			return strings.ReplaceAll(form.advice, "%", string(line[match[2]:match[3]])), start + uint(match[2])
		}
	}
	if place := tupleIn(line); place >= 0 {
		return tupleAdvice, start + uint(place)
	}
	return "", 0
}

// inBrackets reports whether the innermost bracket that text leaves open is a
// parenthesis or a square one, where a line break separates no statements.
func inBrackets(text []byte) bool {
	var open []byte
	for _, c := range text {
		switch c {
		case '(', '[', '{':
			open = append(open, c)
		case ')', ']', '}':
			open = open[:max(len(open)-1, 0)]
		}
	}
	return len(open) != 0 && open[len(open)-1] != '{'
}

var (
	// tupleBefore matches what stands before a parenthesis that begins a
	// value, unlike that of a call, and tupleAfter what follows one that is
	// neither the parameters of a lambda nor those of a function type.
	tupleBefore = regexp.MustCompile(`(?:^|[=,({\[]|=>|\breturn)\s*$`)
	tupleAfter  = regexp.MustCompile(`^\s*(?:$|[^=\s-]|=[^>]|-[^>])`)
)

// tupleIn returns the place of the first `(a, b)` in a line that is a value, or -1.
func tupleIn(line []byte) int {
	type bracket struct {
		at    int
		comma bool
	}
	var open []bracket
	for i, c := range line {
		switch c {
		case '(', '[', '{':
			open = append(open, bracket{at: i})
		case ',':
			if len(open) != 0 {
				open[len(open)-1].comma = true
			}
		case ')', ']', '}':
			if len(open) == 0 {
				continue
			}
			last := open[len(open)-1]
			open = open[:len(open)-1]
			if c == ')' && last.comma && line[last.at] == '(' && tupleBefore.Match(line[:last.at]) && tupleAfter.Match(line[i+1:]) {
				return last.at
			}
		}
	}
	return -1
}

// hostCode matches the start of a block in another language.
var hostCode = regexp.MustCompile(`(?m)^\s*(?:private\s+)?(?:prelude|extern)\s+\w+\b[^{\n]*\{`)

// plainText blanks comments, host code and the insides of texts and correct characters.
func plainText(source []byte) []byte {
	plain := bytes.Clone(source)
	blank := func(from, to int) {
		for i := from; i < to && i < len(plain); i++ {
			if plain[i] != '\n' {
				plain[i] = ' '
			}
		}
	}
	for i := 0; i < len(source); i++ {
		switch c := source[i]; {
		case c == '#' && i+1 < len(source) && source[i+1] == '#':
			end := i
			for end < len(source) && source[end] != '\n' {
				end++
			}
			blank(i, end)
			i = end
		case c == '"' || c == '`':
			end := i + 1
			for end < len(source) && source[end] != c {
				if source[end] == '\\' {
					end++
				}
				end++
			}
			blank(i+1, end)
			i = end
		case c == '\'':
			end := i + 1
			if end < len(source) && source[end] == '\\' {
				for end++; end < len(source) && source[end] != '\'' && source[end] != '\n'; end++ {
				}
				blank(i+1, end)
				i = end
				break
			}
			_, width := utf8.DecodeRune(source[end:])
			if end+width < len(source) && source[end+width] == '\'' {
				blank(end, end+width)
				i = end + width
			}
		}
	}
	for _, match := range hostCode.FindAllIndex(plain, -1) {
		end, depth := match[1], 1
		for ; end < len(plain) && depth > 0; end++ {
			switch plain[end] {
			case '{':
				depth++
			case '}':
				depth--
			}
		}
		blank(match[1], end-1)
	}
	return plain
}
