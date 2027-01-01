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
	if !ok {
		element, ok = soleArrayMember(expected)
	}
	if !ok || element == nil || c.typeUndetermined(element) {
		return c.checkArrayLiteral(env, expr)
	}
	return c.checkArrayLiteralWithElement(env, expr, element)
}

// literalElementContext is the element type that expected gives an array
// literal: that of an array type, or of a union's only array member.
func literalElementContext(expected Type) (Type, bool) {
	if element, ok := arrayElementType(expected); ok {
		return element, true
	}
	return soleArrayMember(expected)
}

// expectedMembers are the members of an expected union, option or result,
// including those of a union that is a member.
func expectedMembers(expected Type) []Type {
	expected = expandAliasForUnion(expected)
	members, ok := unionInferenceMembers(expected)
	if !ok {
		if members = unionVariantsFromType(expected); len(members) < 2 {
			return nil
		}
	}
	var flat []Type
	for _, member := range members {
		if nested := expectedMembers(member); nested != nil {
			flat = append(flat, nested...)
		} else {
			flat = append(flat, member)
		}
	}
	return flat
}

// soleArrayMember is the element type of the one array type among a union's
// members: `Json = nil | String | Array Json` types `[nil, "a"]`.
func soleArrayMember(expected Type) (Type, bool) {
	var found Type
	for _, member := range expectedMembers(expected) {
		if element, ok := arrayElementType(member); ok {
			if found != nil {
				return nil, false
			}
			found = element
		}
	}
	return found, found != nil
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
		elemType = c.calledArgument(elemType, expectedElement)
		if allFit && (c.rejectsParameterValue(elemType, expectedElement, nil) || !typeAssignable(elemType, expectedElement) &&
			!c.typeAssignableToExpectedInterfaceMember(elemType, expectedElement) && !c.functionConverts(elemType, expectedElement)) {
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
		c.noteOpenExpression(env, element)
		diags = append(diags, elemDiags...)
		elements = append(elements, element)
		types = append(types, elemType)
	}
	diags = append(diags, c.adoptFunctionSiblings(env, elements, types)...)
	types, adoptDiags := c.adoptUntypedSiblings(elements, types)
	diags = append(diags, adoptDiags...)
	diags = append(diags, c.decideOverloadedSiblings(elements, types)...)
	var elementType Type = UnknownType{}
	for _, elemType := range c.withoutOpenDuplicates(types) {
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
	if len(expr.Elements) == 0 {
		c.noteOpenValue(expr, arrayType)
	}
	return diags, arrayType
}

// upcastArrayLiteral is the type of a checked array literal where `Array (P C)`
// is declared with C still open: when the elements' implementations of P agree
// on C, they are upcast to `P C`. Otherwise it is actual.
func (c *Checker) upcastArrayLiteral(expr ast.Expression, actual, declared Type) Type {
	literal, ok := expr.(*ast.ArrayLiteral)
	if !ok || len(literal.Elements) == 0 || declared == nil {
		return actual
	}
	element, ok := arrayElementType(declared)
	if !ok || !typeHasTypeParameter(element) {
		return actual
	}
	if _, _, ok := interfaceApplication(element); !ok {
		return actual
	}
	subst := make(map[string]Type)
	for i, item := range literal.Elements {
		typ, known := c.infer.get(item)
		if !known || isUnknownType(typ) || len(c.inferTypeArguments(element, typ, subst, item, i)) != 0 {
			return actual
		}
	}
	for _, name := range typeParameterNames(element) {
		if subst[name] == nil {
			return actual
		}
	}
	element = substituteType(element, subst)
	for _, item := range literal.Elements {
		typ, _ := c.infer.get(item)
		if !typeAssignable(typ, element) && !c.typeAssignableToExpectedInterfaceMember(typ, element) {
			return actual
		}
	}
	upcast := ArrayType{Element: element}
	c.infer.set(literal, upcast)
	return upcast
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
