package parser

import (
	"able/interpreter-go/pkg/ast"
	"fmt"
	sitter "github.com/tree-sitter/go-tree-sitter"
	"strconv"
	"strings"
)

var infixOperatorSets = map[string][]string{
	"logical_or_expression":     {"||"},
	"logical_and_expression":    {"&&"},
	"bitwise_or_expression":     {".|"},
	"bitwise_xor_expression":    {".^"},
	"bitwise_and_expression":    {".&"},
	"equality_expression":       {"==", "!="},
	"comparison_expression":     {">", "<", ">=", "<="},
	"shift_expression":          {".<<", ".>>"},
	"additive_expression":       {"+", "-"},
	"multiplicative_expression": {"*", "/", "//", "%", "/%"},
	"exponent_expression":       {"^"},
}

var assignmentOperatorMap = map[string]ast.AssignmentOperator{
	":=":   ast.AssignmentDeclare,
	"=":    ast.AssignmentAssign,
	"+=":   ast.AssignmentAdd,
	"-=":   ast.AssignmentSub,
	"*=":   ast.AssignmentMul,
	"/=":   ast.AssignmentDiv,
	"%=":   ast.AssignmentMod,
	".&=":  ast.AssignmentBitAnd,
	".|=":  ast.AssignmentBitOr,
	".^=":  ast.AssignmentBitXor,
	".<<=": ast.AssignmentShiftL,
	".>>=": ast.AssignmentShiftR,
}

