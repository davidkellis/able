package graal

import "able/interpreter-go/pkg/ast"

func (p *callbackInputProbe) forwardedInputs(g *gen, call *ast.FunctionCall, index int) ([]valType, bool) {
	defer p.enter(g)()
	if p.depth > 128 {
		return nil, false
	}
	if applied, ok := g.applied(call).(*ast.FunctionCall); ok {
		call = applied
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if member.Safe {
			plan, err := g.safeMemberCall(call)
			if err != nil || plan == nil {
				return nil, false
			}
			defer g.safeMemberCallScope(plan)()
			derived, ok := plan.expr.(*ast.FunctionCall)
			if !ok {
				return nil, false
			}
			return p.forwardedInputs(g, derived, index)
		}
		if owner, named := member.Object.(*ast.Identifier); !named || g.aliases[owner.Name] == nil {
			return p.forwardedMemberInputs(g, member, call, index)
		}
		if global, found, err := g.packageGlobal(member); found && err == nil {
			return p.forwardedValueInputs(g, global.typ, call, index)
		}
	}
	if id, ok := call.Callee.(*ast.Identifier); ok {
		if value, found := g.lookupBinding(id.Name); found {
			return p.forwardedValueInputs(g, value.typ, call, index)
		}
	} else if _, member := call.Callee.(*ast.MemberAccessExpression); !member {
		value, err := g.inferType(call.Callee)
		if err == nil {
			return p.forwardedValueInputs(g, value, call, index)
		}
		return nil, false
	}
	var constraints callbackInputConstraints
	for _, target := range g.callbackForwardGroup(call.Callee) {
		if target.fn != nil && target.fn.IsPrivate && !namesRuleImport(call.Callee) && target.home != nil && target.home.types.globals != activeGlobals {
			continue
		}
		inputs, viable, known := p.forwardedCandidateInputs(g, target, call, index)
		if !viable {
			continue
		}
		if !known {
			return nil, false
		}
		constraints.add(inputs)
	}
	return constraints.inputs, constraints.found && !constraints.conflict
}

func (g *gen) callbackForwardGroup(callee ast.Expression) []*fnSig {
	if id, ok := callee.(*ast.Identifier); ok {
		return functionGroup(g.fns[id.Name], g.generics[id.Name])
	}
	member, ok := callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok || g.aliases[owner.Name] == nil {
		return nil
	}
	pkg := g.aliases[owner.Name]
	name, ok := member.Member.(*ast.Identifier)
	if !ok || pkg.private[name.Name] {
		return nil
	}
	return functionGroup(pkg.fnByName[name.Name], pkg.generics[name.Name])
}

// Viability uses only the other arguments. Every still-viable candidate must
// provide the same inputs before the callback receives any derived annotation.
func (p *callbackInputProbe) forwardedCandidateInputs(g *gen, target *fnSig, call *ast.FunctionCall, index int) ([]valType, bool, bool) {
	if target.fn == nil {
		if index < len(target.params) {
			inputs, known := callbackValueInputs(target.params[index])
			return inputs, true, known
		}
		return nil, false, false
	}
	call = completeFunctionCall(target, call, g.structs, g.ifaces)
	if len(call.Arguments) != len(target.fn.Params) {
		return nil, false, false
	}
	bound := copyEnv(target.subst)
	names := sourceTypeParameters(target)
	if len(call.TypeArguments) != 0 && len(call.TypeArguments) != len(names) {
		return nil, false, false
	}
	for i, argument := range call.TypeArguments {
		typ, err := g.typeArgument(argument)
		if err != nil {
			return nil, false, false
		}
		bound[names[i]] = typ
	}
	parameters := map[string]bool{}
	for _, name := range target.typeParams {
		parameters[name] = true
	}
	for i, argument := range call.Arguments {
		if i == index {
			continue
		}
		typ, known, viable := g.callbackForwardArgument(target, argument, i, bound)
		if !viable {
			return nil, false, false
		}
		if !known || typ.kind == kindNever {
			continue
		}
		if err := g.bindCallArgumentPattern(target, i, typ, bound, parameters); err != nil {
			return nil, false, false
		}
	}
	if !g.callbackForwardBounds(target, bound) {
		return nil, false, false
	}
	inputs, known := p.inputs(g, target, index, bound)
	return inputs, true, known
}

func callbackValueInputs(value valType) ([]valType, bool) {
	if (value.kind == kindOption || value.kind == kindResult) && value.elem != nil {
		return callbackValueInputs(*value.elem)
	}
	if value.kind == kindFunc {
		return functionShape(value).params, true
	}
	return nil, false
}
