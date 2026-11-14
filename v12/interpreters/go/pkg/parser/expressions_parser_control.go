package parser

import (
	"able/interpreter-go/pkg/ast"
	"fmt"
	sitter "github.com/tree-sitter/go-tree-sitter"
	"strings"
)

func (ctx *parseContext) parseDoExpression(node *sitter.Node) (ast.Expression, error) {
	bodyNode := firstNamedChild(node)
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: do expression missing body")
	}
	block, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}
	return annotateExpression(block, node), nil
}

func (ctx *parseContext) parseLoopExpression(node *sitter.Node) (ast.Expression, error) {
	bodyNode := firstNamedChild(node)
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: loop expression missing body")
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}
	return annotateExpression(ast.NewLoopExpression(body), node), nil
}

func (ctx *parseContext) parseSpawnExpression(node *sitter.Node) (ast.Expression, error) {
	bodyNode := firstNamedChild(node)
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: spawn expression missing body")
	}
	body, err := ctx.parseExpression(bodyNode)
	if err != nil {
		return nil, err
	}
	return annotateExpression(ast.NewSpawnExpression(body), node), nil
}

func (ctx *parseContext) parseAwaitExpression(node *sitter.Node) (ast.Expression, error) {
	bodyNode := firstNamedChild(node)
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: await expression missing operand")
	}
	body, err := ctx.parseExpression(bodyNode)
	if err != nil {
		return nil, err
	}
	return annotateExpression(ast.NewAwaitExpression(body), node), nil
}

func (ctx *parseContext) parseBreakpointExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "breakpoint_expression" {
		return nil, fmt.Errorf("parser: expected breakpoint expression node")
	}

	var label *ast.Identifier
	if labelNode := childByFieldName(node, "label"); labelNode != nil {
		lbl, err := parseLabel(labelNode, ctx.source)
		if err != nil {
			return nil, err
		}
		label = lbl
	} else if identNode := fallbackBreakpointLabel(node); identNode != nil {
		lbl, err := parseIdentifier(identNode, ctx.source)
		if err != nil {
			return nil, err
		}
		label = lbl
	}

	var bodyNode *sitter.Node
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child != nil && nodeKind(child) == "block" {
			bodyNode = child
			break
		}
	}
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: breakpoint expression missing body")
	}

	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}

	return annotateExpression(ast.NewBreakpointExpression(label, body), node), nil
}

func fallbackBreakpointLabel(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	childCount := uint(node.ChildCount())
	for i := uint(0); i < childCount; i++ {
		child := node.Child(i)
		if child == nil || isIgnorableNode(child) {
			continue
		}
		if nodeKind(child) == "identifier" {
			return child
		}
		if nodeKind(child) == "ERROR" && child.ChildCount() == 1 {
			grand := child.Child(0)
			if grand != nil && nodeKind(grand) == "identifier" {
				return grand
			}
		}
	}
	return nil
}

func (ctx *parseContext) parseHandlingExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "handling_expression" {
		return nil, fmt.Errorf("parser: expected handling_expression node")
	}
	if node.NamedChildCount() == 0 {
		return nil, fmt.Errorf("parser: handling expression missing base expression")
	}

	baseExpr, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}

	current := baseExpr
	for i := uint(1); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || nodeKind(child) != "or_handler_clause" {
			continue
		}
		handlerNode := childByFieldName(child, "handler")
		if handlerNode == nil {
			return nil, fmt.Errorf("parser: or clause missing handler block")
		}
		handler, binding, err := ctx.parseHandlingBlock(handlerNode)
		if err != nil {
			return nil, err
		}
		prev := current
		orElse := ast.NewOrElseExpression(prev, handler, binding)
		annotateCompositeExpression(orElse, prev, child)
		current = orElse
	}

	return current, nil
}

