package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// parsePrivateBinding maps a package-level `private name = value` (or `:=`)
// to its assignment marked private (spec 13.5).
func (ctx *parseContext) parsePrivateBinding(node *sitter.Node) (ast.Statement, error) {
	bindingNode := childByFieldName(node, "binding")
	if bindingNode == nil {
		return nil, fmt.Errorf("parser: private binding missing its declaration")
	}
	stmt, err := ctx.parseStatement(bindingNode)
	if err != nil {
		return nil, err
	}
	assignment, ok := stmt.(*ast.AssignmentExpression)
	if !ok || assignment == nil || (assignment.Operator != ast.AssignmentDeclare && assignment.Operator != ast.AssignmentAssign) {
		return nil, fmt.Errorf("parser: private applies only to declarations and package-level bindings")
	}
	assignment.IsPrivate = true
	annotateStatement(assignment, node)
	return assignment, nil
}
