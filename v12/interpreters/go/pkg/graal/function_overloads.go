package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func linkFunctionGroups(file string, groups map[string][]*fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for name, group := range groups {
		if len(group) < 2 {
			continue
		}
		for i, fn := range group {
			for _, prior := range group[:i] {
				if !fn.generic && !prior.generic && sameParameterTypes(fn.params, prior.params) {
					return fmt.Errorf("%s:%d: duplicate overload %s (return types do not distinguish overloads)", file, lineOf(fn.fn), name)
				}
			}
			fn.jvm = fmt.Sprintf("%s$overload$%d", specBase(fn), i)
			fn.overloads = group
		}
	}
	return nil
}

func sameParameterTypes(a, b []valType) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].same(b[i]) {
			return false
		}
	}
	return true
}

func sameFunctionGroup(a, b *fnSig) bool {
	return a == b || a != nil && b != nil && len(a.overloads) > 0 && len(b.overloads) > 0 && a.overloads[0] == b.overloads[0]
}

func setFunctionHome(fn *fnSig, home *pkgScope) {
	fn.home = home
	for _, member := range fn.overloads {
		member.home = home
	}
}

func functionGroup(concrete, template *fnSig) []*fnSig {
	head := concrete
	if template != nil {
		head = template
	}
	if head == nil {
		return nil
	}
	if len(head.overloads) != 0 {
		return head.overloads
	}
	return []*fnSig{head}
}

func nullableParameter(typ valType) bool {
	return typeIncludesNil(typ)
}

func nullableCallableShape(shape callableShape) bool {
	if shape.constructor == "option" || shape.concrete != nil && nullableParameter(*shape.concrete) {
		return true
	}
	if shape.constructor == "union" || shape.constructor == "result" {
		for _, child := range shape.children {
			if nullableCallableShape(child) {
				return true
			}
		}
	}
	return false
}

// The implicit nil belongs only to the last parameter. Candidate exploration
// uses a private argument slice; it never edits the caller's canonical AST.
func completeCallArguments(params []valType, args []ast.Expression) []ast.Expression {
	if len(params) == len(args)+1 && nullableParameter(params[len(params)-1]) {
		return append(append([]ast.Expression(nil), args...), ast.Nil())
	}
	return args
}

func completeFunctionCall(fn *fnSig, call *ast.FunctionCall, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, callerSubst ...map[string]valType) *ast.FunctionCall {
	args := call.Arguments
	if fn.generic {
		args = completeGenericNullableArguments(fn, call, structs, ifaces, callerSubst...)
		shapes := functionCallableShapes(fn, structs, ifaces)
		if len(shapes) == len(args)+1 {
			last := shapes[len(shapes)-1]
			if nullableCallableShape(last) {
				args = append(append([]ast.Expression(nil), args...), ast.Nil())
			}
		}
	} else {
		args = completeCallArguments(fn.params, args)
	}
	copy := *call
	copy.Arguments = args
	return &copy
}

