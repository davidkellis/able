package parser

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	sitter "github.com/tree-sitter/go-tree-sitter"
)

func (ctx *parseContext) parseReplaceStatement(node *sitter.Node) (ast.Statement, error) {
	keyword, err := parseIdentifier(childByFieldName(node, "keyword"), ctx.source)
	if err != nil {
		return nil, err
	}
	if keyword.Name != "replace" {
		return nil, fmt.Errorf("parser: unexpected name after `%s`", keyword.Name)
	}
	replacementNode := childByFieldName(node, "replacement")
	var replacement ast.Expression
	if nodeKind(replacementNode) == "lambda_expression" {
		replacement, err = ctx.parseLambdaExpression(replacementNode)
	} else {
		replacement, err = parseFunctionReference(replacementNode, ctx.source)
	}
	if err != nil {
		return nil, err
	}
	target := childByFieldName(node, "target")
	if nodeKind(target) == "replaced_function" {
		function, err := parseFunctionReference(target, ctx.source)
		if err != nil {
			return nil, err
		}
		return annotateStatement(ast.NewReplaceStatement(function, replacement), node), nil
	}
	statement := ast.NewReplaceStatement(nil, replacement)
	parts, err := ctx.parseQualifiedIdentifier(childByFieldName(target, "interface"))
	if err != nil {
		return nil, err
	}
	statement.InterfaceName = collapseQualifiedIdentifier(parts)
	if statement.InterfaceArgs, err = ctx.parseInterfaceArguments(childByFieldName(target, "interface_args")); err != nil {
		return nil, err
	}
	if statement.Target = ctx.parseTypeExpression(childByFieldName(target, "target")); statement.Target == nil {
		return nil, fmt.Errorf("parser: `replace impl` needs a type after `for`")
	}
	return annotateStatement(statement, node), nil
}

// parseFunctionReference reads `f`, `pkg.f` or `Type.f`.
func parseFunctionReference(node *sitter.Node, source []byte) (ast.Expression, error) {
	var reference ast.Expression
	for index := uint(0); index < node.NamedChildCount(); index++ {
		child := node.NamedChild(index)
		if nodeKind(child) != "identifier" {
			continue
		}
		name, err := parseIdentifier(child, source)
		if err != nil {
			return nil, err
		}
		if reference == nil {
			reference = name
			continue
		}
		reference = ast.NewMemberAccessExpression(reference, name)
		annotateSpan(reference, node)
	}
	if reference == nil {
		return nil, fmt.Errorf("parser: `replace` needs the name of a function")
	}
	return reference, nil
}