func parseExpressionInternal(ctx *parseContext, node *sitter.Node) (ast.Expression, error) {
	if node == nil {
		return nil, fmt.Errorf("parser: nil expression node")
	}

	source := ctx.source

	switch nodeKind(node) {
	case "identifier", "keyword_identifier":
		expr, err := parseIdentifier(node, source)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "number_literal":
		expr, err := ctx.parseNumberLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "boolean_literal":
		expr, err := ctx.parseBooleanLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "nil_literal":
		expr, err := ctx.parseNilLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "void_literal":
		// The canonical AST already represents the unit value with an empty
		// block. Keep one unit encoding across source literals and do {}.
		return annotateExpression(ast.NewBlockExpression([]ast.Statement{}), node), nil
	case "string_literal":
		expr, err := ctx.parseStringLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "character_literal":
		expr, err := ctx.parseCharLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "array_literal":
		expr, err := ctx.parseArrayLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "map_literal":
		expr, err := ctx.parseMapLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "struct_literal":
		expr, err := ctx.parseStructLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "block":
		expr, err := ctx.parseBlock(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "expression_list":
		expr, err := ctx.parseExpressionList(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "do_expression":
		expr, err := ctx.parseDoExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "verbose_lambda_expression":
		expr, err := ctx.parseVerboseLambdaExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "lambda_expression":
		expr, err := ctx.parseLambdaExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "postfix_expression":
		expr, err := ctx.parsePostfixExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "call_target":
		expr, err := ctx.parsePostfixExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "member_access":
		if node.NamedChildCount() < 2 {
			return nil, fmt.Errorf("parser: malformed member access")
		}
		objectExpr, err := parseExpressionInternal(ctx, node.NamedChild(0))
		if err != nil {
			return nil, err
		}
		memberExpr, err := parseExpressionInternal(ctx, node.NamedChild(1))
		if err != nil {
			return nil, err
		}
		memberAccess := ast.NewMemberAccessExpression(objectExpr, memberExpr)
		if opNode := childByFieldName(node, "operator"); opNode != nil {
			operatorText := strings.TrimSpace(sliceContent(opNode, source))
			if operatorText == "?." {
				memberAccess.Safe = true
			}
		}
		return annotateExpression(memberAccess, node), nil
	case "spawn_expression":
		expr, err := ctx.parseSpawnExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "await_expression":
		expr, err := ctx.parseAwaitExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "while_expression", "for_expression":
		return ctx.parseLoopValueExpression(node)
	case "loop_expression":
		expr, err := ctx.parseLoopExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "breakpoint_expression":
		expr, err := ctx.parseBreakpointExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "handling_expression":
		expr, err := ctx.parseHandlingExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "rescue_expression":
		expr, err := ctx.parseRescueExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "ensure_expression":
		expr, err := ctx.parseEnsureExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "if_expression":
		expr, err := ctx.parseIfExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "if_expression_with_else":
		expr, err := ctx.parseIfExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "if_expression_without_else":
		expr, err := ctx.parseIfExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "match_expression":
		expr, err := ctx.parseMatchExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "range_expression":
		expr, err := ctx.parseRangeExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "assignment_expression":
		expr, err := ctx.parseAssignmentExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "cast_expression":
		expr, err := ctx.parseCastExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "unary_expression":
		expr, err := ctx.parseUnaryExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "implicit_member_expression":
		expr, err := ctx.parseImplicitMemberExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "placeholder_expression":
		expr, err := ctx.parsePlaceholderExpression(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "interpolated_string":
		expr, err := ctx.parseInterpolatedString(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "iterator_literal":
		expr, err := ctx.parseIteratorLiteral(node)
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "parenthesized_expression":
		if child := firstNamedChild(node); child != nil {
			expr, err := parseExpressionInternal(ctx, child)
			if err != nil {
				return nil, err
			}
			return annotateExpression(expr, node), nil
		}
		return nil, fmt.Errorf("parser: empty parenthesized expression")
	case "pipe_expression":
		expr, err := ctx.parsePipeExpression(node, "|>")
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "low_precedence_pipe_expression":
		expr, err := ctx.parsePipeExpression(node, "|>>")
		if err != nil {
			return nil, err
		}
		return expr, nil
	case "matchable_expression":
		if child := firstNamedChild(node); child != nil {
			expr, err := parseExpressionInternal(ctx, child)
			if err != nil {
				return nil, err
			}
			return annotateExpression(expr, node), nil
		}
	case "pipe_operand_base":
		if child := firstNamedChild(node); child != nil {
			expr, err := parseExpressionInternal(ctx, child)
			if err != nil {
				return nil, err
			}
			return annotateExpression(expr, node), nil
		}
	}

	if operators, ok := infixOperatorSets[nodeKind(node)]; ok {
		expr, err := ctx.parseInfixExpression(node, operators)
		if err != nil {
			return nil, err
		}
		return expr, nil
	}

	if child := firstNamedChild(node); child != nil && child != node {
		expr, err := parseExpressionInternal(ctx, child)
		if err != nil {
			return nil, err
		}
		return annotateExpression(expr, node), nil
	}

	if id, ok := findIdentifier(node, source); ok {
		return annotateExpression(id, node), nil
	}

	return nil, fmt.Errorf("parser: unsupported expression kind %q", nodeKind(node))
}

func (ctx *parseContext) parsePostfixExpression(node *sitter.Node) (ast.Expression, error) {
	if node.NamedChildCount() == 0 {
		return nil, fmt.Errorf("parser: empty postfix expression")
	}

	source := ctx.source

	result, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}

	var (
		pendingTypeArgs []ast.TypeExpression
		lastCall        *ast.FunctionCall
	)

	for i := uint(1); i < node.NamedChildCount(); i++ {
		suffix := node.NamedChild(i)
		prev := result
		switch nodeKind(suffix) {
		case "member_access":
			memberNode := childByFieldName(suffix, "member")
			if memberNode == nil {
				memberNode = firstNamedChild(suffix)
			}
			if memberNode == nil {
				return nil, fmt.Errorf("parser: member access missing member")
			}

			var (
				memberExpr ast.Expression
				err        error
			)

			if nodeKind(memberNode) == "numeric_member" {
				valueText := sliceContent(memberNode, source)
				if valueText == "" {
					return nil, fmt.Errorf("parser: empty numeric member access")
				}
				intValue, convErr := strconv.Atoi(valueText)
				if convErr != nil {
					return nil, fmt.Errorf("parser: invalid numeric member %q", valueText)
				}
				memberExpr = annotateExpression(ast.Int(int64(intValue)), memberNode)
			} else {
				memberExpr, err = ctx.parseExpression(memberNode)
				if err != nil {
					return nil, err
				}
			}
			memberAccess := ast.NewMemberAccessExpression(prev, memberExpr)
			if opNode := childByFieldName(suffix, "operator"); opNode != nil {
				operatorText := strings.TrimSpace(sliceContent(opNode, source))
				if operatorText == "?." {
					memberAccess.Safe = true
				}
			}
			annotateCompositeExpression(memberAccess, prev, suffix)
			result = memberAccess
			lastCall = nil
		case "type_arguments":
			typeArgs, err := ctx.parseTypeArgumentList(suffix)
			if err != nil {
				return nil, err
			}
			pendingTypeArgs = typeArgs
			lastCall = nil
		case "index_suffix":
			if suffix.NamedChildCount() == 0 {
				return nil, fmt.Errorf("parser: index expression missing index value")
			}
			if suffix.NamedChildCount() > 1 {
				return nil, fmt.Errorf("parser: slice expressions are not supported yet")
			}
			indexExpr, err := ctx.parseExpression(suffix.NamedChild(0))
			if err != nil {
				return nil, err
			}
			indexed := ast.NewIndexExpression(prev, indexExpr)
			annotateCompositeExpression(indexed, prev, suffix)
			result = indexed
			lastCall = nil
		case "call_suffix":
			args, err := ctx.parseCallArguments(suffix)
			if err != nil {
				return nil, err
			}
			typeArgs := pendingTypeArgs
			pendingTypeArgs = nil

			callExpr := ast.NewFunctionCall(prev, args, typeArgs, false)
			annotateCompositeExpression(callExpr, prev, suffix)
			result = callExpr
			lastCall = callExpr
		case "using_clause":
			if err := ctx.attachUsingClause(lastCall, suffix); err != nil {
				return nil, err
			}
		case "source_block":
			callExpr, err := dynamicDefinitionBlockCall(prev, suffix, source)
			if err != nil {
				return nil, err
			}
			result = callExpr
			lastCall = callExpr
		case "lambda_expression":
			lambdaExpr, err := ctx.parseLambdaExpression(suffix)
			if err != nil {
				return nil, err
			}

			typeArgs := pendingTypeArgs
			pendingTypeArgs = nil

			if lastCall != nil && !lastCall.IsTrailingLambda {
				lastCall.Arguments = append(lastCall.Arguments, lambdaExpr)
				lastCall.IsTrailingLambda = true
				extendExpressionToNode(lastCall, suffix)
				result = lastCall
				break
			}

			// Bind trailing lambda to RHS when the current expression is an assignment whose
			// right-hand side is (or becomes) a call.
			if assign, ok := result.(*ast.AssignmentExpression); ok {
				switch rhs := assign.Right.(type) {
				case *ast.FunctionCall:
					if !rhs.IsTrailingLambda {
						rhs.Arguments = append(rhs.Arguments, lambdaExpr)
						rhs.IsTrailingLambda = true
						extendExpressionToNode(rhs, suffix)
						lastCall = rhs
						break
					}
				default:
					callExpr := ast.NewFunctionCall(rhs, nil, typeArgs, true)
					callExpr.Arguments = append(callExpr.Arguments, lambdaExpr)
					annotateCompositeExpression(callExpr, rhs, suffix)
					assign.Right = callExpr
					lastCall = callExpr
					break
				}
				break
			}

			callExpr := ast.NewFunctionCall(prev, nil, typeArgs, true)
			callExpr.Arguments = append(callExpr.Arguments, lambdaExpr)
			annotateCompositeExpression(callExpr, prev, suffix)
			result = callExpr
			lastCall = callExpr
		case "unwrap_suffix":
			if len(pendingTypeArgs) > 0 {
				return nil, fmt.Errorf("parser: dangling type arguments before unwrap")
			}
			unwrap := ast.NewUnwrapExpression(prev)
			annotateCompositeExpression(unwrap, prev, suffix)
			result = unwrap
			lastCall = nil
		case "propagate_suffix":
			if len(pendingTypeArgs) > 0 {
				return nil, fmt.Errorf("parser: dangling type arguments before propagation")
			}
			prop := ast.NewPropagationExpression(prev)
			annotateCompositeExpression(prop, prev, suffix)
			result = prop
			lastCall = nil
		default:
			return nil, fmt.Errorf("parser: unsupported postfix suffix %q", nodeKind(suffix))
		}
	}

	if len(pendingTypeArgs) > 0 {
		return nil, fmt.Errorf("parser: dangling type arguments in expression")
	}

	return annotateExpression(result, node), nil
}

func (ctx *parseContext) parseCallArguments(node *sitter.Node) ([]ast.Expression, error) {
	args := make([]ast.Expression, 0)

	for j := uint(0); j < node.NamedChildCount(); j++ {
		child := node.NamedChild(j)
		if child == nil || !child.IsNamed() || isIgnorableNode(child) {
			continue
		}
		argExpr, err := ctx.parseExpression(child)
		if err != nil {
			return nil, err
		}
		args = append(args, argExpr)
	}

	return args, nil
}

func parseTypeArgumentList(node *sitter.Node, source []byte) ([]ast.TypeExpression, error) {
	if node == nil {
		return nil, nil
	}

	var args []ast.TypeExpression
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || !child.IsNamed() || isIgnorableNode(child) {
			continue
		}
		typeExpr := parseTypeExpression(child, source)
		if typeExpr == nil {
			return nil, fmt.Errorf("parser: unsupported type argument kind %q", nodeKind(child))
		}
		args = append(args, typeExpr)
	}

	return args, nil
}

func (ctx *parseContext) parseAssignmentExpression(node *sitter.Node) (ast.Expression, error) {
	operatorNode := childByFieldName(node, "operator")
	if operatorNode == nil {
		child := firstNamedChild(node)
		if child == nil {
			return nil, fmt.Errorf("parser: empty assignment expression")
		}
		expr, err := ctx.parseExpression(child)
		if err != nil {
			return nil, err
		}
		return annotateExpression(expr, node), nil
	}
	leftNode := childByFieldName(node, "left")
	rightNode := childByFieldName(node, "right")
	if leftNode == nil || rightNode == nil {
		return nil, fmt.Errorf("parser: malformed assignment expression")
	}
	left, err := ctx.parseAssignmentTarget(leftNode)
	if err != nil {
		return nil, err
	}
	right, err := ctx.parseExpression(rightNode)
	if err != nil {
		return nil, err
	}
	operatorText := strings.TrimSpace(sliceContent(operatorNode, ctx.source))
	operator, err := mapAssignmentOperator(operatorText)
	if err != nil {
		return nil, err
	}
	if elseNode := childByFieldName(node, "else"); elseNode != nil {
		return ctx.declarationElse(node, leftNode, operator, left, right, elseNode)
	}
	return annotateExpression(ast.NewAssignmentExpression(operator, left, right), node), nil
}

// declarationElse desugars `P := E else { B }` (spec 5.4) to
// `P := do { $else_N := E; $else_N match { case P => void, case _ => B }; $else_N }`.
// The bindings stay in the enclosing scope; B must not complete normally.
func (ctx *parseContext) declarationElse(node, leftNode *sitter.Node, operator ast.AssignmentOperator, left ast.AssignmentTarget, right ast.Expression, elseNode *sitter.Node) (ast.Expression, error) {
	if operator != ast.AssignmentDeclare && operator != ast.AssignmentAssign {
		return nil, fmt.Errorf("parser: else is allowed only after := or = (spec 5.4)")
	}
	if _, ok := left.(ast.Pattern); !ok {
		return nil, fmt.Errorf("parser: else requires a pattern on the left (spec 5.4)")
	}
	// The check gets its own copy of the pattern: analyses key facts by node.
	again, err := ctx.parseAssignmentTarget(leftNode)
	if err != nil {
		return nil, err
	}
	pattern, _ := again.(ast.Pattern)
	body, err := ctx.parseBlock(elseNode)
	if err != nil {
		return nil, err
	}
	ctx.elseBindings++
	name := fmt.Sprintf("$else_%d", ctx.elseBindings)
	check := ast.NewMatchExpression(ast.ID(name), []*ast.MatchClause{
		ast.NewMatchClause(pattern, ast.NewBlockExpression(nil), nil),
		ast.NewMatchClause(ast.NewWildcardPattern(), body, nil),
	})
	check.DeclarationElse = true
	annotateExpression(check, elseNode)
	checked := ast.NewBlockExpression([]ast.Statement{
		ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.ID(name), right),
		check,
		ast.ID(name),
	})
	annotateExpression(checked, node)
	assignment := ast.NewAssignmentExpression(operator, left, checked)
	assignment.PatternChecked = true
	return annotateExpression(assignment, node), nil
}

func (ctx *parseContext) parseAssignmentTarget(node *sitter.Node) (ast.AssignmentTarget, error) {
	if node == nil {
		return nil, fmt.Errorf("parser: nil assignment target")
	}
	switch nodeKind(node) {
	case "assignment_target":
		if child := firstNamedChild(node); child != nil {
			return ctx.parseAssignmentTarget(child)
		}
		return nil, fmt.Errorf("parser: empty assignment target")
	case "pattern", "pattern_base", "typed_pattern", "struct_pattern", "array_pattern":
		pattern, err := ctx.parsePattern(node)
		if err != nil {
			return nil, err
		}
		target, ok := pattern.(ast.AssignmentTarget)
		if !ok {
			return nil, fmt.Errorf("parser: pattern cannot be used as assignment target: %T", pattern)
		}
		return target, nil
	default:
		expr, err := ctx.parseExpression(node)
		if err != nil {
			return nil, err
		}
		target, ok := expr.(ast.AssignmentTarget)
		if !ok {
			return nil, fmt.Errorf("parser: expression cannot be used as assignment target: %T", expr)
		}
		return target, nil
	}
}

func (ctx *parseContext) parseUnaryExpression(node *sitter.Node) (ast.Expression, error) {
	operandNode := firstNamedChild(node)
	if operandNode == nil {
		return nil, fmt.Errorf("parser: unary expression missing operand")
	}
	if int(node.StartByte()) == int(operandNode.StartByte()) {
		expr, err := ctx.parseExpression(operandNode)
		if err != nil {
			return nil, err
		}
		return annotateExpression(expr, node), nil
	}
	operatorText := strings.TrimSpace(string(ctx.source[int(node.StartByte()):int(operandNode.StartByte())]))
	if operatorText == "" {
		expr, err := ctx.parseExpression(operandNode)
		if err != nil {
			return nil, err
		}
		return annotateExpression(expr, node), nil
	}
	operand, err := ctx.parseExpression(operandNode)
	if err != nil {
		return nil, err
	}
	switch operatorText {
	case "-":
		return annotateExpression(ast.NewUnaryExpression(ast.UnaryOperatorNegate, operand), node), nil
	case "!":
		return annotateExpression(ast.NewUnaryExpression(ast.UnaryOperatorNot, operand), node), nil
	case ".~":
		return annotateExpression(ast.NewUnaryExpression(ast.UnaryOperatorBitNot, operand), node), nil
	default:
		return nil, fmt.Errorf("parser: unsupported unary operator %q", operatorText)
	}
}

func (ctx *parseContext) parseCastExpression(node *sitter.Node) (ast.Expression, error) {
	if node.NamedChildCount() < 2 {
		if child := firstNamedChild(node); child != nil {
			return ctx.parseExpression(child)
		}
		return nil, fmt.Errorf("parser: cast expression missing target type")
	}
	baseExpr, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}
	result := baseExpr
	optional := false
	for i := uint(1); i < node.NamedChildCount(); i++ {
		typeNode := node.NamedChild(i)
		if typeNode == nil {
			continue
		}
		if typeNode.Kind() == "optional_cast" { // `as?` before the next type
			optional = true
			continue
		}
		targetType := ctx.parseTypeExpression(typeNode)
		if targetType == nil {
			return nil, fmt.Errorf("parser: cast expression missing target type")
		}
		if optional {
			result = ast.NewOptionalTypeCastExpression(result, targetType)
		} else {
			result = ast.NewTypeCastExpression(result, targetType)
		}
		optional = false
	}
	return annotateExpression(result, node), nil
}