func (ctx *parseContext) parseHandlingBlock(node *sitter.Node) (*ast.BlockExpression, *ast.Identifier, error) {
	if node == nil || nodeKind(node) != "handling_block" {
		return nil, nil, fmt.Errorf("parser: expected handling_block node")
	}

	var binding *ast.Identifier
	if bindingNode := childByFieldName(node, "binding"); bindingNode != nil {
		id, err := parseIdentifier(bindingNode, ctx.source)
		if err != nil {
			return nil, nil, err
		}
		binding = id
	}

	statements := make([]ast.Statement, 0)
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || !child.IsNamed() {
			continue
		}
		if node.FieldNameForChild(uint32(i)) == "binding" && nodeKind(child) == "identifier" {
			continue
		}
		stmt, err := ctx.parseStatement(child)
		if err != nil {
			return nil, nil, err
		}
		if stmt != nil {
			statements = append(statements, stmt)
		}
	}

	block := ast.NewBlockExpression(statements)
	annotateExpression(block, node)
	return block, binding, nil
}

func (ctx *parseContext) parseRescueExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "rescue_expression" {
		return nil, fmt.Errorf("parser: expected rescue_expression node")
	}
	if node.NamedChildCount() == 0 {
		return nil, fmt.Errorf("parser: rescue expression missing monitored expression")
	}

	var monitoredNode *sitter.Node
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || nodeKind(child) == "rescue_block" {
			continue
		}
		monitoredNode = child
		break
	}

	if monitoredNode == nil {
		return nil, fmt.Errorf("parser: rescue expression missing monitored expression")
	}

	expr, err := ctx.parseExpression(monitoredNode)
	if err != nil {
		return nil, err
	}

	rescueNode := childByFieldName(node, "rescue")
	if rescueNode == nil {
		return nil, fmt.Errorf("parser: rescue expression missing rescue block")
	}

	clauses, err := ctx.parseRescueBlock(rescueNode)
	if err != nil {
		return nil, err
	}

	if assignment, ok := expr.(*ast.AssignmentExpression); ok && !groupedExpressionNode(monitoredNode) {
		if assignment.Right == nil {
			return nil, fmt.Errorf("parser: rescue assignment missing right-hand expression")
		}
		rescueExpr := annotateExpression(ast.NewRescueExpression(assignment.Right, clauses), node)
		assignment.Right = rescueExpr
		extendExpressionToNode(assignment, node)
		return assignment, nil
	}

	return annotateExpression(ast.NewRescueExpression(expr, clauses), node), nil
}

func (ctx *parseContext) parseRescueBlock(node *sitter.Node) ([]*ast.MatchClause, error) {
	if node == nil || nodeKind(node) != "rescue_block" {
		return nil, fmt.Errorf("parser: expected rescue_block node")
	}

	var clauses []*ast.MatchClause
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || nodeKind(child) != "match_clause" {
			continue
		}
		clause, err := ctx.parseMatchClause(child)
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, clause)
	}

	if len(clauses) == 0 {
		return nil, fmt.Errorf("parser: rescue block requires at least one clause")
	}

	return clauses, nil
}

func (ctx *parseContext) parseEnsureExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "ensure_expression" {
		return nil, fmt.Errorf("parser: expected ensure_expression node")
	}

	var tryNode *sitter.Node
	ensureNode := childByFieldName(node, "ensure")
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || child == ensureNode {
			continue
		}
		tryNode = child
		break
	}

	if tryNode == nil {
		return nil, fmt.Errorf("parser: ensure expression missing try expression")
	}

	tryExpr, err := ctx.parseExpression(tryNode)
	if err != nil {
		return nil, err
	}

	if ensureNode == nil {
		return nil, fmt.Errorf("parser: ensure expression missing ensure block")
	}

	ensureBlock, err := ctx.parseBlock(ensureNode)
	if err != nil {
		return nil, err
	}

	if assignment, ok := tryExpr.(*ast.AssignmentExpression); ok && !groupedExpressionNode(tryNode) {
		if assignment.Right == nil {
			return nil, fmt.Errorf("parser: ensure assignment missing right-hand expression")
		}
		ensureExpr := annotateExpression(ast.NewEnsureExpression(assignment.Right, ensureBlock), node)
		assignment.Right = ensureExpr
		extendExpressionToNode(assignment, node)
		return assignment, nil
	}

	return annotateExpression(ast.NewEnsureExpression(tryExpr, ensureBlock), node), nil
}

