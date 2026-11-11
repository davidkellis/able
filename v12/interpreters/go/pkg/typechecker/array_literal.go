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
		if allFit && !typeAssignable(elemType, expectedElement) {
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
