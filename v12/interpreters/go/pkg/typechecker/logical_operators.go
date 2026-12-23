package typechecker

import "able/interpreter-go/pkg/ast"

// logicalResultType is the type of `left && right` or `left || right`, which
// yields one of its operands: the union of both, or the one operand that can
// be the result when the truth of the left one is known (spec 6.3.2, 6.11).
func (c *Checker) logicalResultType(expr *ast.BinaryExpression, left, right Type) Type {
	if left == nil || right == nil || isUnknownType(left) || isUnknownType(right) {
		return mergeBranchTypes([]Type{left, right})
	}
	if truth, known := c.knownTruth(expr.Left, left); known {
		if truth == (expr.Operator == "||") {
			return left
		}
		return right
	}
	return buildUnionType(left, right)
}

// knownTruth is the truth every value of the expression has, if its type
// decides it: nil and Errors are falsy, anything else but a bool is truthy.
func (c *Checker) knownTruth(expr ast.Expression, typ Type) (truth, known bool) {
	if literal, ok := expr.(*ast.BooleanLiteral); ok {
		return literal.Value, true
	}
	switch t := unwrapPatternCoverageAlias(normalizeSpecialType(typ)).(type) {
	case PrimitiveType:
		return t.Kind != PrimitiveNil, t.Kind != PrimitiveBool
	case IntegerType, FloatType, ArrayType, FunctionType, MapType, RangeType:
		return true, true
	case StructType, StructInstanceType:
		return !isFailureType(c, t), true
	}
	return false, false
}
