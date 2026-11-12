package graal

import "able/interpreter-go/pkg/ast"

// Value calls keep their field/binding priority. Only the Apply protocol makes
// a nominal value callable; an unrelated method named apply supplies no context.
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
	methods, err := methodsNamed(value, "apply", g.structs, g.ifaces)
	if err != nil {
		return nil, false
	}
	templates, err := genericMethodsNamed(value, "apply", g.structs, g.ifaces)
	if err != nil {
		return nil, false
	}
	templates = applyMethodTemplates(templates)
	ownApply := len(templates) > 0
	for _, method := range methods {
		ownApply = ownApply || applicableApplyMethod(value, method)
	}
	if view := g.dynamicCallableType(value); !ownApply && !view.same(value) {
		return p.forwardedValueInputs(g, view, call, index)
	}
	var constraints callbackInputConstraints
	for _, method := range templates {
		if method.staticOnly && value.kind == kindInterface {
			continue
		}
		if !constraints.forwarded(p.forwardedCandidateInputs(g, genericApplyTemplate(value, method), call, index)) {
			return nil, false
		}
	}
	for _, method := range methods {
		if !applicableApplyMethod(value, method) || method.method.generic || method.method.specialization != "" && len(templates) != 0 {
			continue
		}
		if !constraints.forwarded(g.closedForwardInputs(method.method.params, call, index)) {
			return nil, false
		}
	}
	return constraints.inputs, constraints.found && !constraints.conflict
}
