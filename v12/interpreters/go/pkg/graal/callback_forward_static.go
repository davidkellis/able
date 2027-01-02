package graal

import "able/interpreter-go/pkg/ast"

func (p *callbackInputProbe) forwardedStaticInputs(g *gen, value valType, name string, call *ast.FunctionCall, index int) ([]valType, bool) {
	if len(value.dictionaries) == 0 {
		for _, method := range methodTargetsNamed(name) {
			if !method.static || method.kernelNative || !method.visible() {
				continue
			}
			if _, matches := method.receiverBindings(value); matches {
				// A concrete qualifier selects its declared static group before
				// interface statics, including when its arguments cannot match.
				return p.forwardedDeclaredInputs(g, value, name, call, index, true)
			}
		}
	}
	layout := implementationLayout(value, g.structs)
	if layout == nil {
		return nil, false
	}
	var constraints callbackInputConstraints
	for _, method := range layout.methodImpls {
		if method.method.name != name || !method.method.static || !dictionaryAllows(value, method.iface) {
			continue
		}
		if !constraints.forwarded(g.closedForwardInputs(method.method.params, call, index)) {
			return nil, false
		}
	}
	return constraints.inputs, constraints.found && !constraints.conflict
}

// Qualified calls retain the implementation chosen by their namespace. Their
// parameter lists include Self for instance methods and omit it for statics.
func (p *callbackInputProbe) forwardedImplementationInputs(g *gen, member *ast.MemberAccessExpression, call *ast.FunctionCall, index int) ([]valType, bool, bool) {
	selection, found, err := g.explicitImplementationSelection(member.Object, member.Member, call.Arguments)
	if !found || err != nil {
		return nil, found, false
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, true, false
	}
	var constraints callbackInputConstraints
	if selection.dynamic {
		for _, method := range selection.dictionary.genericMethods {
			if method.name == name.Name && !method.staticOnly &&
				!p.forwardedQualifiedTemplate(g, &constraints, method, selection.target, call, index) {
				return nil, true, false
			}
		}
		for _, method := range selection.dictionary.methods {
			if method.name != name.Name || method.staticOnly || method.specialization != "" {
				continue
			}
			bound := boundMethod{iface: selection.dictionary, method: method}
			if !constraints.forwarded(g.closedForwardInputs(g.namedMethodAdapter(bound, selection.target).params, call, index)) {
				return nil, true, false
			}
		}
	} else if layout := implementationOwnerLayout(selection.target, selection.dictionary, g.structs); layout != nil {
		selected := name.Name
		if selection.want != nil {
			selected = methodSeenAs(selection.dictionary, selection.want, name.Name)
		}
		for _, method := range layout.genericImpls {
			if method.via == selection.dictionary && method.method.name == selected &&
				!p.forwardedQualifiedTemplate(g, &constraints, method.method, selection.target, call, index) {
				return nil, true, false
			}
		}
		for _, method := range layout.methodImpls {
			if method.iface != selection.dictionary || method.method.name != selected || method.method.specialization != "" {
				continue
			}
			if !constraints.forwarded(g.closedForwardInputs(g.namedMethodAdapter(method, selection.target).params, call, index)) {
				return nil, true, false
			}
		}
	}
	return constraints.inputs, true, constraints.found && !constraints.conflict
}

func (p *callbackInputProbe) forwardedQualifiedTemplate(g *gen, constraints *callbackInputConstraints, method ifaceMethod, target valType, call *ast.FunctionCall, index int) bool {
	if method.sig == nil || method.owner == nil {
		return false
	}
	template := method.boundsTemplate()
	template.fn = &ast.FunctionDefinition{ID: method.sig.Name, Params: method.sig.Params, GenericParams: method.sig.GenericParams}
	template.home, template.generic = method.owner.home, true
	template.subst = interfaceSelfBindings(method.owner, target, copyEnv(method.ifaceSubst))
	for _, name := range method.typeParams {
		delete(template.subst, name)
	}
	return constraints.forwarded(p.forwardedCandidateInputs(g, template, call, index))
}
