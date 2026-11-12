package graal

import "able/interpreter-go/pkg/ast"

// A contextual return annotation is a contract, not evidence that the body
// satisfies it. Check the body before an overload can win specificity.
func (g *gen) callableLambdaBodyMatches(lambda *ast.LambdaExpression, typ valType) bool {
	if len(lambda.GenericParams) != 0 || typ.kind != kindFunc {
		return true
	}
	if contextual := g.contextualLambdas[lambda]; contextual != nil {
		lambda = contextual
	}
	block := lambdaBlock(lambda)
	if block == nil {
		return false
	}
	shape := functionShape(typ)
	definition := &ast.FunctionDefinition{ID: ast.ID("lambda argument"), Params: lambda.Params,
		ReturnType: lambda.ReturnType, Body: block}
	function := &fnSig{name: "lambda argument", fn: definition, params: shape.params, ret: shape.ret,
		self: g.fn.self, subst: g.subst, home: g.fn.home, defaultIface: g.fn.defaultIface,
		dynImports: g.capturedDynImports(), lexicalReturns: g.localReturnContext()}
	for _, name := range lambdaFree(lambda) {
		if bound, found := g.lookupBinding(name); found {
			function.captureNames = append(function.captureNames, name)
			function.captureTypes = append(function.captureTypes, bound.typ)
		}
	}
	context := g.inferenceContext(function)
	context.localVersions = &localVersionState{}
	context.hint, context.hinted = shape.ret, shape.ret.kind != kindVoid
	if err := context.prescan(definition); err != nil {
		return false
	}
	actual, err := context.bodyReturn(block)
	if err != nil {
		return false
	}
	if shape.ret.kind == kindVoid || actual.kind == kindNever {
		return true
	}
	if actual.kind == kindFieldValue || shape.ret.kind == kindFieldValue {
		return true // The ordinary return boundary checks open semantic values.
	}
	if actual.kind == kindFuture && shape.ret.kind != kindFuture {
		actual = actual.futureResult()
	}
	return context.assignable(actual, shape.ret) && argumentDictionariesMatch(actual, shape.ret, context.structs)
}
