package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// placeholderWithInputs types a placeholder argument whose parameter declares
// its inputs but not yet its result (`xs.map(@ + 1)` against `(T) -> U` with
// T known): the placeholders take the declared inputs and the result is
// inferred from the body, which then binds U.
func (g *gen) placeholderWithInputs(arg ast.Expression, inputs []valType) (valType, bool, error) {
	if _, lambda := arg.(*ast.LambdaExpression); lambda || !containsPlaceholder(arg) {
		return valType{}, false, nil
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = funcType(inputs, valType{kind: kindVoid}), true
	owns := g.ownsPlaceholder(arg)
	g.hint, g.hinted = saved, hinted
	if !owns {
		return valType{}, false, nil
	}
	body, err := g.bindNestedPlaceholderArguments(arg, valType{})
	if err != nil {
		return valType{}, true, err
	}
	arity, err := placeholderArity(body)
	if err != nil || arity != len(inputs) {
		return valType{}, false, nil
	}
	params := make([]*ast.FunctionParameter, arity)
	for i, typ := range inputs {
		typeExpr, ok := typeExprOf(typ)
		if !ok {
			return valType{}, false, nil
		}
		params[i] = ast.NewFunctionParameter(ast.NewIdentifier(fmt.Sprintf("ph%d", i+1)), typeExpr)
	}
	lambda := ast.NewLambdaExpression(params, rewritePlaceholder(body), nil, nil, nil, true)
	g.hinted = false
	typ, err := g.inferType(lambda)
	g.hint, g.hinted = saved, hinted
	return typ, true, err
}
