package parser

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// parseContext carries immutable parser state (the module source bytes) so
// helpers can share the same view of the file without threading arguments everywhere.
type parseContext struct {
	source       []byte
	structKinds  map[string]ast.StructKind
	elseBindings int // temporaries of desugared declaration `else`
	// staticImports notes an `import pkg.{Type.fn}` selector.
	staticImports bool
	// conditionScopes holds the blocks scopeIfChain wraps around the part of an
	// `if` chain that starts at a declaring condition.
	conditionScopes map[*ast.BlockExpression]bool
	inRule          bool // inside a `derive rule`, where `each` has its meaning
}

func newParseContext(source []byte) *parseContext {
	return &parseContext{source: source, structKinds: make(map[string]ast.StructKind), conditionScopes: map[*ast.BlockExpression]bool{}}
}

func (ctx *parseContext) parseQualifiedIdentifier(node *sitter.Node) ([]*ast.Identifier, error) {
	return parseQualifiedIdentifier(node, ctx.source)
}

func parseIdentifier(node *sitter.Node, source []byte) (*ast.Identifier, error) {
	if node == nil || (nodeKind(node) != "identifier" && nodeKind(node) != "keyword_identifier") {
		return nil, fmt.Errorf("parser: expected identifier")
	}
	content := sliceContent(node, source)
	id := ast.ID(content)
	annotateSpan(id, node)
	return id, nil
}

func sliceContent(node *sitter.Node, source []byte) string {
	if node == nil {
		return ""
	}
	start := int(node.StartByte())
	end := int(node.EndByte())
	if start < 0 || end < start || end > len(source) {
		return ""
	}
	return string(source[start:end])
}

func hasLeadingPrivate(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	for i := uint(0); i < node.ChildCount(); i++ {
		child := node.Child(i)
		if child == nil || isIgnorableNode(child) {
			continue
		}
		if nodeKind(child) == "private" {
			return true
		}
		if child.IsNamed() {
			break
		}
	}
	return false
}

func firstNamedChild(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child != nil && !isIgnorableNode(child) {
			return child
		}
	}
	return nil
}

func findIdentifier(node *sitter.Node, source []byte) (*ast.Identifier, bool) {
	if node == nil {
		return nil, false
	}

	if isIgnorableNode(node) {
		return nil, false
	}

	if nodeKind(node) == "identifier" {
		id, err := parseIdentifier(node, source)
		if err != nil {
			return nil, false
		}
		return id, true
	}

	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if id, ok := findIdentifier(child, source); ok {
			return id, true
		}
	}

	return nil, false
}

func (ctx *parseContext) resolveStructKind(id *ast.Identifier) (ast.StructKind, bool) {
	if id == nil || ctx == nil {
		return "", false
	}
	if kind, ok := ctx.structKinds[id.Name]; ok {
		return kind, true
	}
	if strings.Contains(id.Name, ".") {
		parts := strings.Split(id.Name, ".")
		name := parts[len(parts)-1]
		if kind, ok := ctx.structKinds[name]; ok {
			return kind, true
		}
	}
	return "", false
}

func hasLegacyImportAlias(node *sitter.Node, source []byte) bool {
	if node == nil {
		return false
	}
	i := int(node.EndByte())
	for i < len(source) {
		b := source[i]
		switch b {
		case ' ', '\t', ';':
			i++
			continue
		case '\n', '\r':
			return false
		case '#':
			if i+1 < len(source) && source[i+1] == '#' {
				return false
			}
			return false
		case 'a':
			if i+1 < len(source) && source[i+1] == 's' {
				j := i + 2
				if j >= len(source) || source[j] == ' ' || source[j] == '\t' {
					return true
				}
			}
			return false
		default:
			return false
		}
	}
	return false
}

func parseLabel(node *sitter.Node, source []byte) (*ast.Identifier, error) {
	if node == nil || nodeKind(node) != "label" {
		return nil, fmt.Errorf("parser: expected label")
	}
	content := strings.TrimSpace(sliceContent(node, source))
	if content == "" {
		return nil, fmt.Errorf("parser: empty label")
	}
	if strings.HasPrefix(content, "'") {
		content = content[1:]
	}
	if content == "" {
		return nil, fmt.Errorf("parser: label missing identifier")
	}
	id := ast.ID(content)
	annotateSpan(id, node)
	return id, nil
}

func collapseQualifiedIdentifier(parts []*ast.Identifier) *ast.Identifier {
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return parts[0]
	}
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == nil || part.Name == "" {
			continue
		}
		names = append(names, part.Name)
	}
	if len(names) == 0 {
		return nil
	}
	id := ast.ID(strings.Join(names, "."))
	start := parts[0].Span()
	end := parts[len(parts)-1].Span()
	if !isZeroSpan(start) {
		span := start
		if !isZeroSpan(end) {
			span.End = end.End
		}
		ast.SetSpan(id, span)
	}
	return id
}

func sameNode(a, b *sitter.Node) bool {
	if a == nil || b == nil {
		return false
	}
	return nodeKind(a) == nodeKind(b) && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte()
}

func isIgnorableNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch nodeKind(node) {
	case "ellipsis_statement":
		return true
	default:
		return false
	}
}

// conditionBinds reports an if/elsif/while condition that declares or
// assigns (`if s: String := v { ... }`). The parser wraps such a statement in
// a block so the names it introduces do not outlive it (spec 8.1.1, 8.2.1);
// the checker further limits them to the branch they guard.
func conditionBinds(conditions ...ast.Expression) bool {
	for _, condition := range conditions {
		if assignment, ok := condition.(*ast.AssignmentExpression); ok && assignment != nil &&
			(assignment.Operator == ast.AssignmentDeclare || assignment.Operator == ast.AssignmentAssign) {
			return true
		}
	}
	return false
}

// withoutComments returns the text between two parts of an expression, without
// the comments that may stand there.
func withoutComments(text string) string {
	for {
		start := strings.Index(text, "##")
		if start < 0 {
			return strings.TrimSpace(text)
		}
		rest := ""
		if end := strings.IndexByte(text[start:], '\n'); end >= 0 {
			rest = text[start+end:]
		}
		text = text[:start] + rest
	}
}
