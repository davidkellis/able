package parser

import (
	"bytes"
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// parseTypeReceiver maps a type that qualifies a call: `(Array f64).zero()`
// (spec 10.3.2) or `Self.make()`. A type is not a value, so a member must
// follow it.
func (ctx *parseContext) parseTypeReceiver(node *sitter.Node) (ast.Expression, error) {
	operand := node
	if parent := node.Parent(); parent != nil && nodeKind(parent) == "primary_expression" {
		operand = parent
	}
	if next := operand.NextNamedSibling(); next == nil || nodeKind(next) != "member_access" {
		if bytes.IndexByte(ctx.source[node.StartByte():node.EndByte()], ',') >= 0 {
			return nil, wrapParseError(node, fmt.Errorf("parser: %s", tupleAdvice))
		}
		return nil, wrapParseError(node, fmt.Errorf("parser: a type is not a value; name a member of it, as in `(Array i32).new()`"))
	}
	var typ ast.TypeExpression
	if inner := firstNamedChild(node); inner != nil {
		typ = ctx.parseTypeExpression(inner)
	} else {
		typ = ast.Ty("Self")
	}
	if typ == nil {
		return nil, wrapParseError(node, fmt.Errorf("parser: expected a type"))
	}
	return annotateExpression(ast.NewTypeReceiver(typ), node), nil
}
