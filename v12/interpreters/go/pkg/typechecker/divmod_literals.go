package typechecker

import "able/interpreter-go/pkg/ast"

// UntypedDivMod reports a `/%` of two literal-only operands. An expected
// `DivMod T` gives them the type T (spec 6.1.1).
func UntypedDivMod(expr ast.Expression) bool {
	pair, ok := expr.(*ast.BinaryExpression)
	return ok && pair != nil && pair.Operator == "/%" && untypedNumericExpression(pair.Left) && untypedNumericExpression(pair.Right)
}

func (c *Checker) adoptDivModContext(expr *ast.BinaryExpression, actual, expected Type) (Type, bool) {
	if !UntypedDivMod(expr) {
		return actual, false
	}
	var element Type
	for _, member := range append(expectedMembers(expected), expected) {
		shape, args, ok := structUpdateSource(member)
		if !ok || shape.StructName != "DivMod" || len(args) != 1 {
			continue
		}
		if element != nil && !sameType(element, args[0]) {
			return actual, false
		}
		element = args[0]
	}
	target, ok := primitiveNumericTarget(element)
	if !ok || !isIntegerType(target) {
		return actual, false
	}
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		if _, misfit := untypedLiteralFit(operand, target); misfit != "" {
			return actual, false
		}
	}
	c.adoptUntypedNumeric(expr.Left, target)
	c.adoptUntypedNumeric(expr.Right, target)
	adopted := divModOf(target)
	c.infer.set(expr, adopted)
	return adopted, true
}
