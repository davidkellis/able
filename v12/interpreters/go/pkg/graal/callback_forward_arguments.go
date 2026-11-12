package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) callbackForwardArgument(target *fnSig, argument ast.Expression, index int, bound map[string]valType) (valType, bool, bool) {
	argument = inferenceArguments([]ast.Expression{argument})[0]
	lambda, isLambda := argument.(*ast.LambdaExpression)
	var typ valType
	var err error
	if isLambda && hasUntypedParameters(lambda.Params) && !g.callbackForwardParameterKnown(target, index, bound) {
		inputs, found := g.formalCallbackInputs(target, index, bound)
		if !found {
			return valType{}, false, true
		}
		// A partial contract is safe here. Starting another body-usage probe
		// could reset the active recursion guard on mutually forwarded callbacks.
		typ, err = g.callbackWithInputTypes(argument, inputs, "callback")
	} else {
		typ, err = g.inferGenericArgument(target, argument, index, bound)
	}
	if err != nil {
		return valType{}, false, true
	}
	if isLambda && lambda.ReturnType == nil && !g.callableLambdaBodyMatches(lambda, typ) {
		return valType{}, true, false
	}
	return typ, true, true
}

func (g *gen) callbackForwardParameterKnown(target *fnSig, index int, bound map[string]valType) bool {
	defer enterFunctionTypes(target)()
	context := g.inferenceContext(target)
	_, err := resolveTypeEnv(paramTypeExpr(target.fn.Params[index]), context.structs, context.ifaces, bound)
	return err == nil
}
