package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) arrayLiteralType(literal *ast.ArrayLiteral) (valType, error) {
	var elem valType
	var expectedElement *valType
	if g.hinted {
		if context, found := arrayLiteralContext(g.hint); found {
			expectedElement = context.elem
		}
	}
	if expectedElement != nil {
		elem = *expectedElement
	} else {
		if len(literal.Elements) == 0 {
			return valType{}, g.fail(literal, "an empty array literal needs a type annotation")
		}
		var elements []valType
		var pending error
		previous, hinted := g.hint, g.hinted
		g.hinted = false
		inferred := make([]ast.Expression, 0, len(literal.Elements))
		for _, expression := range literal.Elements {
			typ, err := g.inferHandleType(expression)
			if err != nil {
				if pending == nil {
					pending = err
				}
				continue
			}
			elements = append(elements, typ)
			inferred = append(inferred, expression)
		}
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
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = elem, true
		raw := g.rawFuture
		g.rawFuture = elem.kind == kindFuture
		got, err := g.inferType(expression)
		g.rawFuture = raw
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return valType{}, err
		}
		if !g.assignable(got, elem) {
			return valType{}, g.fail(expression, "array elements must share one type")
		}
	}
	if elem.kind == kindNever {
		return elem, nil
	}
	return g.trackArray(arrayType(elem)), nil
}

// An unambiguous array alternative supplies a context for a nested
// literal. Multiple array alternatives leave ordinary inference in charge.
func arrayLiteralContext(want valType) (valType, bool) {
	if want.kind == kindArray {
		return want, want.elem != nil
	}
	if element, ok := iterableContextElement(want); ok {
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

// iterableContextElement is the element type an expected `Iterable E` gives
// an array literal, as implementedInterfaceArguments relates arrays to
// Iterable.
func iterableContextElement(want valType) (valType, bool) {
	if want.kind != kindInterface {
		return valType{}, false
	}
	iface, err := interfaceValueLayout(want, allStructs, nil)
	if err != nil || iface == nil || iface.name != "Iterable" || len(iface.args) != 1 {
		return valType{}, false
	}
	element := iface.args[0]
	if element.kind == kindVoid || element.kind == kindDyn || element.kind == kindNever {
		return valType{}, false
	}
	return element, true
}