// A visible binding carries the whole declaration group, including mixed
// generic/concrete overloads. All calls use the same applicability/specificity
// rules, while a single ordinary function keeps its existing direct ABI.
func (g *gen) functionCandidates(concrete, template *fnSig, call *ast.FunctionCall) ([]*callableCandidate, map[*fnSig]*ast.FunctionCall, error) {
	group := functionGroup(concrete, template)
	if len(group) == 0 {
		return nil, nil, nil
	}
	var candidates []*callableCandidate
	actuals := map[*fnSig]*ast.FunctionCall{}
	var failure error
	for _, declaration := range group {
		if declaration.fn.IsPrivate && !namesRuleImport(call.Callee) && (g.fn != nil && g.fn.exportedEntry || declaration.home != nil && declaration.home.types.globals != activeGlobals) {
			continue
		}
		normalized := completeFunctionCall(declaration, call, g.structs, g.ifaces, g.subst)
		inference := *normalized
		if len(group) > 1 {
			inference.Arguments = inferenceArguments(normalized.Arguments)
		}
		sig := declaration
		if declaration.generic {
			var err error
			if len(group) > 1 && len(call.Using) != 0 {
				sig, err = g.inferOverloadSignature(declaration, &inference)
			} else {
				sig, err = g.specFor(declaration, &inference)
			}
			if err != nil {
				failure = err
				continue
			}
		} else if len(call.TypeArguments) != 0 {
			failure = g.fail(call, "function %s is not generic", declaration.name)
			continue
		}
		if len(normalized.Arguments) != len(sig.params) {
			failure = g.fail(call, "function %s expects %d arguments", declaration.name, len(sig.params))
			continue
		}
		if len(group) > 1 && !g.callableArgumentsMatch(sig.params, inference.Arguments) {
			continue
		}
		patterns := concreteCallableShapes(sig.params)
		if declaration.generic {
			patterns = functionCallableShapes(declaration, g.structs, g.ifaces)
		}
		candidates = append(candidates, &callableCandidate{sig: sig, params: sig.params, ret: sig.ret, generic: declaration.generic, patterns: patterns, arguments: normalized.Arguments})
		actuals[sig] = normalized
	}
	if len(candidates) == 0 {
		if len(group) == 1 && failure != nil {
			return nil, nil, failure
		}
		return nil, nil, g.failCall(call, call.Arguments, "no overloads match call to %s", group[0].name)
	}
	return candidates, actuals, nil
}

func (g *gen) inferOverloadSignature(tmpl *fnSig, call *ast.FunctionCall) (*fnSig, error) {
	args, initial, err := g.specializationArgumentTypes(tmpl, call, tmpl.polyAmbient)
	if err != nil {
		return nil, err
	}
	var subst map[string]valType
	if g.fn != nil {
		subst = g.fn.subst
	}
	bound, err := inferCallTypeBindings(tmpl, call.TypeArguments, args, g.structs, g.ifaces, subst, initial)
	if err != nil {
		return nil, err
	}
	return buildSpec(tmpl, bound, g.structs, g.ifaces, tmpl.jvm)
}

func (g *gen) namedFunction(concrete, template *fnSig, call *ast.FunctionCall) (*fnSig, *ast.FunctionCall, error) {
	sig, normalized, err := g.selectFunction(concrete, template, call)
	if err != nil || sig == nil {
		return sig, normalized, err
	}
	if _, err := g.functionReturn(sig); err != nil {
		return nil, call, err
	}
	if g.fn != nil && g.fn.exportedEntry && g.fn.fn != nil && g.fn.fn.Body != nil && len(g.fn.fn.Body.Body) == 1 && g.fn.fn.Body.Body[0] == call {
		g.fn.exportedTarget = sig
	}
	return sig, normalized, nil
}

// methodsBesideFunctions gives the scope whose methods of the called name are
// functions in scope like the group of concrete and template (spec 7.7), or nil.
func (g *gen) methodsBesideFunctions(concrete, template *fnSig, call *ast.FunctionCall) (*globalScope, string) {
	if len(functionGroup(concrete, template)) == 0 || g.fn != nil && g.fn.exportedEntry {
		return nil, ""
	}
	scope, name := activeGlobals, ""
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		name = callee.Name
	case *ast.MemberAccessExpression:
		object, named := callee.Object.(*ast.Identifier)
		member, ok := callee.Member.(*ast.Identifier)
		if !named || !ok || g.aliases[object.Name] == nil {
			return nil, ""
		}
		scope, name = g.aliases[object.Name].types.globals, member.Name
	}
	if !scope.hasMethodNamed(name) {
		return nil, ""
	}
	return scope, name
}

func (s *globalScope) hasMethodNamed(name string) bool {
	return s != nil && len(s.methodNames[name]) != 0
}

