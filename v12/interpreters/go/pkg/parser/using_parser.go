package parser

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	sitter "github.com/tree-sitter/go-tree-sitter"
)

func (ctx *parseContext) parseUsingDeclaration(node *sitter.Node) (*ast.UsingDeclaration, error) {
	names, err := ctx.parseUsingReferences(node)
	if err != nil {
		return nil, err
	}
	declaration := ast.NewUsingDeclaration(names)
	annotateSpan(declaration, node)
	return declaration, nil
}

func (ctx *parseContext) attachUsingClause(call *ast.FunctionCall, clause *sitter.Node) error {
	if call == nil {
		return fmt.Errorf("parser: a using clause must follow a call")
	}
	if line := call.Span().End.Line; line != 0 && int(clause.StartPosition().Row)+1 != line {
		return fmt.Errorf("parser: a using clause must start on the line where its call ends")
	}
	names, err := ctx.parseUsingReferences(clause)
	if err != nil {
		return err
	}
	call.Using = names
	extendExpressionToNode(call, clause)
	return nil
}

func (ctx *parseContext) parseUsingReferences(node *sitter.Node) ([]*ast.Identifier, error) {
	var names []*ast.Identifier
	for index := uint(0); index < node.NamedChildCount(); index++ {
		child := node.NamedChild(index)
		if nodeKind(child) != "qualified_identifier" {
			continue
		}
		parts, err := ctx.parseQualifiedIdentifier(child)
		if err != nil {
			return nil, err
		}
		names = append(names, collapseQualifiedIdentifier(parts))
	}
	return names, nil
}
