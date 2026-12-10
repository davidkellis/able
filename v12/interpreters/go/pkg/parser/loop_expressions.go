package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

func (ctx *parseContext) parseWhileLoop(node *sitter.Node) (ast.Statement, error) {
	if node.NamedChildCount() < 2 {
		return nil, fmt.Errorf("parser: malformed while statement")
	}
	conditionNode := node.NamedChild(0)
	bodyNode := node.NamedChild(1)
	condition, err := ctx.parseExpression(conditionNode)
	if err != nil {
		return nil, wrapParseError(conditionNode, err)
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, wrapParseError(bodyNode, err)
	}
	loop := annotateStatement(ast.NewWhileLoop(condition, body), node)
	if conditionBinds(condition) {
		return annotateStatement(ast.NewBlockExpression([]ast.Statement{loop}), node), nil
	}
	return loop, nil
}

func (ctx *parseContext) parseForLoop(node *sitter.Node) (ast.Statement, error) {
	if node.NamedChildCount() < 3 {
		return nil, fmt.Errorf("parser: malformed for statement")
	}
	patternNode := node.NamedChild(0)
	iterNode := node.NamedChild(1)
	bodyNode := node.NamedChild(2)
	pattern, err := ctx.parsePattern(patternNode)
	if err != nil {
		return nil, wrapParseError(patternNode, err)
	}
	iterable, err := ctx.parseExpression(iterNode)
	if err != nil {
		return nil, wrapParseError(iterNode, err)
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, wrapParseError(bodyNode, err)
	}
	return annotateStatement(ast.NewForLoop(pattern, iterable, body), node), nil
}

// parseLoopValueExpression maps `while`/`for` in value position (spec 8.2) to
// a block holding the loop: a block evaluates to its last statement, so the
// block's value is the loop's `break` value, or void.
func (ctx *parseContext) parseLoopValueExpression(node *sitter.Node) (ast.Expression, error) {
	var (
		loop ast.Statement
		err  error
	)
	if nodeKind(node) == "while_expression" {
		loop, err = ctx.parseWhileLoop(node)
	} else {
		loop, err = ctx.parseForLoop(node)
	}
	if err != nil {
		return nil, err
	}
	if block, ok := loop.(*ast.BlockExpression); ok {
		return block, nil
	}
	return annotateExpression(ast.NewBlockExpression([]ast.Statement{loop}), node), nil
}
