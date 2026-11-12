package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) callbackWithInputTypes(callback ast.Expression, params []valType, description string) (valType, error) {
	if err := g.noteCallbackInputTypes(callback, params, description); err != nil {
		return valType{}, err
	}
	typ, err := g.inferType(callback)
	if err != nil {
		return valType{}, err
	}
	if typ.kind != kindFunc || typ.elem == nil {
		return valType{}, g.fail(callback, "%s needs a concrete callable signature", description)
	}
	if !sameParameterTypes(functionShape(typ).params, params) {
		return valType{}, g.fail(callback, "%s does not match its parameter contract", description)
	}
	return typ, nil
}

func (g *gen) noteCallbackInputTypes(callback ast.Expression, params []valType, description string) error {
	if lambda, ok := callback.(*ast.LambdaExpression); ok && len(lambda.GenericParams) == 0 {
		if len(lambda.Params) != len(params) {
			return g.fail(lambda, "%s expects %d parameters", description, len(params))
		}
		// Supply parameter context while retaining ordinary inferred results.
		// A complete callable context would also impose a return type here.
		copy := *lambda
		copy.Params = make([]*ast.FunctionParameter, len(lambda.Params))
		for index, parameter := range lambda.Params {
			if parameter == nil {
				return g.fail(lambda, "%s parameter is missing", description)
			}
			p := *parameter
			if paramTypeExpr(parameter) == nil {
				var ok bool
				p.ParamType, ok = typeExprOf(params[index])
				if !ok {
					return g.fail(parameter, "%s parameter cannot be inferred", description)
				}
			}
			copy.Params[index] = &p
		}
		if g.contextualLambdas == nil {
			g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
		}
		g.contextualLambdas[lambda] = &copy
	}
	return nil
}
