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
