package parser

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// SourceLocation captures a source span for parser diagnostics.
type SourceLocation struct {
	Line      int
	Column    int
	EndLine   int
	EndColumn int
}

// ParseError includes a message plus a best-effort source location.
type ParseError struct {
	Message      string
	Location     SourceLocation
	StartByte    uint
	EndByte      uint
	IsIncomplete bool
}

func (e *ParseError) Error() string {
	if e.Location.Line == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s (line %d, column %d)", e.Message, e.Location.Line, e.Location.Column)
}

func wrapParseError(node *sitter.Node, err error) error {
	if err == nil {
		return nil
	}
	var parseErr *ParseError
	if errors.As(err, &parseErr) {
		return parseErr
	}
	if node == nil {
		return err
	}
	return &ParseError{
		Message:   err.Error(),
		Location:  locationForNode(node),
		StartByte: node.StartByte(),
		EndByte:   node.EndByte(),
	}
}

func syntaxError(root *sitter.Node, source []byte) *ParseError {
	missing := findFirstMissingNode(root)
	errorNode, span := missing, missing
	if inner, outer := findFirstErrorNode(root); missing == nil || inner != nil && inner.StartByte() < missing.StartByte() {
		errorNode, span = inner, outer
	}
	if errorNode == nil {
		errorNode, span = root, root
	}
	location := SourceLocation{}
	if errorNode != nil {
		location = locationForNode(errorNode)
	}
	problem := ""
	if missing != nil && errorNode == missing {
		problem = "expected " + formatExpectedKind(nodeKind(missing))
	} else if errorNode != nil && errorNode.IsError() {
		// The parser gave up here; what it cannot read starts at this text.
		if text := lineFrom(source, errorNode.StartByte()); text != "" {
			problem = fmt.Sprintf("near `%s`", text)
			if word := keywordName(text); word != "" {
				problem = fmt.Sprintf("`%s` is a keyword and cannot be used as a name, near `%s`", word, text)
			}
		}
		if missing != nil {
			if expected := formatExpectedKind(nodeKind(missing)); strings.HasPrefix(expected, "'") {
				problem += "; expected " + expected
			}
		}
	}
	if errorNode != nil && spreadInArray(source, errorNode.StartByte()) {
		problem = "an array literal takes no `...`; join arrays with `xs.concat(ys)`"
	}
	if at, found := spawnWithoutCall(root, source, span); found {
		problem = "`spawn` starts a call or a block: `spawn f(x)` or `spawn do { ... }`"
		location = locationAt(source, at)
	}
	if errorNode != nil {
		if hint := foreignSyntax(source, errorNode.StartByte()); hint != "" {
			problem = hint
		}
	}
	message := "parser: syntax error"
	if problem != "" {
		message += ": " + problem
	}
	result := &ParseError{
		Message:  message,
		Location: location,
	}
	if span != nil {
		result.StartByte, result.EndByte = span.StartByte(), span.EndByte()
	}
	end := uint(len(bytes.TrimRight(source, " \t\n\r\v\f")))
	walkNodes(root, func(node *sitter.Node) {
		if node.IsMissing() && node.StartByte() >= end || node.IsError() && node.EndByte() >= end {
			result.IsIncomplete = true
		}
	})
	result.IsIncomplete = result.IsIncomplete && !invalidDelimiterPrefix(root, source)
	return result
}

// arrayWithSpread matches an array literal with an element `...xs`: not an index
// before it, nor the `:=` or `=` of a pattern behind it.
var arrayWithSpread = regexp.MustCompile(`(?:^|[^\w\])])\[(?:[^\[\]]*,)?\s*\.\.\.[^\[\]]*\]\s*(?:$|[^\s:=])`)

// spreadInArray reports such a literal in the source line of an offset.
func spreadInArray(source []byte, at uint) bool {
	start := bytes.LastIndexByte(source[:min(at, uint(len(source)))], '\n') + 1
	line, _, _ := bytes.Cut(source[start:], []byte("\n"))
	return arrayWithSpread.Match(line) && !bytes.Contains(line, []byte("case "))
}

var (
	inlineVariant    = regexp.MustCompile(`^[^#"]*\bunion\b[^={]*=[^{]*?(\w+)[ \t]*\{`)
	variantLine      = regexp.MustCompile(`^[ \t]*\|[ \t]*(\w+)[ \t]*\{`)
	alternatives     = regexp.MustCompile(`\bcase[ \t]+[^:=>|]*[^:=>| \t][ \t]*\|[^>]*=>`)
	defaultParameter = regexp.MustCompile(`\bfn\b[^"]*\([^)"]*?(\w+)[ \t]*(?::[^,=)]*)?:?=[^)>]`)
)

