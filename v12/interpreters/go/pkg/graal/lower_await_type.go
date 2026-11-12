package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) awaitResultType(expr *ast.AwaitExpression) (valType, error) {
	if _, typ, found, err := g.sourceAwaitArms(expr); found || err != nil {
		return typ, err
	}
	list, ok := expr.Expression.(*ast.ArrayLiteral)
	if !ok || len(list.Elements) == 0 {
		return valType{}, g.fail(expr, "await needs a non-empty arm list")
	}
	var result valType
	for i, element := range list.Elements {
		spec, err := g.awaitArm(element)
		if err != nil {
			return valType{}, err
		}
		var typ valType
		if spec.kind == 0 {
			handle, err := g.inferHandleType(spec.carrier)
			if err != nil {
				return valType{}, err
			}
			if handle.kind != kindFuture {
				return valType{}, g.fail(element, "await arm does not implement the supported await protocol")
			}
			typ = handle.futureResult()
		} else {
			callback, err := g.awaitCallbackType(spec)
			if err != nil {
				return valType{}, err
			}
			typ = valueType(functionShape(callback).ret)
		}
		if i == 0 {
			result = typ
		} else if !result.same(typ) {
			return valType{}, g.fail(element, "heterogeneous await result types are not lowered yet")
		}
	}
	return result, nil
}
