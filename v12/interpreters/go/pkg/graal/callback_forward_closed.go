package graal

import "able/interpreter-go/pkg/ast"

// Closed slots retain their full contract; only the callback argument is left
// out of this preliminary viability check. The normal matcher checks it later.
func (g *gen) closedForwardInputs(params []valType, call *ast.FunctionCall, index int) ([]valType, bool, bool) {
	args := completeCallArguments(params, call.Arguments)
	if len(call.TypeArguments) != 0 || len(args) > len(params) || index >= len(args) {
		return nil, false, false
	}
	for i, argument := range inferenceArguments(args) {
		if i == index {
			continue
		}
		hint, hinted := g.hint, g.hinted
		g.hint, g.hinted = params[i], true
		typ, err := g.inferHandleType(argument)
		g.hint, g.hinted = hint, hinted
		if err != nil || typ.kind == kindNever {
			continue
		}
		if typ.kind == kindFuture && params[i].kind != kindFuture {
			typ = typ.futureResult()
		}
		if lambda, ok := argument.(*ast.LambdaExpression); ok && !g.callableLambdaBodyMatches(lambda, typ) {
			return nil, false, false
		}
		if !g.assignable(typ, params[i]) || !argumentDictionariesMatch(typ, params[i], g.structs) {
			return nil, false, false
		}
	}
	inputs, known := callbackValueInputs(params[index])
	return inputs, true, known
}

func (c *callbackInputConstraints) forwarded(inputs []valType, viable, known bool) bool {
	if !viable {
		return true
	}
	if !known {
		return false
	}
	c.add(inputs)
	return !c.conflict
}
