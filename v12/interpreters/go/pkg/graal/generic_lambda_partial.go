package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) partialGenericLambda(call *ast.FunctionCall, declaration *genericLambdaPlan) (*partialPlan, error) {
	if declaration == nil {
		return nil, g.fail(call, "missing generic closure declaration")
	}
	if len(call.Arguments) >= len(declaration.template.fn.Params) {
		return nil, nil
	}
	sig, err := g.genericLambdaCallShape(call, declaration)
	if err != nil {
		return nil, err
	}
	if len(completeCallArguments(sig.params, call.Arguments)) == len(sig.params) {
		return nil, nil
	}
	function := funcType(sig.params, sig.ret)
	plan := &partialPlan{params: sig.params[len(call.Arguments):], ret: sig.ret, function: function,
		captures: []partialCapture{{expr: call.Callee, typ: function, generic: sig}}}
	plan.captureArguments(sig.params, call.Arguments)
	return plan.finish(), nil
}
