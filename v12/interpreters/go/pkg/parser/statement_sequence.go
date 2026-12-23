package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

// parseStatementSequence maps the statements that are direct children of parent
// (a block, or the unbraced body of a lambda or match clause) in source order. Newlines and `;`
// always separate statements, so none is merged into its neighbour; the only
// exception is an `elsif`/`else` that starts a line.
func (ctx *parseContext) parseStatementSequence(parent *sitter.Node) ([]ast.Statement, error) {
	statements := make([]ast.Statement, 0)
	for i := uint(0); i < parent.NamedChildCount(); i++ {
		child := parent.NamedChild(i)
		if child == nil || isIgnorableNode(child) {
			continue
		}
		if nodeKind(child) == "identifier" {
			continue // the binding of a handler or iterator block
		}
		if isConditionalClauseStatement(child) {
			if err := ctx.attachConditionalClause(statements, child); err != nil {
				return nil, err
			}
			continue
		}
		if nodeKind(child) == "package_statement" {
			return nil, wrapParseError(child, fmt.Errorf("parser: a package statement can start only a file or the block of `.def`"))
		}
		stmt, err := ctx.parseStatement(child)
		if err != nil {
			return nil, wrapParseError(child, err)
		}
		if stmt != nil {
			statements = append(statements, stmt)
		}
	}
	return statements, nil
}

// unwrapSingleExpression maps an unbraced expression list that holds one
// expression to that expression.
func unwrapSingleExpression(block *ast.BlockExpression) ast.Expression {
	if len(block.Body) == 1 {
		if expr, ok := block.Body[0].(ast.Expression); ok {
			return expr
		}
	}
	return block
}

func isConditionalClauseStatement(node *sitter.Node) bool {
	kind := nodeKind(node)
	return kind == "elsif_clause_statement" || kind == "else_clause_statement"
}

// attachConditionalClause adds an `elsif` or `else` that starts a line to the
// `if` expression ending the statement before it.
func (ctx *parseContext) attachConditionalClause(statements []ast.Statement, node *sitter.Node) error {
	var target *ast.IfExpression
	if len(statements) > 0 {
		target = findIfExpressionTarget(statements[len(statements)-1])
	}
	if target == nil {
		return wrapParseError(node, fmt.Errorf("parser: %s without preceding if expression", nodeKind(node)))
	}
	elseClause := node
	if nodeKind(node) == "elsif_clause_statement" {
		if target.ElseBody != nil {
			return wrapParseError(node, fmt.Errorf("parser: elsif clause after else"))
		}
		clause, err := ctx.parseElseIfClause(node)
		if err != nil {
			return wrapParseError(node, err)
		}
		target.ElseIfClauses = append(target.ElseIfClauses, clause)
		extendExpressionToNode(target, node)
		if elseClause = childByFieldName(node, "else_clause"); elseClause == nil {
			return nil
		}
	}
	if target.ElseBody != nil {
		return wrapParseError(elseClause, fmt.Errorf("parser: duplicate else clause"))
	}
	bodyNode := childByFieldName(elseClause, "alternative")
	if bodyNode == nil {
		return wrapParseError(elseClause, fmt.Errorf("parser: else clause missing body"))
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return wrapParseError(bodyNode, err)
	}
	target.ElseBody = body
	extendExpressionToNode(target, elseClause)
	return nil
}
