package typechecker

import "able/interpreter-go/pkg/ast"

// adoptNumericLiteralContext resolves an unsuffixed integer literal against a
// concrete numeric expectation. The literal remains distinguishable from an
// explicitly suffixed source, but its inference fact carries the runtime and
// compiler carrier selected by the valid context.
func (c *Checker) adoptNumericLiteralContext(expr ast.Expression, actual Type, expected Type) (Type, bool) {
	if array, isArray := expr.(*ast.ArrayLiteral); isArray && array != nil {
		return c.adoptArrayLiteralContext(array, actual, expected)
	}
	if adopted, ok := c.adoptUntypedExpected(expr, expected); ok {
		return adopted, true
	}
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

// adoptArrayLiteralContext lets the untyped numeric elements of an array
// literal adopt the expected element type (`take([1, 2])` with
// `take(xs: Array i64)`). It applies only when every element either adopts it
// or already has a type assignable to it.
func (c *Checker) adoptArrayLiteralContext(array *ast.ArrayLiteral, actual Type, expected Type) (Type, bool) {
	want, ok := literalElementContext(expected)
	if !ok || want == nil || c.typeUndetermined(want) || len(array.Elements) == 0 || !c.literalCanAdopt(array, expected, true) {
		return actual, false
	}
	for _, element := range array.Elements {
		current, _ := c.infer.get(element)
		c.adoptNumericLiteralContext(element, current, want)
	}
	result := ArrayType{Element: want}
	c.infer.set(array, result)
	return result, true
}

// literalCanAdopt reports whether expr, already checked, can take the type
// want: an unsuffixed integer literal that fits, an array literal whose
// elements can, or (when elementLevel) any expression already assignable.
func (c *Checker) literalCanAdopt(expr ast.Expression, want Type, elementLevel bool) bool {
	if array, ok := expr.(*ast.ArrayLiteral); ok && array != nil {
		inner, ok := literalElementContext(want)
		if !ok || inner == nil || c.typeUndetermined(inner) {
			return false
		}
		for _, element := range array.Elements {
			if element == nil || !c.literalCanAdopt(element, inner, true) {
				return false
			}
		}
		return true
	}
	if _, single := expr.(*ast.IntegerLiteral); !single && untypedNumericExpression(expr) {
		if target, ok := primitiveNumericTarget(c.numericLiteralContext(want)); ok {
			if _, msg := untypedLiteralFit(expr, target); msg == "" {
				return true
			}
		}
	}
	current, known := c.infer.get(expr)
	if !known || current == nil {
		return false
	}
	literal, ok := expr.(*ast.IntegerLiteral)
	negative := false
	if unary, negated := expr.(*ast.UnaryExpression); negated && unary.Operator == ast.UnaryOperatorNegate {
		literal, ok = unary.Operand.(*ast.IntegerLiteral)
		negative = true
	}
	if ok && literal != nil && literal.IntegerType == nil {
		target := normalizeSpecialType(c.numericLiteralContext(want))
		_, floating := target.(FloatType)
		source, isInt := current.(IntegerType)
		if isInt && source.Literal != nil && (!negative || floating) && literalAssignableTo(source, target) {
			switch target.(type) {
			case IntegerType, FloatType:
				return true
			}
		}
	}
	return elementLevel && typeAssignable(current, want)
}
