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
	var chain []ast.Expression
	if len(statements) > 0 {
		target, chain = ctx.ifExpressionTarget(statements[len(statements)-1])
	}
	keyword, elseClause := "else", node
	if nodeKind(node) == "elsif_clause_statement" {
		keyword = "elsif"
	}
	if target == nil {
		return wrapParseError(node, fmt.Errorf("parser: `%s` without an `if` before it", keyword))
	}
	if target.ElseBody != nil {
		return wrapParseError(node, fmt.Errorf("parser: `%s` after the `else` of this `if`", keyword))
	}
	if keyword == "elsif" {
		clause, err := ctx.parseElseIfClause(node)
		if err != nil {
			return wrapParseError(node, err)
		}
		if conditionBinds(clause.Condition) {
			rest := ast.NewIfExpression(clause.Condition, clause.Body, nil, nil)
			annotateExpression(rest, node)
			target.ElseBody = ctx.conditionScope(rest, node)
			target = rest
		} else {
			target.ElseIfClauses = append(target.ElseIfClauses, clause)
		}
		elseClause = childByFieldName(node, "else_clause")
	}
	if elseClause != nil {
		bodyNode := childByFieldName(elseClause, "alternative")
		if bodyNode == nil {
			return wrapParseError(elseClause, fmt.Errorf("parser: else clause missing body"))
		}
		body, err := ctx.parseBlock(bodyNode)
		if err != nil {
			return wrapParseError(bodyNode, err)
		}
		target.ElseBody = body
	}
	for _, expr := range chain {
		extendExpressionToNode(expr, node)
	}
	return nil
}