func (ctx *parseContext) parsePipeExpression(node *sitter.Node, operator string) (ast.Expression, error) {
	if node.NamedChildCount() == 0 {
		return nil, fmt.Errorf("parser: empty pipe expression")
	}
	result, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}
	for i := uint(1); i < node.NamedChildCount(); i++ {
		stepNode := node.NamedChild(i)
		stepExpr, err := ctx.parseExpression(stepNode)
		if err != nil {
			return nil, err
		}
		prev := result
		result = annotateCompositeExpression(ast.NewBinaryExpression(operator, result, stepExpr), prev, stepNode)
	}
	return annotateExpression(result, node), nil
}

func (ctx *parseContext) parseInfixExpression(node *sitter.Node, operators []string) (ast.Expression, error) {
	count := node.NamedChildCount()
	if count == 0 {
		return nil, fmt.Errorf("parser: empty %s", nodeKind(node))
	}
	if count == 1 {
		expr, err := ctx.parseExpression(node.NamedChild(0))
		if err != nil {
			return nil, err
		}
		return annotateExpression(expr, node), nil
	}
	result, err := ctx.parseExpression(node.NamedChild(0))
	if err != nil {
		return nil, err
	}
	prevNode := node.NamedChild(0)
	for i := uint(1); i < count; i++ {
		rightNode := node.NamedChild(i)
		rightExpr, err := ctx.parseExpression(rightNode)
		if err != nil {
			return nil, err
		}
		operator := extractOperatorBetween(prevNode, rightNode, ctx.source, operators)
		if operator == "" {
			return nil, fmt.Errorf("parser: could not determine operator between operands in %s", nodeKind(node))
		}
		prev := result
		result = annotateCompositeExpression(ast.NewBinaryExpression(operator, result, rightExpr), prev, rightNode)
		prevNode = rightNode
	}
	return annotateExpression(result, node), nil
}

