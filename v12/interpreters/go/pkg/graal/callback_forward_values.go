package graal

import "able/interpreter-go/pkg/ast"

// forwardedValueInputs is what a called value takes: a function, or a value with
// a method `apply` (see applied).
func (p *callbackInputProbe) forwardedValueInputs(g *gen, value valType, call *ast.FunctionCall, index int) ([]valType, bool) {
	if value.kind == kindFunc {
		inputs, viable, known := g.closedForwardInputs(functionShape(value).params, call, index)
		return inputs, viable && known
	}
	if value.kind == kindPolyFunc {
		plan := genericLambdaPlanForType(value)
		if plan == nil {
			return nil, false
		}
		template := *plan.template
		template.subst = plan.ambient
		inputs, viable, known := p.forwardedCandidateInputs(g, &template, call, index)
		return inputs, viable && known
	}
	if view := g.dynamicCallableType(value); !view.same(value) {
		return p.forwardedValueInputs(g, view, call, index)
	}
	if g.hasApply(value) {
		applied := *call
		member := ast.ApplyMember(call.Callee)
		applied.Callee = member
		return p.forwardedMemberInputs(g, member, &applied, index)
	}
	return nil, false
}
