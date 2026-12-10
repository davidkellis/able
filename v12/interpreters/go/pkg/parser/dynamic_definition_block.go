package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// dynamicDefinitionBlockCall maps `p.def { ... }` to `p.def("...")`: the
// block's source text, without its braces, is the argument (spec 6.10).
func dynamicDefinitionBlockCall(callee ast.Expression, block *sitter.Node, source []byte) (*ast.FunctionCall, error) {
	member, ok := callee.(*ast.MemberAccessExpression)
	if ok && member != nil {
		if name, isIdent := member.Member.(*ast.Identifier); isIdent && name != nil && name.Name == "def" && !member.Safe {
			start, end := int(block.StartByte())+1, int(block.EndByte())-1
			if start > end || end > len(source) {
				return nil, fmt.Errorf("parser: malformed def block")
			}
			text := annotateExpression(ast.NewStringLiteral(string(source[start:end])), block)
			call := ast.NewFunctionCall(callee, []ast.Expression{text}, nil, false)
			annotateCompositeExpression(call, callee, block)
			return call, nil
		}
	}
	return nil, fmt.Errorf("parser: a block can follow only `.def` (dynamic definition sugar); a trailing lambda needs `=>`")
}
