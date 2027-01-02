package graal

import "able/interpreter-go/pkg/ast"

// A contextual return annotation is a contract, not evidence that the body
// satisfies it. Check the body before an overload can win specificity.
func (g *gen) callableLambdaBodyMatches(lambda *ast.LambdaExpression, typ valType) bool {
	matches, err := g.lambdaBodyMatches(lambda, typ)
	return matches && err == nil
}

// lambdaBodyMatches also returns the error that kept the body from being typed.
func (g *gen) lambdaBodyMatches(lambda *ast.LambdaExpression, typ valType) (bool, error) {
	if len(lambda.GenericParams) != 0 || typ.kind != kindFunc {
		return true, nil
	}
	actual, err := g.lambdaBodyResult(lambda, typ)
	if err != nil {
		return false, err
	}
	ret := functionShape(typ).ret
	if ret.kind == kindVoid || actual.kind == kindNever {
		return true, nil
	}
	if actual.kind == kindFieldValue || ret.kind == kindFieldValue {
		return true, nil // The ordinary return boundary checks open semantic values.
	}
	return g.assignable(actual, ret) && argumentDictionariesMatch(actual, ret, g.structs), nil
}

// lambdaBodyResult is the type of the value the lambda's body has when its
// parameters are those of the function type.
func (g *gen) lambdaBodyResult(lambda *ast.LambdaExpression, typ valType) (valType, error) {
	if contextual := g.contextualLambdas[lambda]; contextual != nil {
		lambda = contextual
	}
	block := lambdaBlock(lambda)
	if block == nil {
		return valType{}, g.fail(lambda, "lambda has no body")
	}
	shape := functionShape(typ)
	definition := &ast.FunctionDefinition{ID: ast.ID("lambda argument"), Params: lambda.Params,
		ReturnType: lambda.ReturnType, Body: block}
	function := &fnSig{name: "lambda argument", fn: definition, params: shape.params, ret: shape.ret,
		self: g.fn.self, subst: g.subst, home: g.fn.home, defaultIface: g.fn.defaultIface, defaultOwner: g.fn.defaultOwner,
		dynImports: g.capturedDynImports(), lexicalReturns: g.localReturnContext()}
	for _, name := range lambdaFree(lambda) {
		if bound, found := g.lookupBinding(name); found {
			function.captureNames = append(function.captureNames, name)
			function.captureTypes = append(function.captureTypes, bound.typ)
		}
	}
	return g.reusedLambdaBody(lambda, function, func() (valType, error) {
		context := g.inferenceContext(function)
		context.localVersions = &localVersionState{}
		context.hint, context.hinted = shape.ret, shape.ret.kind != kindVoid
		if err := context.prescan(definition); err != nil {
			return valType{}, err
		}
		return context.bodyReturn(block)
	})
}
