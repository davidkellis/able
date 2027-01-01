package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// OpenArithmetic reports an arithmetic expression whose operands are literals
// without a suffix and open calls, at least one of them: `box(1).v + 5`. It
// takes the number type its context needs, as `1 + 5` does (spec 6.1.1, 7.1.4).
func OpenArithmetic(expr ast.Expression) bool {
	open := func(operand ast.Expression) bool {
		return OpenCallExpression(operand) && !PartlyTypedCall(operand)
	}
	switch value := expr.(type) {
	case *ast.UnaryExpression:
		return value.Operator == ast.UnaryOperatorNegate && open(value.Operand)
	case *ast.BinaryExpression:
		return untypedValueOperators[value.Operator] && !untypedNumericExpression(value) &&
			(untypedNumericExpression(value.Left) || open(value.Left)) && (untypedNumericExpression(value.Right) || open(value.Right))
	}
	return false
}

// adoptOpenArithmetic checks such an expression again with operands of the
// expected number type, when all of them can have it.
func (c *Checker) adoptOpenArithmetic(env *Environment, expr ast.Expression, actual, expected Type) ([]Diagnostic, Type, bool) {
	target, number := primitiveNumericTarget(c.numericLiteralContext(expected))
	if !number || !OpenArithmetic(expr) || c.convertsInExpectedContext(typeWithoutLiteralMetadata(actual), expected) {
		return nil, nil, false
	}
	diags, typ := c.speculativeChecker().checkOperandsAs(env, expr, target)
	if len(diags) != 0 || !sameType(typ, target) {
		return nil, nil, false
	}
	diags, typ = c.checkOperandsAs(env, expr, target)
	return diags, typ, true
}

func (c *Checker) checkOperandsAs(env *Environment, expr ast.Expression, target Type) (diags []Diagnostic, result Type) {
	switch value := expr.(type) {
	case *ast.UnaryExpression:
		if number, ok := target.(IntegerType); ok && strings.HasPrefix(number.Suffix, "u") {
			return nil, UnknownType{} // like the literal -1
		}
		diags, result = c.checkExpressionWithExpectedType(env, value.Operand, target)
	case *ast.BinaryExpression:
		leftDiags, left := c.checkExpressionWithExpectedType(env, value.Left, target)
		rightDiags, right := c.checkExpressionWithExpectedType(env, value.Right, target)
		diags, result = c.checkBinaryOperator(value, left, right)
		diags = append(append(leftDiags, rightDiags...), diags...)
	}
	result = typeWithoutLiteralMetadata(result)
	c.infer.set(expr, result)
	return diags, result
}