// Parameter contexts do not require evaluating the selected function's body.
func (g *gen) selectFunction(concrete, template *fnSig, call *ast.FunctionCall) (*fnSig, *ast.FunctionCall, error) {
	g.forgetArgumentCauses(call.Arguments)
	openCallUsing(call)
	defer g.inCallUsing(call)()
	candidates, actuals, err := g.functionCandidates(concrete, template, call)
	exported := g.fn != nil && g.fn.exportedEntry
	scope, name := g.methodsBesideFunctions(concrete, template, call)
	if id, named := call.Callee.(*ast.Identifier); named && exported && dynamicMethodExport(g.fn.home, id.Name) {
		scope, name = g.fn.home.types.globals, id.Name
	}
	if scope != nil {
		applicable := candidates[:0]
		for _, candidate := range candidates {
			if g.callableArgumentsMatch(candidate.params, actuals[candidate.sig].Arguments) {
				applicable = append(applicable, candidate)
			}
		}
		candidates = applicable
		methods, _, methodErr := g.methodFunctionCandidates(scope, name, call)
		if len(methods) != 0 {
			if actuals == nil {
				actuals = map[*fnSig]*ast.FunctionCall{}
			}
			for _, method := range methods {
				actuals[method.sig] = call
			}
			candidates, err = append(candidates, methods...), nil
		} else if len(candidates) == 0 && (err == nil || !exported) {
			err = methodErr
		}
		if err != nil && !exported {
			err = g.failCall(call, call.Arguments, "no overloads match call to %s", name)
		}
	}
	if err != nil || len(candidates) == 0 {
		return nil, call, err
	}
	selected, ambiguous := g.mostSpecificCallable(candidates)
	if ambiguous {
		return nil, call, g.ambiguousCallable(candidates, call)
	}
	if len(call.Using) != 0 {
		if !selected.generic {
			return selected.sig, actuals[selected.sig], g.checkCarriedUsing(call, selected.params, actuals[selected.sig].Arguments)
		}
		if group := functionGroup(concrete, template); len(group) > 1 {
			for _, declaration := range group {
				if declaration.fn == selected.sig.fn {
					normalized := actuals[selected.sig]
					inference := *normalized
					inference.Arguments = inferenceArguments(normalized.Arguments)
					sig, err := g.specFor(declaration, &inference)
					return sig, normalized, err
				}
			}
			return nil, call, g.fail(call.Using[0], "using on a member call is not implemented")
		}
	}
	return selected.sig, actuals[selected.sig], nil
}

func (g *gen) namedFunctionValue(id *ast.Identifier) (*fnSig, error) {
	if len(functionGroup(g.fns[id.Name], g.generics[id.Name])) == 0 {
		if sig, found, err := g.methodValueSignature(activeGlobals, id); found || err != nil {
			return sig, err
		}
		// A resolved local may be missing from an early type probe's frame.
		// Only an unresolved source name or a failed pattern can raise here.
		if g.inDynamicRealm() && id.Span() != ast.ZeroSpan() &&
			(sourceVariableName(id.Name) == id.Name || g.pendingPatternBinding(id.Name) != nil) {
			return nil, nil
		}
	}
	concrete, template := g.functionNamed(id.Name)
	return g.functionValueBinding(id, id, concrete, template)
}

// functionValueBinding is the function that callee, whose last name is id,
// means as a value.
func (g *gen) functionValueBinding(callee ast.Expression, id *ast.Identifier, concrete, template *fnSig) (*fnSig, error) {
	group := functionGroup(concrete, template)
	if len(group) == 0 {
		return nil, g.fail(id, "%s", unknownName("unknown name "+id.Name, id.Name))
	}
	call := &ast.FunctionCall{Callee: callee}
	if scope, _ := g.methodsBesideFunctions(concrete, template, call); scope == nil && len(group) == 1 && !group[0].generic {
		_, err := g.functionReturn(group[0])
		return group[0], err
	}
	context, known := g.callableHint()
	if !known {
		return nil, &overloadContextError{g.fail(id, "overloaded function %s needs a complete callable context", id.Name)}
	}
	shape := functionShape(context)
	saved := g.overlay
	hint, hinted := g.hint, g.hinted
	defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
	for i, typ := range shape.params {
		name := fmt.Sprintf("$function_argument_%d", i)
		g.overlay = g.withOverlay(name, binding{typ: typ})
		call.Arguments = append(call.Arguments, ast.ID(name))
	}
	g.hint, g.hinted = shape.ret, !g.openResultHint
	sig, _, err := g.namedFunction(concrete, template, call)
	return sig, err
}