func (ctx *parseContext) parseMatchExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "match_expression" {
		return nil, fmt.Errorf("parser: expected match_expression node")
	}

	subjectNode := childByFieldName(node, "subject")
	if subjectNode == nil {
		return nil, fmt.Errorf("parser: match expression missing subject")
	}

	subject, err := ctx.parseExpression(subjectNode)
	if err != nil {
		return nil, err
	}

	var clauses []*ast.MatchClause
	optional := false
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child != nil && nodeKind(child) == "optional_match" {
			optional = true // `match?`
			continue
		}
		if child == nil || nodeKind(child) != "match_clause" {
			continue
		}
		clause, err := ctx.parseMatchClause(child)
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, clause)
	}

	if len(clauses) == 0 {
		return nil, fmt.Errorf("parser: match expression requires at least one clause")
	}

	match := ast.NewMatchExpression(subject, clauses)
	match.Optional = optional
	return annotateExpression(match, node), nil
}

func (ctx *parseContext) parseMatchClause(node *sitter.Node) (*ast.MatchClause, error) {
	if node == nil || nodeKind(node) != "match_clause" {
		return nil, fmt.Errorf("parser: expected match_clause node")
	}

	patternNode := childByFieldName(node, "pattern")
	if patternNode == nil {
		return nil, fmt.Errorf("parser: match clause missing pattern")
	}
	pattern, err := ctx.parsePattern(patternNode)
	if err != nil {
		return nil, err
	}

	var guardExpr ast.Expression
	if guardNode := childByFieldName(node, "guard"); guardNode != nil {
		guardChild := firstNamedChild(guardNode)
		if guardChild == nil {
			return nil, fmt.Errorf("parser: match guard missing expression")
		}
		expr, err := ctx.parseExpression(guardChild)
		if err != nil {
			return nil, err
		}
		guardExpr = expr
	}

	bodyNode := childByFieldName(node, "body")
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: match clause missing body")
	}

	var body ast.Expression
	if nodeKind(bodyNode) == "block" {
		block, err := ctx.parseBlock(bodyNode)
		if err != nil {
			return nil, err
		}
		body = block
	} else {
		expr, err := ctx.parseExpression(bodyNode)
		if err != nil {
			return nil, err
		}
		body = expr
	}

	clause := ast.NewMatchClause(pattern, body, guardExpr)
	annotateSpan(clause, node)
	return clause, nil
}

func (ctx *parseContext) parseIfExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil {
		return nil, fmt.Errorf("parser: if expression missing node")
	}
	if nodeKind(node) == "if_expression" {
		if child := firstNamedChild(node); child != nil && (nodeKind(child) == "if_expression_with_else" || nodeKind(child) == "if_expression_without_else") {
			node = child
		}
	}
	conditionNode := childByFieldName(node, "condition")
	if conditionNode == nil {
		return nil, fmt.Errorf("parser: if expression missing condition")
	}
	condition, err := ctx.parseExpression(conditionNode)
	if err != nil {
		return nil, err
	}
	bodyNode := childByFieldName(node, "consequence")
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: if expression missing body")
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}
	clauses := make([]*ast.ElseIfClause, 0)
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if nodeKind(child) == "elsif_clause" {
			clause, err := ctx.parseElseIfClause(child)
			if err != nil {
				return nil, err
			}
			clauses = append(clauses, clause)
		}
	}
	var elseBody *ast.BlockExpression
	if elseNode := childByFieldName(node, "alternative"); elseNode != nil {
		block, err := ctx.parseBlock(elseNode)
		if err != nil {
			return nil, err
		}
		elseBody = block
	} else if elseClause := childByFieldName(node, "else_clause"); elseClause != nil {
		bodyNode := childByFieldName(elseClause, "alternative")
		if bodyNode == nil {
			bodyNode = firstNamedChild(elseClause)
		}
		if bodyNode == nil {
			return nil, fmt.Errorf("parser: else clause missing body")
		}
		block, err := ctx.parseBlock(bodyNode)
		if err != nil {
			return nil, err
		}
		elseBody = block
	}
	return scopeIfChain(node, condition, body, clauses, elseBody), nil
}