// foreignSyntax explains forms of other languages in the line of an error: union
// members with fields, a `|` before the first, alternatives in a pattern, and default
// values of parameters.
func foreignSyntax(source []byte, at uint) string {
	start := bytes.LastIndexByte(source[:min(at, uint(len(source)))], '\n') + 1
	line, _, _ := bytes.Cut(source[start:], []byte("\n"))
	for _, pattern := range []*regexp.Regexp{inlineVariant, variantLine} {
		if match := pattern.FindSubmatch(line); match != nil {
			return fmt.Sprintf("a union lists types; declare `struct %s { ... }` by itself and name it here", match[1])
		}
	}
	if before := bytes.TrimSpace(source[:start]); bytes.HasPrefix(bytes.TrimSpace(line), []byte("|")) && bytes.HasSuffix(before, []byte("=")) {
		return "no `|` stands before the first member of a union"
	}
	if alternatives.Match(line) {
		return "a pattern has no alternatives with `|`; write a clause for each, or a guard: `case x if x == a || x == b => ...`"
	}
	if match := defaultParameter.FindSubmatch(line); match != nil {
		return fmt.Sprintf("a parameter has no default value; let `%s` be a `?T`, which a call may omit at the end, or write a second `fn` without it", match[1])
	}
	return ""
}

var (
	spawnWord     = regexp.MustCompile(`\bspawn\b[ \t]*([^\n]*)`)
	spawnedLambda = regexp.MustCompile(`^\{[^{}]*=>`)
	spawnedCall   = regexp.MustCompile(`[\w\])>][ \t]*[({]`)
	controlWord   = regexp.MustCompile(`^(?:if|match|while|for|loop|fn)\b`)
)

// spawnWithoutCall finds a `spawn` in or before the unreadable text whose
// operand, up to the end of its line, is neither a call nor a block.
func spawnWithoutCall(root *sitter.Node, source []byte, span *sitter.Node) (uint, bool) {
	if span == nil {
		return 0, false
	}
	start := bytes.LastIndexByte(source[:min(span.StartByte(), uint(len(source)))], '\n') + 1
	for _, match := range spawnWord.FindAllSubmatchIndex(source[start:min(span.EndByte(), uint(len(source)))], -1) {
		at := uint(start + match[0])
		if leaf := root.DescendantForByteRange(at, at+1); leaf != nil {
			if kind := leaf.Kind(); strings.Contains(kind, "string") || strings.Contains(kind, "comment") {
				continue
			}
		}
		operand, _, _ := bytes.Cut(source[start+match[2]:], []byte("\n"))
		block := bytes.HasPrefix(operand, []byte("{")) || bytes.HasPrefix(operand, []byte("do"))
		if spawnedLambda.Match(operand) || !block && (controlWord.Match(operand) || !spawnedCall.Match(operand)) {
			return at, true
		}
	}
	return 0, false
}

func locationAt(source []byte, at uint) SourceLocation {
	line := bytes.Count(source[:at], []byte("\n")) + 1
	column := int(at) - bytes.LastIndexByte(source[:at], '\n')
	return SourceLocation{Line: line, Column: column, EndLine: line, EndColumn: column + len("spawn")}
}

// lineFrom returns the rest of the source line at an offset, shortened.
func lineFrom(source []byte, start uint) string {
	if start >= uint(len(source)) {
		return ""
	}
	line, _, _ := strings.Cut(string(source[start:]), "\n")
	text := []rune(strings.TrimSpace(line))
	if len(text) > 40 {
		return string(text[:40]) + "..."
	}
	return string(text)
}

func locationForNode(node *sitter.Node) SourceLocation {
	if node == nil {
		return SourceLocation{}
	}
	start := node.StartPosition()
	end := node.EndPosition()
	return SourceLocation{
		Line:      int(start.Row) + 1,
		Column:    int(start.Column) + 1,
		EndLine:   int(end.Row) + 1,
		EndColumn: int(end.Column) + 1,
	}
}

func findFirstMissingNode(root *sitter.Node) *sitter.Node {
	var best *sitter.Node
	walkNodes(root, func(node *sitter.Node) {
		if node == nil || !node.IsMissing() {
			return
		}
		if best == nil || node.StartByte() < best.StartByte() {
			best = node
		}
	})
	return best
}

// findFirstErrorNode finds the text the parser could not read. An error node
// around one on a later line holds what was read before giving up on the
// construct, so the inner one is the place. The outer one is the span of the diagnostic.
func findFirstErrorNode(root *sitter.Node) (best, span *sitter.Node) {
	span = firstErrorNodeWithin(root)
	best = span
	for best != nil {
		inner := firstErrorNodeWithin(best)
		if inner == nil || inner.StartPosition().Row == best.StartPosition().Row {
			break
		}
		best = inner
	}
	return best, span
}

func firstErrorNodeWithin(root *sitter.Node) *sitter.Node {
	var best *sitter.Node
	walkNodes(root, func(node *sitter.Node) {
		if node == nil || node.Id() == root.Id() || !node.IsError() {
			return
		}
		if best == nil || node.StartByte() < best.StartByte() {
			best = node
		}
	})
	return best
}

func walkNodes(root *sitter.Node, visit func(node *sitter.Node)) {
	if root == nil {
		return
	}
	visit(root)
	for i := uint(0); i < root.ChildCount(); i++ {
		child := root.Child(i)
		if child == nil {
			continue
		}
		walkNodes(child, visit)
	}
}

func formatExpectedKind(kind string) string {
	trimmed := strings.TrimSpace(kind)
	if trimmed == "" {
		return "token"
	}
	isSymbol := true
	for _, r := range trimmed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			isSymbol = false
			break
		}
	}
	if len(trimmed) == 1 || isSymbol {
		return fmt.Sprintf("'%s'", trimmed)
	}
	return strings.ReplaceAll(trimmed, "_", " ")
}