func extractOperatorBetween(left, right *sitter.Node, source []byte, allowed []string) string {
	if left == nil || right == nil {
		return ""
	}
	start := int(left.EndByte())
	end := int(right.StartByte())
	if start < 0 || end < start || end > len(source) {
		return ""
	}
	segment := strings.TrimSpace(string(source[start:end]))
	if segment == "" {
		return ""
	}
	for _, op := range allowed {
		if segment == op {
			return op
		}
	}
	for _, op := range allowed {
		if strings.Contains(segment, op) {
			return op
		}
	}
	return ""
}

func mapAssignmentOperator(op string) (ast.AssignmentOperator, error) {
	if operator, ok := assignmentOperatorMap[op]; ok {
		return operator, nil
	}
	return "", fmt.Errorf("parser: unsupported assignment operator %q", op)
}

func (ctx *parseContext) parseLambdaExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "lambda_expression" {
		return nil, fmt.Errorf("parser: expected lambda expression")
	}

	var params []*ast.FunctionParameter
	if paramsNode := childByFieldName(node, "parameters"); paramsNode != nil {
		for i := uint(0); i < paramsNode.NamedChildCount(); i++ {
			paramNode := paramsNode.NamedChild(i)
			if paramNode == nil || nodeKind(paramNode) != "lambda_parameter" {
				continue
			}
			param, err := parseLambdaParameter(paramNode, ctx.source)
			if err != nil {
				return nil, err
			}
			params = append(params, param)
		}
	}

	var returnType ast.TypeExpression
	if returnNode := childByFieldName(node, "return_type"); returnNode != nil {
		returnType = ctx.parseReturnType(returnNode)
	}

	bodyNode := childByFieldName(node, "body")
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: lambda missing body")
	}

	bodyExpr, err := ctx.parseExpression(bodyNode)
	if err != nil {
		return nil, err
	}
	// Preserve historical AST shape for single-expression lambdas while allowing
	// expression_list bodies for multi-expression lambdas.
	if nodeKind(bodyNode) == "expression_list" {
		if block, ok := bodyExpr.(*ast.BlockExpression); ok && block != nil && len(block.Body) == 1 {
			if expr, ok := block.Body[0].(ast.Expression); ok {
				bodyExpr = expr
			}
		}
	}

	return annotateExpression(ast.NewLambdaExpression(params, bodyExpr, returnType, nil, nil, false), node), nil
}

