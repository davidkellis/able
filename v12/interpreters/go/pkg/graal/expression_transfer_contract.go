package graal

import "able/interpreter-go/pkg/ast"

// A missing operand value does not enable an otherwise unavailable operator on
// a known receiver. Dynamic/unknown receivers retain their runtime checks.
func (g *gen) checkAbruptOperatorContract(expr ast.Expression) error {
	binary, ok := expr.(*ast.BinaryExpression)
	if !ok || g.inDynamicRealm() {
		return nil
	}
	left, err := g.inferType(binary.Left)
	if err != nil {
		return err
	}
	return g.checkAbruptBinaryType(binary, g.dynamicOperandType(left))
}

func (g *gen) checkAbruptBinaryType(binary *ast.BinaryExpression, left valType) error {
	if left.kind == kindNever || containsOpenFieldCarrier(left, nil) || g.directDynamicResult(binary.Left) {
		return nil
	}
	joined := left.kind == kindOption || left.kind == kindResult
	if layout := unionValueLayout(left); left.kind == kindUnion && layout != nil && layout.source == "" {
		joined = true
	}
	if joined {
		parts := patternAlternatives(left)
		if len(parts) == 0 {
			return g.fail(binary, "operator %s requires a resolved operand domain", binary.Operator)
		}
		for _, part := range parts {
			if part.same(left) {
				return g.fail(binary, "operator %s requires a resolved operand domain", binary.Operator)
			}
			if err := g.checkAbruptBinaryType(binary, part); err != nil {
				return err
			}
		}
		return nil
	}
	if isComparison(binary.Operator) {
		return g.checkAbruptComparison(binary, left)
	}
	if left.numeric() {
		switch binary.Operator {
		case "//", "%", "/%", ".&", ".|", ".^", ".<<", ".>>":
			if !left.integer() {
				return g.fail(binary, "operator %s requires integer operands", binary.Operator)
			}
		}
		return nil
	}
	if left.kind == kindString && binary.Operator == "+" {
		return nil
	}
	protocol, mapped := binaryProtocol(binary.Operator)
	if !mapped {
		return g.fail(binary, "operator %s requires numeric operands", binary.Operator)
	}
	candidate, err := g.protocolMethod(left, protocol.iface, protocol.method, []ast.Expression{binary.Right}, binary)
	if err == nil && candidate == nil {
		err = g.fail(binary, "operator %s requires an applicable %s implementation", binary.Operator, protocol.iface)
	}
	return err
}

func (g *gen) checkAbruptComparison(expr *ast.BinaryExpression, left valType) error {
	equality := expr.Operator == "==" || expr.Operator == "!="
	if left.numeric() || left.character || left.kind == kindString {
		return nil
	}
	if equality && (left.kind == kindBool || left.kind == kindNil || left.kind == kindUnit || left.kind == kindHostHandle) {
		return nil
	}
	if left.kind == kindHostHandle {
		return g.fail(expr, "opaque handles do not support ordering")
	}
	protocols := []operatorProtocol{{"Ord", "cmp"}, {"PartialOrd", "partial_cmp"}}
	if equality {
		protocols = []operatorProtocol{{"Eq", "eq"}, {"PartialEq", "eq"}}
	}
	for _, protocol := range protocols {
		candidate, err := g.protocolMethod(left, protocol.iface, protocol.method, []ast.Expression{expr.Right}, expr)
		if err != nil {
			return err
		}
		if candidate == nil {
			continue
		}
		if equality {
			if candidate.ret.kind != kindBool {
				return g.fail(expr, "equality implementation must return bool")
			}
			return nil
		}
		_, _, err = g.orderingTags(candidate.ret, expr)
		return err
	}
	return g.fail(expr, "operator %s requires an applicable comparison implementation", expr.Operator)
}
