package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) arrayLiteralType(literal *ast.ArrayLiteral) (valType, error) {
	var elem valType
	context := g.hinted && g.hint.kind == kindArray && g.hint.elem != nil
	if context {
		elem = *g.hint.elem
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
