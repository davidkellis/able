package graal

import "able/interpreter-go/pkg/ast"

type operatorProtocol struct{ iface, method string }

func binaryProtocol(op string) (operatorProtocol, bool) {
	switch op {
	case "+":
		return operatorProtocol{"Add", "add"}, true
	case "-":
		return operatorProtocol{"Sub", "sub"}, true
	case "*":
		return operatorProtocol{"Mul", "mul"}, true
	case "/":
		return operatorProtocol{"Div", "div"}, true
	case "%":
		return operatorProtocol{"Rem", "rem"}, true
	case ".&":
		return operatorProtocol{"BitAnd", "bit_and"}, true
	case ".|":
		return operatorProtocol{"BitOr", "bit_or"}, true
	case ".^":
		return operatorProtocol{"BitXor", "bit_xor"}, true
	case ".<<":
		return operatorProtocol{"Shl", "shl"}, true
	case ".>>":
		return operatorProtocol{"Shr", "shr"}, true
	}
	return operatorProtocol{}, false
}

func (g *gen) protocolBinary(expr *ast.BinaryExpression) (*callableCandidate, valType, bool, error) {
	if _, open, err := g.dynamicArithmeticTypes(expr); open || err != nil {
		return nil, valType{}, false, err
	}
	// Operand inference can finish a loop/handler plan that was unavailable
	// during the earlier syntactic transfer check. No operator target is used.
	if !containsPlaceholder(expr) && (g.statementTerminates(expr.Left) || g.statementTerminates(expr.Right)) {
		return nil, valType{kind: kindNever}, false, nil
	}
	protocol, mapped := binaryProtocol(expr.Operator)
	if !mapped {
		return nil, valType{}, false, nil
	}
	left, err := g.inferType(expr.Left)
	if err != nil {
		return nil, valType{}, true, err
	}
	left = g.designatedValue(expr, g.dynamicOperatorType(left))
	if !hasSelectedNamedProtocol(left, protocol.iface) &&
		(left.numeric() || left.kind == kindString || left.kind == kindFieldValue || left.kind == kindUnion && len(numericUnionVariants(left)) != 0) {
		right, err := g.inferType(expr.Right)
		right = g.dynamicOperatorType(right)
		if waitingForReturn(err) {
			return nil, left, true, err
		}
		if err == nil {
			if typ, numeric := g.numericUnionBinaryType(left, right, expr.Operator); numeric {
				return nil, typ, false, nil
			}
			if typ, numeric, err := g.numericUnionDispatchType(expr, left, right); numeric || err != nil {
				return nil, typ, err != nil, err
			}
		}
		if err == nil && (left.numeric() && right.numeric() || left.kind == kindString && right.kind == kindString && expr.Operator == "+") {
			return nil, left, false, nil
		}
		if err == nil && expr.Operator == "+" && (left.kind == kindString && right.kind == kindFieldValue || left.kind == kindFieldValue && right.kind == kindString) {
			return nil, stringType(), false, nil
		}
	}
	if left.kind == kindInterface {
		return nil, left, true, g.fail(expr, "operator %s requires concrete operands", expr.Operator)
	}
	candidate, err := g.protocolMethod(left, protocol.iface, protocol.method, []ast.Expression{expr.Right}, expr)
	if candidate != nil {
		if right, err := g.inferType(expr.Right); err == nil && right.kind == kindInterface {
			return nil, left, true, g.fail(expr, "operator %s requires concrete operands", expr.Operator)
		}
	}
	if err == nil && candidate == nil {
		err = g.missingOperator(expr, left)
	}
	return candidate, left, true, err
}

func (g *gen) protocolUnary(expr *ast.UnaryExpression) (*callableCandidate, valType, bool, error) {
	protocol := operatorProtocol{}
	switch expr.Operator {
	case ast.UnaryOperatorNegate:
		protocol = operatorProtocol{"Neg", "neg"}
	case ast.UnaryOperatorBitNot:
		protocol = operatorProtocol{"Not", "not"}
	default:
		return nil, valType{}, false, nil
	}
	typ, err := g.inferType(expr.Operand)
	if g.openOperand(typ) || g.directDynamicResult(expr.Operand) {
		return nil, typ, false, err
	}
	typ = g.designatedValue(expr, g.dynamicOperatorType(typ))
	if err != nil || typ.kind == kindNever || !hasSelectedNamedProtocol(typ, protocol.iface) && (typ.numeric() || numericUnaryUnion(typ, expr.Operator)) {
		return nil, typ, false, err
	}
	if typ.kind == kindInterface {
		return nil, typ, true, g.fail(expr, "operator %s requires a concrete operand", expr.Operator)
	}
	candidate, err := g.protocolMethod(typ, protocol.iface, protocol.method, nil, expr)
	if err == nil && candidate == nil {
		err = g.fail(expr, "'%s' has no implementation for %s%s", expr.Operator, typ, taskHint(typ))
	}
	return candidate, typ, true, err
}

func (g *gen) scanOperatorArguments(expr *ast.BinaryExpression) (bool, error) {
	if g.ownsPlaceholder(expr) {
		return false, nil
	}
	candidate, _, found, err := g.protocolBinary(expr)
	if !found || err != nil {
		return found, err
	}
	want := candidate.params[1]
	if err := g.noteExpectedLambda(expr.Right, want); err != nil {
		return true, err
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = want, true
	err = g.scanExpr(expr.Right)
	g.hint, g.hinted = saved, hinted
	return true, err
}

// A placeholder in a callable operator parameter belongs to that argument.
// With no placeholders in the receiver, selecting its protocol cannot depend
// on the enclosing placeholder's parameters.
func (g *gen) operatorExpectsCallable(expr ast.Expression) bool {
	binary, ok := expr.(*ast.BinaryExpression)
	if !ok || containsPlaceholder(binary.Left) || !containsPlaceholder(binary.Right) {
		return false
	}
	protocol, ok := binaryProtocol(binary.Operator)
	if !ok {
		return false
	}
	value, err := g.inferUnhinted(binary.Left)
	if err != nil {
		return false
	}
	candidate, err := g.protocolMethod(value, protocol.iface, protocol.method, []ast.Expression{binary.Right}, binary)
	return err == nil && candidate != nil && candidate.params[1].kind == kindFunc
}
