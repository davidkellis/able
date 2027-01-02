package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) arrayLiteralType(literal *ast.ArrayLiteral) (valType, error) {
	var elem valType
	var expectedElement *valType
	if g.hinted {
		if context, found := arrayLiteralContext(g.hint); found {
			expectedElement = context.elem
		}
	} else if compared, ok := g.comparedLiterals[literal]; ok {
		expectedElement = compared.elem
	}
	if expectedElement != nil {
		elem = *expectedElement
	} else {
		if len(literal.Elements) == 0 {
			if g.opensEmptyArray(literal) {
				return g.trackArray(arrayType(dynamicValueType())), nil
			}
			return valType{}, g.untypedArray(literal, g.fail(literal, "an empty array literal needs a type annotation"))
		}
		var elements []valType
		var pending error
		previous, hinted := g.hint, g.hinted
		g.hinted = false
		inferred := make([]ast.Expression, 0, len(literal.Elements))
		for _, expression := range literal.Elements {
			typ, err := g.inferType(expression)
			if err != nil {
				if pending == nil {
					pending = err
				}
				continue
			}
			elements = append(elements, typ)
			inferred = append(inferred, expression)
		}
		g.adoptFloatSiblings(inferred, elements)
		g.hint, g.hinted = previous, hinted
		if len(elements) == 0 {
			return valType{}, pending
		}
		if shared, ok := siblingLiteralType(inferred, elements); ok && pending == nil {
			elem = shared
		} else {
			var err error
			elem, err = g.joinFlowTypes(elements)
			if err != nil {
				return valType{}, err
			}
		}
	}
	for _, expression := range literal.Elements {
		if callable := presentType(elem); callable.kind == kindFunc && expectedElement != nil {
			if err := g.noteExpectedLambda(expression, callable); err != nil {
				return valType{}, err
			}
		}
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = elem, true
		got, err := g.inferType(expression)
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return valType{}, err
		}
		if !g.assignable(got, elem) && !checkedOnArrival(got) && !(expectedElement != nil && g.inDynamicRealm()) {
			return valType{}, g.fail(expression, "array elements must share one type")
		}
	}
	if elem.kind == kindNever {
		return elem, nil
	}
	return g.trackArray(arrayType(elem)), nil
}

// presentType strips `?` and `!`.
func presentType(typ valType) valType {
	for (typ.kind == kindOption || typ.kind == kindResult) && typ.elem != nil {
		typ = *typ.elem
	}
	return typ
}

// checkedOnArrival reports a dynamic value, alone or in `?` or `!`, whose
// type is only known when it is coerced.
func checkedOnArrival(typ valType) bool {
	if (typ.kind == kindOption || typ.kind == kindResult) && typ.elem != nil {
		typ = *typ.elem
	}
	return typ.kind == kindDyn || typ.kind == kindFieldValue
}

// An unambiguous array alternative supplies a context for a nested
// literal. Multiple array alternatives leave ordinary inference in charge.
func arrayLiteralContext(want valType) (valType, bool) {
	if want.kind == kindArray {
		return want, want.elem != nil
	}
	if element, ok := iterableElementContext(want); ok && want.kind == kindInterface && element.kind != kindDyn && element.kind != kindNever {
		// `Iterable i64` relates to Array T through `impl Iterable T for
		// Array T`: the elements expect i64 (spec 7.1.4, 6.1.1).
		return arrayType(element), true
	}
	switch want.kind {
	case kindOption, kindResult, kindUnion:
	default:
		return valType{}, false
	}
	var found valType
	for _, variant := range patternAlternatives(want) {
		if variant.kind != kindArray || variant.elem == nil {
			continue
		}
		if found.kind == kindArray {
			return valType{}, false
		}
		found = variant
	}
	return found, found.kind == kindArray
}

// iterableElementContext reads the element type of an expected `Iterable T`
// (or an interface extending it) for an array literal argument.
func iterableElementContext(want valType) (valType, bool) {
	iface, err := interfaceValueLayout(want, allStructs, nil)
	if err != nil || iface == nil {
		return valType{}, false
	}
	args := interfaceArgsNamed(iface, "Iterable")
	if len(args) != 1 || args[0].kind == kindVoid {
		return valType{}, false
	}
	return args[0], true
}

func (g *gen) emitArrayLiteral(expr *ast.ArrayLiteral) (valType, error) {
	array, err := g.arrayLiteralType(expr)
	if err != nil {
		return valType{}, err
	}
	if array.kind == kindNever {
		return g.emitExpr(expr.Elements[0])
	}
	elem := *array.elem
	g.a.newObject(array.class)
	g.a.dup()
	g.a.iconst(len(expr.Elements))
	g.a.invoke(0xb7, array.class, "<init>", "(I)V", true)
	if chunked, err := g.emitChunkedArrayLiteral(expr, array); chunked || err != nil {
		return array, err
	}
	for i, element := range expr.Elements {
		g.a.dup()
		g.a.lconst(int64(i))
		got, err := g.emitExpected(element, elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, elem, element); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, array.class, "set", "(J"+elem.descriptor()+")V", true)
	}
	return array, nil
}
