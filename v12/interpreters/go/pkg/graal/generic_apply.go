package graal

import "able/interpreter-go/pkg/ast"

// Generic Apply shares ordinary method inference. For a partial call, the
// existing partial matcher supplies the missing parameter types, not values.
func (g *gen) prepareGenericApply(value valType, templates []ifaceMethod, call *ast.FunctionCall) (map[string]bool, error) {
	if len(templates) == 0 {
		return nil, nil
	}
	selected := map[string]bool{}
	var failure error
	for _, method := range templates {
		prepared, err := g.prepareGenericMethods([]ifaceMethod{method}, value, call.Arguments, call.TypeArguments)
		if err != nil && len(call.Arguments) < len(method.sig.Params)-1 {
			params, partialErr := g.partialFunctionParameters(genericApplyTemplate(value, method), call.Arguments, call.TypeArguments)
			if partialErr == nil {
				err = g.withPartialArguments(params, call.Arguments, func(full []ast.Expression) error {
					var prepareErr error
					prepared, prepareErr = g.prepareGenericMethods([]ifaceMethod{method}, value, full, call.TypeArguments)
					return prepareErr
				})
			}
		}
		if err != nil {
			failure = err
			continue
		}
		for key := range prepared {
			selected[key] = true
		}
	}
	if len(selected) == 0 {
		return selected, failure
	}
	return selected, nil
}

func genericApplyTemplate(value valType, method ifaceMethod) *fnSig {
	definition := &ast.FunctionDefinition{ID: method.sig.Name, Params: method.sig.Params[1:],
		ReturnType: method.sig.ReturnType, GenericParams: method.sig.GenericParams}
	template := method.boundsTemplate()
	template.name, template.fn, template.generic, template.home = method.name, definition, true, method.owner.home
	template.subst = copyEnv(method.ifaceSubst)
	template.self = value
	template.subst["Self"] = value
	return template
}
