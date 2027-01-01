package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A value that is not a function is called through the method `apply` of its
// type: `x(args)` is `x.apply(args)` (spec 7.4.4). The member call carries the
// whole rule: parameters, overloads, type arguments, `using`. Methods of a
// `methods` block and of the interface Apply take part.

const (
	applyName     = "apply"
	applyProtocol = "Apply"
)

// applied is that member call for a call of a value, or nil for any other
// expression.
func (g *gen) applied(expr ast.Expression) ast.Expression {
	if known, ok := g.appliedCalls[expr]; ok {
		return known
	}
	if spawn, ok := expr.(*ast.SpawnExpression); ok {
		call := g.applied(spawn.Expression)
		if call == nil {
			return nil
		}
		applied := *spawn
		applied.Expression = call
		g.appliedCalls[expr] = &applied
		return &applied
	}
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return nil
	}
	typ, ok := g.calledValueType(call)
	if !ok {
		return nil
	}
	if view := g.dynamicCallableType(typ); !g.hasApply(view) {
		return nil
	} else if !view.same(typ) {
		// A method of the field's name takes the call when the field is nil.
		if plan, err := g.wrappedFieldCall(call); plan != nil || err != nil {
			return nil
		}
	}
	applied := *call
	applied.Callee = ast.ApplyMember(call.Callee)
	if g.appliedCalls == nil {
		g.appliedCalls = map[ast.Expression]ast.Expression{}
	}
	g.appliedCalls[call] = &applied
	return &applied
}

// calledValueType is the type of a callee that is a value rather than the name
// of a function or method.
func (g *gen) calledValueType(call *ast.FunctionCall) (valType, bool) {
	restore := g.withoutValueContext()
	defer restore()
	switch callee := call.Callee.(type) {
	case nil, *ast.LambdaExpression, *ast.ImplicitMemberExpression:
		return valType{}, false
	case *ast.Identifier:
		if bound, ok := g.lookupBinding(callee.Name); ok {
			typ, err := g.nilCheckedType(callee, bound.typ)
			return typ, err == nil
		}
		if g.fns[callee.Name] != nil || g.generics[callee.Name] != nil {
			return valType{}, false
		}
		return g.singletonByName(callee.Name)
	case *ast.MemberAccessExpression:
		if callee.Construct != "" || callee.Safe {
			return valType{}, false
		}
		if field, found, err := g.packageGlobal(callee); err != nil {
			return valType{}, false
		} else if found {
			return field.typ, true
		}
		receiver, err := g.inferMemberReceiver(callee, call)
		if err != nil {
			return valType{}, false
		}
		return g.callableValueField(receiver, callee)
	}
	typ, err := g.inferType(call.Callee)
	return typ, err == nil
}

// hasApply reports a value that is no function but has a method `apply`.
func (g *gen) hasApply(typ valType) bool {
	switch typ.kind {
	case kindFunc, kindPolyFunc, kindFieldValue:
		return false
	}
	if g.foreignStruct(typ) {
		return true // its package has the method, or the call fails when it runs
	}
	if typ.kind == kindUnion {
		if members := patternAlternatives(typ); len(members) > 1 && !slices.ContainsFunc(members, func(member valType) bool { return member.kind == kindUnion || !g.hasApply(member) }) {
			return true
		}
	}
	for _, method := range methodTargetsNamed(applyName) {
		if _, _, matches := method.instanceBindings(typ); matches && !method.static && g.methodSetVisible(method) {
			return true
		}
	}
	if templates, err := genericMethodsNamed(typ, applyName, g.structs, g.ifaces); err == nil && slices.ContainsFunc(templates, func(method ifaceMethod) bool {
		owner := interfaceMethodContext(method)
		return owner != nil && owner.name == applyProtocol
	}) {
		return true
	}
	methods, err := methodsNamed(typ, applyName, g.structs, g.ifaces, g.defaultInterfaceContext(typ))
	return err == nil && slices.ContainsFunc(methods, func(method boundMethod) bool { return ownsProtocol(method, applyProtocol) })
}

// functionMember is the function type that want is, or that `?F` or `!F` holds.
func functionMember(want valType) valType {
	for (want.kind == kindOption || want.kind == kindResult) && want.elem != nil {
		want = *want.elem
	}
	return want
}

// calledAsFunction is the method that makes a value of type got fit where the
// function type want is expected, as `{ args => value(args) }` would (spec
// 7.4.4). It is nil for functions and for values that do not fit.
func (g *gen) calledAsFunction(got, want valType) *callableCandidate {
	want = functionMember(want)
	shape, known := knownFunctionShape(want)
	if want.kind != kindFunc || !known || !g.hasApply(got) {
		return nil
	}
	var selected *callableCandidate
	_ = g.withPartialArguments(shape.params, nil, func(args []ast.Expression) error {
		candidate, found, err := g.memberCallable(got, applyName, args, nil, ast.ApplyMember(nil))
		if err == nil && found && candidate.field == nil && (shape.ret.kind == kindUnit || g.assignable(valueType(candidate.ret), shape.ret)) {
			selected = candidate
		}
		return nil
	})
	return selected
}

// emitCalledAsFunction wraps the value on the stack in a function that calls
// its method `apply`.
func (g *gen) emitCalledAsFunction(candidate *callableCandidate, got, want valType, at ast.Node) error {
	return g.emitFunctionAdapter(got, want, func(context *gen, params []binding) error {
		for i, parameter := range params {
			context.overlay = context.withOverlay(partialProbe(i), parameter)
		}
		result, _, err := context.emitCandidate(candidate, got, at)
		if err != nil {
			return err
		}
		if result.kind == kindVoid {
			context.emitUnit()
			result = unitType()
		}
		return context.coerce(result, functionShape(want).ret, at)
	})
}
