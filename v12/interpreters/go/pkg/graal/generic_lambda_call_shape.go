package graal

import "able/interpreter-go/pkg/ast"

// Use ordinary call inference for complete calls and complete the missing
// argument types for partials without evaluating any source expression.
func (g *gen) genericLambdaCallShape(call *ast.FunctionCall, declaration *genericLambdaPlan) (*fnSig, error) {
	if declaration == nil {
		return nil, g.fail(call, "missing generic closure declaration")
	}
	completed := completeFunctionCall(declaration.template, call, g.structs, g.ifaces)
	if len(completed.Arguments) >= len(declaration.template.fn.Params) {
		_, sig, _, err := g.genericLambdaCall(completed)
		return sig, err
	}
	template := *declaration.template
	template.subst = declaration.ambient
	params, err := g.partialFunctionParameters(&template, call.Arguments, call.TypeArguments)
	if err != nil {
		return nil, err
	}
	var sig *fnSig
	err = g.withPartialArguments(params, call.Arguments, func(args []ast.Expression) error {
		full := *call
		full.Arguments = args
		var err error
		_, sig, _, err = g.genericLambdaCall(&full)
		return err
	})
	return sig, err
}

// A monomorphic signature need not mention every source type argument.
// Keep those bindings on a private binder view, preserving the callable value.
func genericLambdaCallView(value valType, sig *fnSig) valType {
	if (value.kind == kindOption || value.kind == kindResult) && value.elem != nil {
		inner := genericLambdaCallView(*value.elem, sig)
		value.elem = &inner
	} else if value.kind == kindPolyFunc {
		if declaration := genericLambdaPlanForType(value); declaration != nil {
			view := *declaration
			view.ambient = mergeSubst(declaration.ambient, sig.subst)
			value.polySource = &view
		}
	}
	return value
}
