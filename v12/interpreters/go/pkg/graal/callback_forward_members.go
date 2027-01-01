package graal

import "able/interpreter-go/pkg/ast"

func (p *callbackInputProbe) forwardedMemberInputs(g *gen, member *ast.MemberAccessExpression, call *ast.FunctionCall, index int) ([]valType, bool) {
	name, named := member.Member.(*ast.Identifier)
	if !named || member.Safe {
		return nil, false
	}
	if inputs, found, known := p.forwardedImplementationInputs(g, member, call, index); found {
		return inputs, known
	}
	if owner, ok := member.Object.(*ast.Identifier); ok {
		if value, definition := g.definitionReceiver(owner.Name); definition {
			return p.forwardedStaticInputs(g, value, name.Name, call, index)
		}
		if _, local := g.lookupBinding(owner.Name); !local {
			if value, err := g.typeOf(ast.Ty(owner.Name)); err == nil {
				return p.forwardedStaticInputs(g, value, name.Name, call, index)
			}
		}
	}
	value, err := g.inferType(member.Object)
	if err != nil || value.kind == kindNever {
		return nil, false
	}
	if member.Construct == ast.CallConstruct {
		value = g.dynamicCallableType(value)
	}
	if field, found := g.callableValueField(value, member); found {
		return p.forwardedValueInputs(g, field, call, index)
	}
	var constraints callbackInputConstraints
	full := *call
	full.Arguments = append([]ast.Expression{member.Object}, call.Arguments...)
	lexical := lexicalUFCSName([]ast.Node{member})
	if lexical != "" {
		typ, err := g.lexicalCallableType(lexical)
		if err != nil {
			return nil, false
		}
		if typ.kind == kindFunc {
			if !constraints.forwarded(g.closedForwardInputs(functionShape(typ).params, &full, index+1)) {
				return nil, false
			}
		} else if typ.kind == kindPolyFunc {
			plan := genericLambdaPlanForType(typ)
			if plan == nil {
				return nil, false
			}
			template := *plan.template
			template.subst = plan.ambient
			if !constraints.forwarded(p.forwardedCandidateInputs(g, &template, &full, index+1)) {
				return nil, false
			}
		}
	} else {
		function := freeFunctionName([]ast.Node{member}, name.Name)
		for _, target := range functionGroup(g.fns[function], g.generics[function]) {
			if target.fn != nil && target.fn.IsPrivate && function == name.Name && target.home != nil && target.home.types.globals != activeGlobals {
				continue
			}
			if !constraints.forwarded(p.forwardedCandidateInputs(g, target, &full, index+1)) {
				return nil, false
			}
		}
	}
	if !p.addDeclaredInputs(g, &constraints, value, name.Name, &full, index+1, false) ||
		!p.addInterfaceInputs(g, &constraints, value, name.Name, call, index) {
		return nil, false
	}
	return constraints.inputs, constraints.found && !constraints.conflict
}

func (p *callbackInputProbe) forwardedDeclaredInputs(g *gen, value valType, name string, call *ast.FunctionCall, index int, static bool) ([]valType, bool) {
	var constraints callbackInputConstraints
	if len(value.dictionaries) != 0 || !p.addDeclaredInputs(g, &constraints, value, name, call, index, static) {
		return nil, false
	}
	return constraints.inputs, constraints.found && !constraints.conflict
}

func (p *callbackInputProbe) addDeclaredInputs(g *gen, constraints *callbackInputConstraints, value valType, name string, call *ast.FunctionCall, index int, static bool) bool {
	for _, method := range methodTargetsNamed(name) {
		if method.static != static || static && !method.visible() || !static && !g.methodSetVisible(method) {
			continue
		}
		value, bound, matches := g.receiverView(method, value, name)
		if !matches {
			continue
		}
		template, normalized, err := g.callbackMethodTemplate(method, value, bound, call)
		if err != nil {
			continue
		}
		if !constraints.forwarded(p.forwardedCandidateInputs(g, template, normalized, index)) {
			return false
		}
	}
	return true
}