// scopeIfChain builds an if/elsif chain. Each condition that declares or
// assigns (`if s: String := v`) starts a block holding the rest of the chain,
// so its names do not outlive the statement and a later condition can bind
// the same name (spec 8.1.1). The checker limits them to their own branch.
func scopeIfChain(node *sitter.Node, condition ast.Expression, body *ast.BlockExpression, clauses []*ast.ElseIfClause, elseBody *ast.BlockExpression) ast.Expression {
	if conditionBinds(condition) {
		if len(clauses) > 0 {
			rest := scopeIfChain(node, clauses[0].Condition, clauses[0].Body, clauses[1:], elseBody)
			elseBody = asBlock(rest, node)
			clauses = nil
		}
		ifExpr := annotateExpression(ast.NewIfExpression(condition, body, nil, elseBody), node)
		return annotateExpression(ast.NewBlockExpression([]ast.Statement{ifExpr}), node)
	}
	for k, clause := range clauses {
		if conditionBinds(clause.Condition) {
			rest := scopeIfChain(node, clause.Condition, clause.Body, clauses[k+1:], elseBody)
			elseBody = asBlock(rest, node)
			clauses = clauses[:k]
			break
		}
	}
	return annotateExpression(ast.NewIfExpression(condition, body, clauses, elseBody), node)
}

func asBlock(expr ast.Expression, node *sitter.Node) *ast.BlockExpression {
	if block, ok := expr.(*ast.BlockExpression); ok {
		return block
	}
	return annotateExpression(ast.NewBlockExpression([]ast.Statement{expr}), node).(*ast.BlockExpression)
}

func (ctx *parseContext) parseElseIfClause(node *sitter.Node) (*ast.ElseIfClause, error) {
	bodyNode := childByFieldName(node, "consequence")
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: elsif clause missing body")
	}
	body, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}
	conditionNode := childByFieldName(node, "condition")
	if conditionNode == nil {
		return nil, fmt.Errorf("parser: elsif clause missing condition")
	}
	condExpr, err := ctx.parseExpression(conditionNode)
	if err != nil {
		return nil, err
	}
	clause := ast.NewElseIfClause(body, condExpr)
	annotateSpan(clause, node)
	return clause, nil
}

func (ctx *parseContext) parseRangeExpression(node *sitter.Node) (ast.Expression, error) {
	operatorNode := childByFieldName(node, "operator")
	if operatorNode == nil || node.NamedChildCount() < 2 {
		if child := firstNamedChild(node); child != nil {
			expr, err := ctx.parseExpression(child)
			if err != nil {
				return nil, err
			}
			return annotateExpression(expr, node), nil
		}
		return nil, fmt.Errorf("parser: malformed range expression")
	}
	startExpr, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}
	endExpr, err := ctx.parseExpression(node.NamedChild(1))
	if err != nil {
		return nil, err
	}
	operatorText := strings.TrimSpace(sliceContent(operatorNode, ctx.source))
	inclusive := operatorText == ".."
	if operatorText != ".." && operatorText != "..." {
		return nil, fmt.Errorf("parser: unsupported range operator %q", operatorText)
	}
	return annotateExpression(ast.NewRangeExpression(startExpr, endExpr, inclusive), node), nil
}