func (ctx *parseContext) parseVerboseLambdaExpression(node *sitter.Node) (ast.Expression, error) {
	if node == nil || nodeKind(node) != "verbose_lambda_expression" {
		return nil, fmt.Errorf("parser: expected verbose lambda expression")
	}

	params, err := ctx.parseParameterList(childByFieldName(node, "parameters"))
	if err != nil {
		return nil, err
	}

	returnType := ctx.parseReturnType(childByFieldName(node, "return_type"))
	generics, err := parseTypeParameters(childByFieldName(node, "type_parameters"), ctx.source)
	if err != nil {
		return nil, err
	}
	whereClause, err := parseWhereClause(childByFieldName(node, "where_clause"), ctx.source)
	if err != nil {
		return nil, err
	}

	bodyNode := childByFieldName(node, "body")
	if bodyNode == nil {
		return nil, fmt.Errorf("parser: verbose lambda missing body")
	}
	bodyExpr, err := ctx.parseBlock(bodyNode)
	if err != nil {
		return nil, err
	}

	return annotateExpression(ast.NewLambdaExpression(params, bodyExpr, returnType, generics, whereClause, true), node), nil
}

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

func (ctx *parseContext) parseExpressionList(node *sitter.Node) (*ast.BlockExpression, error) {
	statements := make([]ast.Statement, 0)
	appendStatement := func(stmt ast.Statement) {
		if stmt == nil {
			return
		}
		if lambda, ok := stmt.(*ast.LambdaExpression); ok && len(statements) > 0 {
			switch prev := statements[len(statements)-1].(type) {
			case *ast.AssignmentExpression:
				switch rhs := prev.Right.(type) {
				case *ast.FunctionCall:
					if len(rhs.Arguments) == 0 || rhs.Arguments[len(rhs.Arguments)-1] != lambda {
						rhs.Arguments = append(rhs.Arguments, lambda)
					}
					rhs.IsTrailingLambda = true
					return
				case ast.Expression:
					call := ast.NewFunctionCall(rhs, nil, nil, true)
					call.Arguments = []ast.Expression{lambda}
					prev.Right = call
					return
				}
			case *ast.FunctionCall:
				if len(prev.Arguments) == 0 || prev.Arguments[len(prev.Arguments)-1] != lambda {
					prev.Arguments = append(prev.Arguments, lambda)
				}
				prev.IsTrailingLambda = true
				return
			case ast.Expression:
				call := ast.NewFunctionCall(prev, nil, nil, true)
				call.Arguments = []ast.Expression{lambda}
				statements[len(statements)-1] = call
				return
			}
		}
		statements = append(statements, stmt)
	}
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || !child.IsNamed() {
			continue
		}
		if nodeKind(child) == "expression_list" {
			block, err := ctx.parseExpressionList(child)
			if err != nil {
				return nil, err
			}
			for _, stmt := range block.Body {
				appendStatement(stmt)
			}
			continue
		}
		stmt, err := ctx.parseStatement(child)
		if err != nil {
			return nil, err
		}
		appendStatement(stmt)
	}

	block := ast.NewBlockExpression(statements)
	annotateExpression(block, node)
	return block, nil
}

func (ctx *parseContext) parseExpression(node *sitter.Node) (ast.Expression, error) {
	expr, err := parseExpressionInternal(ctx, node)
	if err != nil {
		return nil, wrapParseError(node, err)
	}
	return expr, nil
}
