package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) finiteCallableTarget(expr ast.Expression, family string) *genericLambdaPlan {
	id, ok := expr.(*ast.Identifier)
	if !ok {
		return nil
	}
	if _, local := g.lookupBinding(id.Name); local {
		return nil
	}
	if _, dynamic := g.dynFunctionBinding(expr); dynamic {
		return nil
	}
	leave := g.withoutValueContext()
	defer leave()
	typ, err := g.inferHandleType(expr)
	if err != nil || typ.kind != kindPolyFunc || typ.class != family {
		return nil
	}
	plan := genericLambdaPlanForType(typ)
	if plan == nil || len(plan.captures) != 0 || len(plan.template.captureTypes) != 0 {
		return nil
	}
	return plan
}

func (g *gen) prepareFiniteCallable(name string, value *finiteCallableValue, state *finiteCallableState) bool {
	indices := map[*genericLambdaPlan]int{}
	var writes []finiteCallableWrite
	for _, assignment := range value.writes {
		plan := g.finiteCallableTarget(assignment.Right, value.typ.class)
		if plan == nil {
			return false
		}
		index, known := indices[plan]
		if !known {
			index = len(value.targets)
			indices[plan] = index
			value.targets = append(value.targets, plan)
			value.refs = append(value.refs, assignment.Right)
		}
		writes = append(writes, finiteCallableWrite{value, index})
	}
	if len(value.targets) == 0 {
		return false
	}
	var calls []*finiteCallableCall
	for _, call := range value.calls {
		planned := &finiteCallableCall{value: value}
		for _, target := range value.targets {
			overlay := make(map[string]binding, len(g.overlay)+1)
			for key, existing := range g.overlay {
				overlay[key] = existing
			}
			bound, _ := g.lookupBinding(name)
			bound.typ = target.typ
			overlay[name] = bound
			previous := g.overlay
			g.overlay = overlay
			_, sig, found, err := g.genericLambdaCall(call)
			g.overlay = previous
			if err != nil || !found || sig == nil || sig.ret.kind == kindNever || len(completeCallArguments(sig.params, call.Arguments)) != len(sig.params) {
				return false
			}
			actual := sig
			if target.method != nil {
				actual = target.method.actuals[sig.jvm]
			}
			if actual == nil || len(actual.captureTypes) != 0 || !sameParameterTypes(actual.params, sig.params) {
				return false
			}
			if len(planned.sigs) != 0 {
				first := planned.sigs[0]
				if !sameParameterTypes(first.params, sig.params) || !valueType(first.ret).same(valueType(sig.ret)) || conflictingTypeEvidence(first.ret, sig.ret) {
					return false
				}
				for index, param := range first.params {
					if conflictingTypeEvidence(param, sig.params[index]) {
						return false
					}
				}
			}
			planned.sigs = append(planned.sigs, sig)
			planned.actuals = append(planned.actuals, actual)
		}
		calls = append(calls, planned)
	}
	value.tag = g.allocSlot(boolType()) // Private JVM int; never an Able bool value.
	for index, assignment := range value.writes {
		state.writes[assignment] = writes[index]
	}
	for index, call := range value.calls {
		planned := calls[index]
		for _, param := range planned.sigs[0].params {
			planned.args = append(planned.args, g.allocSlot(param))
		}
		state.calls[call] = planned
	}
	return true
}
