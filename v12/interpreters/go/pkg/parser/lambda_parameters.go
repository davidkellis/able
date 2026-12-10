package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// parseLambdaParameter reads `name` or `name: Type` (spec 7.2.2).
func parseLambdaParameter(node *sitter.Node, source []byte) (*ast.FunctionParameter, error) {
	if node == nil || nodeKind(node) != "lambda_parameter" {
		return nil, fmt.Errorf("parser: expected lambda parameter")
	}

	nameNode := childByFieldName(node, "name")
	if nameNode == nil {
		return nil, fmt.Errorf("parser: lambda parameter missing name")
	}

	id, err := parseIdentifier(nameNode, source)
	if err != nil {
		return nil, err
	}

	var paramType ast.TypeExpression
	if typeNode := childByFieldName(node, "type"); typeNode != nil {
		paramType = parseTypeExpression(typeNode, source)
	}

	param := ast.NewFunctionParameter(id, paramType)
	annotateSpan(param, node)
	return param, nil
}
