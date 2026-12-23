package graal

import "able/interpreter-go/pkg/ast"

// A callable context supplies the missing static arguments and the expected
// result. Selection uses the same declaration/dictionary pool as spawned calls.
// No nominal container gains a separate value representation.
func (g *gen) staticCallableValue(mem *ast.MemberAccessExpression, args []ast.Expression, explicit []ast.TypeExpression, access bool) (*partialPlan, error) {
	if mem == nil || mem.Safe {
		return nil, nil
	}
	owner, named := mem.Object.(*ast.Identifier)
	if !named || g.aliases[owner.Name] != nil {
		return nil, nil
	}
	if bound, exists := g.lookupBinding(owner.Name); exists && bound.typ.kind != kindDefinition {
		return nil, nil
	}
	if !access {
		call := &ast.FunctionCall{Callee: mem, Arguments: args, TypeArguments: explicit}
		if plan, found, err := g.spawnedStaticTarget(mem, call); found && err == nil && plan != nil {
			return nil, nil // A complete call wins, including one returning a callable.
		}
	}
	params, known, err := g.staticCallableParameters(mem, args, explicit)
	if err != nil || !known {
		return nil, err
	}
	var target *partialPlan
	err = g.withPartialArguments(params, args, func(full []ast.Expression) error {
		call := &ast.FunctionCall{Callee: mem, Arguments: full, TypeArguments: explicit}
		plan, _, err := g.spawnedStaticTarget(mem, call)
		target = plan
		return err
	})
	if err != nil || target == nil {
		return nil, err
	}
	if !access && len(args) >= len(target.sig.params) {
		return nil, nil
	}
	if len(args) > len(target.sig.params) {
		return nil, g.fail(mem, "static callable has too many arguments")
	}
	plan := &partialPlan{sig: target.sig, params: target.sig.params[len(args):], ret: target.ret}
	plan.captureArguments(target.sig.params, args)
	return plan.finish(), nil
}

func (g *gen) staticCallableParameters(mem *ast.MemberAccessExpression, args []ast.Expression, explicit []ast.TypeExpression) ([]valType, bool, error) {
	if context, known := g.callableHint(); known {
		params, err := g.partialArgumentTypes(args)
		return append(params, functionShape(context).params...), err == nil, err
	}
	owner := mem.Object.(*ast.Identifier).Name
	value, err := g.typeOf(ast.Ty(owner))
	if defined, found := g.definitionReceiver(owner); found {
		value, err = defined, nil
	}
	if err != nil {
		return nil, false, nil
	}
	name, named := mem.Member.(*ast.Identifier)
	if !named {
		return nil, false, nil
	}
	var selected []valType
	found := false
	for _, method := range methodTargets {
		if !method.static || method.fn.ID.Name != name.Name || !method.visible() {
			continue
		}
		bound, matches := method.receiverBindings(value)
		if !matches {
			continue
		}
		params, err := g.partialMethodParameters(method, value, bound, args, explicit)
		if err != nil {
			continue
		}
		if found && !sameParameterTypes(selected, params) {
			return nil, false, nil
		}
		selected, found = params, true
	}
	return selected, found, nil
}
