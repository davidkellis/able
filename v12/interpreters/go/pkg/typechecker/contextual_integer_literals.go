package typechecker

import "able/interpreter-go/pkg/ast"

// adoptNumericLiteralContext resolves an unsuffixed integer literal against a
// concrete numeric expectation. The literal remains distinguishable from an
// explicitly suffixed source, but its inference fact carries the runtime and
// compiler carrier selected by the valid context.
func (c *Checker) adoptNumericLiteralContext(expr ast.Expression, actual Type, expected Type) (Type, bool) {
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		return c.adoptArrayLiteralContext(literal, actual, expected)
	case *ast.MapLiteral:
		return c.adoptMapLiteralContext(literal, actual, expected)
	}
	if c.openCallScopes[expr] != nil {
		return c.adoptCallContext(expr, actual, expected)
	}
	if ranged := literalRange(expr); ranged != nil {
		return c.adoptRangeLiteralContext(expr, ranged, actual, expected)
	}
	if pair, ok := expr.(*ast.BinaryExpression); ok && pair.Operator == "/%" {
		return c.adoptDivModContext(pair, actual, expected)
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

// adoptMapLiteralContext does the same for the keys and values of a map literal.
func (c *Checker) adoptMapLiteralContext(literal *ast.MapLiteral, actual Type, expected Type) (Type, bool) {
	key, value, ok := mapLiteralArguments(expected)
	if !ok || !openCollection(literal) || !c.literalCanAdopt(literal, expected, true) {
		return actual, false
	}
	keys, values, _ := MapLiteralParts(literal)
	for i := range keys {
		current, _ := c.infer.get(keys[i])
		c.adoptNumericLiteralContext(keys[i], current, key)
		current, _ = c.infer.get(values[i])
		c.adoptNumericLiteralContext(values[i], current, value)
	}
	result := c.hashMapType(key, value)
	c.infer.set(literal, result)
	return result, true
}

// literalRange returns the range that expr denotes if both of its bounds are
// literal-only expressions, else nil.
func literalRange(expr ast.Expression) *ast.RangeExpression {
	ranged, _ := expr.(*ast.RangeExpression)
	if call, ok := expr.(*ast.FunctionCall); ok {
		ranged = ast.RangeCall(call)
	}
	if ranged == nil || !untypedNumericExpression(ranged.Start) || !untypedNumericExpression(ranged.End) {
		return nil
	}
	return ranged
}

// rangeLiteralElement is the integer type T that an expected `Range T`, also
// as the only range among the members of an option, result or union, gives a
// range of literals whose bounds fit it.
func rangeLiteralElement(expr *ast.RangeExpression, expected Type) (Type, bool) {
	members := expectedMembers(expected)
	if members == nil {
		members = []Type{expandAliasForUnion(expected)}
	}
	var found Type
	for _, member := range members {
		ranged, ok := normalizeSpecialType(member).(RangeType)
		if !ok {
			continue
		}
		target, ok := primitiveNumericTarget(ranged.Element)
		if !ok || found != nil || !isIntegerType(target) {
			return nil, false
		}
		found = target
	}
	if found == nil {
		return nil, false
	}
	for _, bound := range []ast.Expression{expr.Start, expr.End} {
		if _, msg := untypedLiteralFit(bound, found); msg != "" {
			return nil, false
		}
	}
	return found, true
}

// adoptRangeLiteralContext lets `1..3` be the `Range i64` that is expected, as
// `[1, 3]` is an expected `Array i64`.
func (c *Checker) adoptRangeLiteralContext(expr ast.Expression, ranged *ast.RangeExpression, actual, expected Type) (Type, bool) {
	element, ok := rangeLiteralElement(ranged, expected)
	if !ok {
		return actual, false
	}
	start := c.adoptUntypedNumeric(ranged.Start, element)
	end := c.adoptUntypedNumeric(ranged.End, element)
	c.recordRangeProtocolImplementation(expr, start, end, element)
	result := RangeType{Element: element, Bounds: []Type{start, end}}
	c.infer.set(expr, result)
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
	if literal, ok := expr.(*ast.MapLiteral); ok && openCollection(literal) {
		key, value, ok := mapLiteralArguments(want)
		if !ok || c.typeUndetermined(key) || c.typeUndetermined(value) {
			return false
		}
		keys, values, _ := MapLiteralParts(literal)
		for i := range keys {
			if !c.literalCanAdopt(keys[i], key, true) || !c.literalCanAdopt(values[i], value, true) {
				return false
			}
		}
		return true
	}
	_, single := expr.(*ast.IntegerLiteral)
	if typ, _ := c.infer.get(expr); single {
		if _, adopted := typ.(FloatType); adopted {
			single = false // as the 2 in `[1.5, 2]`
		}
	}
	if !single && untypedNumericExpression(expr) {
		target, ok := primitiveNumericTarget(c.numericLiteralContext(want))
		if _, integer := target.(IntegerType); ok && !(integer && UntypedFloatExpression(expr)) {
			if _, msg := untypedLiteralFit(expr, target); msg == "" {
				return true
			}
		}
	}
	if ranged := literalRange(expr); ranged != nil {
		if _, ok := rangeLiteralElement(ranged, want); ok {
			return true
		}
	}
	current, known := c.infer.get(expr)
	if !known || current == nil {
		return false
	}
	if c.openCallScopes[expr] != nil && c.openCallAdopts(expr, want) {
		return true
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
	return elementLevel && typeAssignable(current, want) && !c.rejectsParameterValue(current, want, nil)
}
