package graal

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type partialCapture struct {
	expr    ast.Expression
	typ     valType
	slot    binding
	rawSlot *binding
	generic *fnSig
}

type partialPlan struct {
	typ          valType
	params       []valType
	ret          valType
	captures     []partialCapture
	sig          *fnSig
	member       *callableCandidate
	receiver     valType
	calleeIndex  int // Capture evaluation order may differ from invocation order.
	function     valType
	futureMethod string
	scanned      bool
	invoke       bool
}

func (g *gen) partialValue(expr ast.Expression) (*partialPlan, error) {
	if call, ok := expr.(*ast.FunctionCall); ok {
		g.noteCalledLambda(call)
	}
	if expr == nil || containsPlaceholder(expr) && !g.callsPlaceholderFunction(expr) {
		return nil, nil
	}
	if plan := g.partials[expr]; plan != nil {
		return plan, nil
	}
	var plan *partialPlan
	var err error
	switch n := expr.(type) {
	case *ast.FunctionCall:
		if !isPrint(n) {
			restore := g.partialContext(n)
			plan, err = g.partialCall(n)
			restore()
		}
	case *ast.MemberAccessExpression:
		plan, err = g.boundCallable(n)
	}
	if plan != nil && err == nil {
		if g.partials == nil {
			g.partials = map[ast.Expression]*partialPlan{}
		}
		g.partials[expr] = plan
	}
	return plan, err
}

// partialContext makes the function type that the checker found for a partial
// call of a function without parameter types (spec 7.1.1) the one expected of it.
func (g *gen) partialContext(call *ast.FunctionCall) func() {
	if _, known := g.callableHint(); known {
		return func() {}
	}
	var name *ast.Identifier
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		name = callee
	case *ast.MemberAccessExpression:
		name, _ = callee.Member.(*ast.Identifier)
	}
	if name == nil || !g.leavesOutUntyped(call, name.Name) {
		return func() {}
	}
	typ, found := g.instanceType(name, func(instance *untypedInstance) map[laterUseKey]ast.TypeExpression { return instance.literals })
	if !found {
		typ, found = g.checkedNameType(name)
	}
	if !found || typ.kind != kindFunc {
		return func() {}
	}
	hint, hinted := g.hint, g.hinted
	g.hint, g.hinted = typ, true
	return func() { g.hint, g.hinted = hint, hinted }
}

// leavesOutUntyped reports a call with fewer arguments than a function or
// method of that name with parameters without types has.
func (g *gen) leavesOutUntyped(call *ast.FunctionCall, name string) bool {
	untyped := func(def *ast.FunctionDefinition, given int) bool {
		return def != nil && given < len(def.Params) && slices.ContainsFunc(def.Params[given:], func(param *ast.FunctionParameter) bool {
			typ, ok := paramTypeExpr(param).(*ast.SimpleTypeExpression)
			return ok && typ.Name != nil && strings.HasPrefix(typ.Name.Name, "$argument_")
		})
	}
	member, isMember := call.Callee.(*ast.MemberAccessExpression)
	concrete, template := g.fns[name], g.generics[name]
	if isMember {
		if slices.ContainsFunc(methodTargetsNamed(name), func(method *methodTarget) bool { return untyped(method.fn, len(call.Arguments)+1) }) {
			return true
		}
		owner, named := member.Object.(*ast.Identifier)
		if !named || g.aliases[owner.Name] == nil {
			return false
		}
		concrete, template = g.aliases[owner.Name].fnByName[name], g.aliases[owner.Name].generics[name]
	}
	return slices.ContainsFunc(functionGroup(concrete, template), func(sig *fnSig) bool { return untyped(sig.fn, len(call.Arguments)) })
}

// callsPlaceholderFunction reports a call of the function that a placeholder
// in the callee makes, `add(@)()`: the call itself is no placeholder lambda.
func (g *gen) callsPlaceholderFunction(expr ast.Expression) bool {
	call, ok := expr.(*ast.FunctionCall)
	return ok && !slices.ContainsFunc(call.Arguments, func(arg ast.Expression) bool { return containsPlaceholder(arg) }) && !g.ownsPlaceholder(call)
}

