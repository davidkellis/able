package typechecker

import "able/interpreter-go/pkg/ast"

// adoptNumericLiteralContext resolves an unsuffixed integer literal against a
// concrete numeric expectation. The literal remains distinguishable from an
// explicitly suffixed source, but its inference fact carries the runtime and
// compiler carrier selected by the valid context.
func (c *Checker) adoptNumericLiteralContext(expr ast.Expression, actual Type, expected Type) (Type, bool) {
	literal, ok := expr.(*ast.IntegerLiteral)
	negative := false
	if unary, negated := expr.(*ast.UnaryExpression); negated && unary.Operator == ast.UnaryOperatorNegate {
		literal, ok = unary.Operand.(*ast.IntegerLiteral)
		negative = true
	}
	if !ok || literal == nil || literal.IntegerType != nil {
		return actual, false
	}
	expected = c.numericLiteralContext(expected)
	// Float adoption precedes unary negation, preserving -0. Integer
	// negation retains its existing signed-minimum path.
	if _, floating := expected.(FloatType); negative && !floating {
		return actual, false
	}
	source, ok := actual.(IntegerType)
	if !ok || source.Literal == nil {
		return actual, false
	}
	expected = normalizeSpecialType(expected)
	if !literalAssignableTo(source, expected) {
		return actual, false
	}
	var adopted Type
	switch target := expected.(type) {
	case IntegerType:
		adopted = IntegerType{
			Suffix:  target.Suffix,
			Literal: source.Literal,
		}
	case FloatType:
		adopted = target
	default:
		return actual, false
	}
	c.infer.set(literal, adopted)
	if negative {
		c.infer.set(expr, adopted)
	}
	return adopted, true
}

// Shorthand outcomes and closed unions can supply one concrete numeric
// carrier. Open interfaces cannot choose a literal's source type. Integer
// alternatives retain priority over a float alternative for integer syntax.
func (c *Checker) numericLiteralContext(expected Type) Type {
	expected = normalizeSpecialType(expected)
	switch expected.(type) {
	case IntegerType, FloatType:
		return expected
	}
	components, known := c.patternCoverageComponents(expected)
	if !known {
		return expected
	}
	var integer, floating Type
	multipleFloats := false
	for _, component := range components {
		switch value := component.(type) {
		case IntegerType:
			if integer != nil {
				return expected
			}
			integer = component
		case FloatType:
			multipleFloats = floating != nil
			floating = component
		case InterfaceType:
			if !sameType(component, c.lookupErrorType()) {
				return expected
			}
		case TypeParameterType:
			return expected
		case AppliedType:
			if value.Base != nil {
				if _, open := normalizeSpecialType(value.Base).(InterfaceType); open {
					return expected
				}
			}
		}
	}
	if integer != nil {
		return integer
	}
	if floating != nil && !multipleFloats {
		return floating
	}
	return expected
}
