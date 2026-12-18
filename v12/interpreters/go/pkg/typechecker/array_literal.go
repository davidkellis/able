package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkArrayLiteral(env *Environment, expr *ast.ArrayLiteral) ([]Diagnostic, Type) {
	return c.checkArrayLiteralWithElement(env, expr, nil)
}

// checkArrayLiteralWithExpectedType checks elements against the expected
// array's element type, so untyped literals adopt it (`take([1, 2])` with
// `take(xs: Array i64)` builds an `Array i64`). An undetermined expected
// element leaves the literal to infer its own element type.
func (c *Checker) checkArrayLiteralWithExpectedType(env *Environment, expr *ast.ArrayLiteral, expected Type) ([]Diagnostic, Type) {
	element, ok := arrayElementType(expected)
	if !ok {
		element, ok = c.arrayElementThroughExpectedInterface(expected)
	}
	if !ok || element == nil || c.typeUndetermined(element) {
		return c.checkArrayLiteral(env, expr)
	}
	return c.checkArrayLiteralWithElement(env, expr, element)
}

func (c *Checker) checkArrayLiteralWithElement(env *Environment, expr *ast.ArrayLiteral, expectedElement Type) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	var (
		diags       []Diagnostic
		elementType Type = UnknownType{}
	)
	allFit := expectedElement != nil
	if expectedElement == nil {
		return c.checkArrayLiteralSiblings(env, expr)
	}

	for _, element := range expr.Elements {
		if element == nil {
			continue
		}
		var elemDiags []Diagnostic
		var elemType Type
		if expectedElement != nil {
			elemDiags, elemType = c.checkExpressionWithExpectedType(env, element, expectedElement)
		} else {
			elemDiags, elemType = c.checkExpression(env, element)
		}
		diags = append(diags, elemDiags...)

		if elemType == nil || isUnknownType(elemType) {
			continue
		}
		if allFit && !typeAssignable(elemType, expectedElement) &&
			!c.typeAssignableToExpectedInterfaceMember(elemType, expectedElement) {
			allFit = false
		}
		if isUnknownType(elementType) {
			elementType = elemType
			continue
		}
		elementType = mergeTypesAllowUnion(elementType, elemType)
	}
	if allFit {
		elementType = expectedElement
	}

	arrayType := ArrayType{Element: elementType}
	c.infer.set(expr, arrayType)
	return diags, arrayType
}

// checkArrayLiteralSiblings checks an array literal without an expected
// element type. Untyped literal elements adopt the type shared by the typed
// elements (spec 6.1.1, siblings): `[b, 0]` with `b: u8` is `Array u8`.
func (c *Checker) checkArrayLiteralSiblings(env *Environment, expr *ast.ArrayLiteral) ([]Diagnostic, Type) {
	var diags []Diagnostic
	elements := make([]ast.Expression, 0, len(expr.Elements))
	types := make([]Type, 0, len(expr.Elements))
	for _, element := range expr.Elements {
		if element == nil {
			continue
		}
		elemDiags, elemType := c.checkExpression(env, element)
		diags = append(diags, elemDiags...)
		elements = append(elements, element)
		types = append(types, elemType)
	}
	types, adoptDiags := c.adoptUntypedSiblings(elements, types)
	diags = append(diags, adoptDiags...)
	var elementType Type = UnknownType{}
	for _, elemType := range types {
		if elemType == nil || isUnknownType(elemType) {
			continue
		}
		if isUnknownType(elementType) {
			elementType = elemType
			continue
		}
		elementType = mergeTypesAllowUnion(elementType, elemType)
	}
	arrayType := ArrayType{Element: elementType}
	c.infer.set(expr, arrayType)
	return diags, arrayType
}

// arrayElementThroughExpectedInterface gives the element type an expected
// interface application implies for an array literal (§7.1.4, expected
// interface types): `Iterable i64` relates to `Array T` through
// `impl Iterable T for Array T`, so the elements expect i64 and untyped
// literals adopt it (§6.1.1).
func (c *Checker) arrayElementThroughExpectedInterface(expected Type) (Type, bool) {
	if _, _, ok := interfaceApplication(expected); !ok {
		return nil, false
	}
	const elementParam = "__array_literal_element"
	subst := make(map[string]Type)
	if !c.inferThroughExpectedInterface(ArrayType{Element: TypeParameterType{ParameterName: elementParam}}, expected, subst) {
		return nil, false
	}
	element, ok := subst[elementParam]
	if !ok || element == nil || isUnknownType(element) || isTypeParameter(element) {
		return nil, false
	}
	return element, true
}