func (g *gen) partialCall(call *ast.FunctionCall) (*partialPlan, error) {
	defer g.atStaticSite(call)()
	if name, args, factory := g.arrayFactory(call); factory && (name == "new" && len(args) == 0 || name == "with_capacity" && len(args) == 1) {
		return nil, nil // A complete kernel constructor is not a bound instance member.
	}
	if _, dynamic := g.dynFunctionBinding(call.Callee); dynamic {
		return nil, nil // The selected producer supplies defaults or a captured body.
	}
	if g.openCallableValue(call) {
		return nil, nil // The producer's callable contract determines the arity.
	}
	if declaration, found := g.genericLambdaTarget(call.Callee); found {
		return g.partialGenericLambda(call, declaration)
	}
	if sig, found, err := g.explicitImplementationFunction(call.Callee, call.Arguments, call.TypeArguments); found || err != nil {
		if err != nil {
			return nil, err
		}
		normalized := *call
		normalized.TypeArguments = nil
		return g.partialNamedCall(&normalized, sig, nil)
	}
	if id, ok := call.Callee.(*ast.Identifier); ok {
		if bound, ok := g.lookupBinding(id.Name); ok {
			if view := g.dynamicCallableType(bound.typ); view.kind == kindFunc {
				return g.partialFunctionValue(call, view)
			}
			return nil, nil
		}
		if id.Name == "same" && len(call.Arguments) == 1 {
			concrete, template := g.functionNamed(id.Name)
			return g.partialNamedCall(call, concrete, template)
		}
		if len(functionGroup(g.fns[id.Name], g.generics[id.Name])) > 0 {
			methods := activeGlobals.hasMethodNamed(id.Name)
			if methods {
				if _, _, err := g.selectFunction(g.fns[id.Name], g.generics[id.Name], call); err == nil {
					return nil, nil
				}
			}
			if plan, err := g.partialNamedCall(call, g.fns[id.Name], g.generics[id.Name]); plan != nil || err != nil || !methods {
				return plan, err
			}
		}
		if activeGlobals != nil && len(activeGlobals.methodNames[id.Name]) > 0 && len(call.Arguments) > 0 {
			if _, found, err := g.methodFunctionSig(activeGlobals, id.Name, call); found && err == nil {
				return nil, nil
			}
			value, err := g.inferType(call.Arguments[0])
			if err == nil {
				return g.partialMember(ast.Member(call.Arguments[0], id), value, call.Arguments[1:], call.TypeArguments, false)
			}
		}
		return nil, nil
	}
	if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if mem.Safe {
			return nil, nil
		}
		if plan, err := g.staticCallableValue(mem, call.Arguments, call.TypeArguments, false); plan != nil || err != nil {
			return plan, err
		}
		if id, ok := mem.Object.(*ast.Identifier); ok && g.aliases[id.Name] != nil {
			pkg := g.aliases[id.Name]
			name, ok := mem.Member.(*ast.Identifier)
			if !ok || pkg.private[name.Name] {
				return nil, nil // Preserve the ordinary package/privacy diagnostic.
			}
			if field, found, err := g.packageGlobal(mem); found || err != nil {
				if err != nil {
					return nil, err
				}
				if view := g.dynamicCallableType(field.typ); view.kind == kindFunc {
					return g.partialFunctionValue(call, view)
				}
				return nil, nil
			}
			return g.partialNamedCall(call, pkg.fnByName[name.Name], pkg.generics[name.Name])
		}
		value, err := g.inferMemberReceiver(mem, call)
		if err != nil {
			return nil, nil
		}
		if field, ok := g.callableValueField(value, mem); ok {
			if view := g.fieldCallableType(value, mem, field); view.kind == kindFunc {
				return g.partialFunctionValue(call, view)
			}
		}
		name, ok := mem.Member.(*ast.Identifier)
		if !ok {
			return nil, nil
		}
		if _, found, err := g.memberCallable(value, name.Name, call.Arguments, call.TypeArguments, mem); found && err == nil {
			return nil, nil
		}
		if plan, err := g.partialMember(mem, value, call.Arguments, call.TypeArguments, false); plan != nil || err != nil {
			return plan, err
		}
		if method, ok := semanticArrayMethodType(value, mem); ok {
			return g.partialFunctionValue(call, method)
		}
		return nil, nil
	}
	typ, err := g.inferType(call.Callee)
	typ = g.dynamicCallableType(typ)
	if err == nil && typ.kind == kindFunc {
		return g.partialFunctionValue(call, typ)
	}
	return nil, nil
}

func (g *gen) partialFunctionValue(call *ast.FunctionCall, typ valType) (*partialPlan, error) {
	shape := functionShape(typ)
	if len(call.TypeArguments) != 0 || len(completeCallArguments(shape.params, call.Arguments)) >= len(shape.params) {
		return nil, nil
	}
	if !g.callableArgumentsMatch(shape.params[:len(call.Arguments)], call.Arguments) {
		return nil, g.fail(call, "partial function arguments do not match")
	}
	plan := &partialPlan{params: shape.params[len(call.Arguments):], ret: shape.ret, function: typ,
		captures: []partialCapture{{expr: call.Callee, typ: typ}}}
	plan.captureArguments(shape.params, call.Arguments)
	return plan.finish(), nil
}

func (g *gen) partialNamedCall(call *ast.FunctionCall, concrete, template *fnSig) (*partialPlan, error) {
	group := functionGroup(concrete, template)
	if len(group) == 0 {
		return nil, nil
	}
	possible := false
	for _, declaration := range group {
		if len(completeFunctionCall(declaration, call, g.structs, g.ifaces, g.subst).Arguments) < len(declaration.fn.Params) {
			possible = true
			break
		}
	}
	if !possible {
		return nil, nil
	}
	if candidates, _, err := g.functionCandidates(concrete, template, call); len(candidates) > 0 && err == nil {
		return nil, nil
	}
	var candidates []*callableCandidate
	var usingDeclarations map[*fnSig]*fnSig
	if len(call.Using) != 0 {
		usingDeclarations = make(map[*fnSig]*fnSig)
	}
	for _, declaration := range group {
		if declaration.fn.IsPrivate && !namesRuleImport(call.Callee) && declaration.home != nil && declaration.home.types.globals != activeGlobals {
			continue
		}
		if len(call.Arguments) >= len(declaration.fn.Params) {
			continue
		}
		params, err := g.partialFunctionParameters(declaration, call.Arguments, call.TypeArguments)
		if err != nil || !g.callableArgumentsMatch(params[:len(call.Arguments)], call.Arguments) {
			continue
		}
		var sig *fnSig
		err = g.withPartialArguments(params, call.Arguments, func(args []ast.Expression) error {
			sig = declaration
			if declaration.generic {
				full := *call
				full.Arguments = args
				var err error
				if usingDeclarations != nil {
					sig, err = g.inferOverloadSignature(declaration, &full)
				} else {
					sig, err = g.specFor(declaration, &full)
				}
				return err
			}
			if len(call.TypeArguments) != 0 {
				return g.fail(call, "function %s is not generic", declaration.name)
			}
			return nil
		})
		if err != nil {
			continue
		}
		if usingDeclarations != nil {
			usingDeclarations[sig] = declaration
		} else {
			if _, err := g.functionReturn(sig); err != nil {
				return nil, err
			}
		}
		patterns := concreteCallableShapes(sig.params)
		if declaration.generic {
			patterns = functionCallableShapes(declaration, g.structs, g.ifaces)
		}
		candidates = append(candidates, &callableCandidate{sig: sig, params: sig.params, ret: sig.ret, generic: declaration.generic, patterns: patterns})
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	selected, err := g.selectPartialCandidate(candidates, len(call.Arguments), call)
	if err != nil {
		return nil, err
	}
	sig := selected.sig
	if usingDeclarations != nil {
		declaration := usingDeclarations[sig]
		if !declaration.generic {
			return nil, g.fail(call.Using[0], "%s is not used by this call", g.designationImplementation(call.Using[0]).label(call.Using[0].Name))
		}
		err := g.withPartialArguments(selected.params, call.Arguments, func(args []ast.Expression) error {
			full := *call
			full.Arguments = args
			var err error
			sig, err = g.specFor(declaration, &full)
			return err
		})
		if err != nil {
			return nil, err
		}
		if _, err := g.functionReturn(sig); err != nil {
			return nil, err
		}
	}
	plan := &partialPlan{params: sig.params[len(call.Arguments):], ret: sig.ret, sig: sig}
	plan.captureArguments(sig.params, call.Arguments)
	return plan.finish(), nil
}

func (p *partialPlan) captureArguments(params []valType, args []ast.Expression) {
	for i, arg := range args {
		p.captures = append(p.captures, partialCapture{expr: arg, typ: params[i]})
	}
}

func (p *partialPlan) finish() *partialPlan {
	p.ret = valueType(p.ret)
	p.typ = funcType(p.params, p.ret)
	return p
}

// partialProbe names the i-th argument of a call that only its types describe.
func partialProbe(i int) string { return fmt.Sprintf("$partial_probe_%d", i) }

func (g *gen) withPartialArguments(params []valType, prefix []ast.Expression, visit func([]ast.Expression) error) error {
	saved := g.overlay
	hint, hinted := g.hint, g.hinted
	defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
	if hinted && hint.kind == kindFunc {
		g.hint, g.hinted = functionShape(hint).ret, !g.openResultHint
	}
	args := append([]ast.Expression(nil), prefix...)
	for i := len(prefix); i < len(params); i++ {
		name := partialProbe(i)
		g.overlay = g.withOverlay(name, binding{typ: params[i]})
		args = append(args, ast.ID(name))
	}
	return visit(args)
}

func (g *gen) selectPartialCandidate(candidates []*callableCandidate, supplied int, at ast.Node) (*callableCandidate, error) {
	if context, known := g.callableHint(); known {
		shape := functionShape(context)
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if sameParameterTypes(candidate.params[supplied:], shape.params) {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	if len(candidates) == 0 {
		return nil, g.fail(at, "no partial overload matches callable context")
	}
	for _, candidate := range candidates[1:] {
		if !sameParameterTypes(candidate.params[supplied:], candidates[0].params[supplied:]) {
			return nil, &overloadContextError{g.fail(at, "partial overload value needs a complete callable context")}
		}
	}
	selected, ambiguous := g.mostSpecificCallable(candidates)
	if ambiguous {
		return nil, g.ambiguousCallable(candidates, at)
	}
	return selected, nil
}

func (g *gen) scanPartial(plan *partialPlan) error {
	if plan.scanned {
		return nil
	}
	plan.scanned = true
	for i := range plan.captures {
		capture := &plan.captures[i]
		capture.slot = g.allocSlot(capture.typ)
		if err := g.scanExpr(capture.expr); err != nil {
			return err
		}
		if g.inDynamicRealm() {
			if err := g.scanPartialCaptureStage(capture); err != nil {
				return err
			}
		}
	}
	return nil
}
