package typechecker

import (
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A function with type parameters may call one whose parameters have no
// written type: `fn g<T>(x: T) { twice(x) }`. What twice takes there is known
// at the calls of g (spec 7.1.1). Each call of g that fixes its type
// parameters is therefore followed into the body of g, with the types in their
// place, to check the calls in it that depend on them. Nothing else in that
// body is checked again: it holds for every type already.

// dependentCalls is a function with type parameters, its own or those of its
// block, and the calls in it whose argument types depend on one.
type dependentCalls struct {
	def   *ast.FunctionDefinition
	calls map[ast.Node]*ast.FunctionDefinition // by call, the function called
	// bindings has what each call gives the type parameters of its function.
	bindings map[ast.Node]map[string]Type
}

// genericCall is a call of a function with type parameters.
type genericCall struct {
	call   *ast.FunctionCall
	def    *ast.FunctionDefinition
	bound  map[string]Type
	caller *Checker
}

// noteGenericFunctions records the functions, methods and implementations of
// the module that have type parameters.
func (c *Checker) noteGenericFunctions(module *ast.Module) {
	note := func(def *ast.FunctionDefinition, owner ast.Statement, parameters int) {
		if def != nil && def.Body != nil && parameters+len(def.GenericParams) != 0 {
			c.untyped.generics[def] = genericOwner{c, owner}
		}
	}
	for _, statement := range module.Body {
		switch statement := statement.(type) {
		case *ast.FunctionDefinition:
			note(statement, nil, 0)
		case *ast.MethodsDefinition:
			for i := range c.methodSets {
				if spec := &c.methodSets[i]; spec.Definition == statement {
					for _, method := range statement.Definitions {
						note(method, statement, len(spec.TypeParams))
					}
				}
			}
		case *ast.ImplementationDefinition:
			for i := range c.implementations {
				if spec := &c.implementations[i]; spec.Definition == statement {
					for _, method := range statement.Definitions {
						note(method, statement, len(spec.TypeParams))
					}
				}
			}
		}
	}
}

type genericOwner struct {
	checker *Checker
	block   ast.Statement
}

// signature is def's signature with the type parameters in it, their names,
// and its receiver's type.
func (o genericOwner) signature(def *ast.FunctionDefinition) (sig FunctionType, names []string, target Type, ok bool) {
	c := o.checker
	add := func(params []GenericParamSpec) {
		for _, param := range params {
			names = append(names, param.Name)
		}
	}
	switch block := o.block.(type) {
	case nil:
		sig, ok = c.functionDecls[def]
	case *ast.MethodsDefinition:
		for i := range c.methodSets {
			if spec := &c.methodSets[i]; spec.Definition == block {
				sig, ok = methodSetMethodSignature(spec)(def)
				add(spec.TypeParams)
				target = spec.Target
			}
		}
	case *ast.ImplementationDefinition:
		for i := range c.implementations {
			if spec := &c.implementations[i]; spec.Definition == block {
				sig, ok = implementationMethodSignature(spec)(def)
				add(spec.TypeParams)
				target = spec.Target
			}
		}
	}
	for _, param := range def.GenericParams {
		if param != nil && param.Name != nil && !slices.Contains(names, param.Name.Name) {
			names = append(names, param.Name.Name)
		}
	}
	return sig, names, target, ok
}

// noteDependentCall records a call whose argument types depend on a type parameter
// of the function that it stands in.
func (c *Checker) noteDependentCall(call *ast.FunctionCall, def *ast.FunctionDefinition, bound map[string]Type) {
	if c.tentative || c.untyped == nil || c.untyped.trial || len(c.functionGenericStack) == 0 {
		return
	}
	caller := c.functionGenericStack[0]
	if _, generic := c.untyped.generics[caller]; !generic {
		return
	}
	open := c.untyped.openCallers[caller]
	if open == nil {
		open = &dependentCalls{def: caller, calls: map[ast.Node]*ast.FunctionDefinition{}, bindings: map[ast.Node]map[string]Type{}}
		c.untyped.openCallers[caller] = open
	}
	open.calls[call], open.bindings[call] = def, bound
}

// noteGenericCall records a call of a function with type parameters. params
// and result are its types at this call.
func (c *Checker) noteGenericCall(call *ast.FunctionCall, def *ast.FunctionDefinition, params []Type, result Type) {
	if c.untyped == nil || def == nil || c.tentative || c.untyped.trial {
		return
	}
	owner, generic := c.untyped.generics[def]
	if !generic {
		return
	}
	sig, names, target, ok := owner.signature(def)
	if !ok || len(names) == 0 {
		return
	}
	bound := map[string]Type{}
	offset := len(sig.Params) - len(params)
	if offset < 0 || offset > 1 {
		return
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && offset == 1 {
		receiver, _ := c.infer.get(member.Object)
		c.inferTypeArguments(target, receiver, bound, call, -1)
	}
	for i, param := range params {
		c.inferTypeArguments(sig.Params[i+offset], param, bound, call, i)
	}
	c.inferTypeArguments(sig.Return, result, bound, call, -1)
	for _, name := range names {
		typ := settleInferredReturn(bound[name])
		switch {
		case typ == nil:
			return
		case c.mentionsOpenType(typ):
			c.noteDependentCall(call, def, bound)
			return
		case containsUnknownType(typ) || typeMentionsUnknown(typ):
			return
		}
		bound[name] = typ
	}
	c.untyped.genericCalls = append(c.untyped.genericCalls, &genericCall{call, def, bound, c})
}

// reachesUntyped reports a function that calls one without parameter types,
// directly or through others, with types that only its callers know.
func (u *untypedFunctions) reachesUntyped(def *ast.FunctionDefinition, seen map[*ast.FunctionDefinition]bool) bool {
	if _, generic := u.generics[def]; !generic {
		return true
	}
	open := u.openCallers[def]
	if open == nil || seen[def] {
		return false
	}
	seen[def] = true
	for _, callee := range open.calls {
		if u.reachesUntyped(callee, seen) {
			return true
		}
	}
	return false
}

// genericCallDiagnostics checks the recorded calls.
func (c *Checker) genericCallDiagnostics() []Diagnostic {
	calls := c.untyped.genericCalls
	c.untyped.genericCalls = nil
	reported := map[*ast.FunctionCall]bool{}
	var diags []Diagnostic
	for _, call := range calls {
		if reported[call.call] || c.nodeOrigins[call.call] == "" && call.caller != c {
			continue
		}
		failure := c.untyped.constructorFailure(call)
		if failure == nil {
			failure = c.untyped.genericFailure(call)
		}
		if failure != nil {
			reported[call.call] = true
			failure.Message = "typechecker: " + failure.cause
			failure.cause = ""
			diags = append(diags, *failure)
		}
	}
	return diags
}

// genericFailure is the first error in the calls that def's body makes with
// the types of this call, reported at the call.
func (u *untypedFunctions) genericFailure(g *genericCall) *Diagnostic {
	open := u.openCallers[g.def]
	if open == nil || u.depth >= maxUntypedCallDepth || !u.reachesUntyped(g.def, map[*ast.FunctionDefinition]bool{}) {
		return nil
	}
	owner := u.generics[g.def]
	sig, names, target, ok := owner.signature(g.def)
	if !ok {
		return nil
	}
	with := make([]string, 0, len(names))
	types := make([]string, 0, len(names))
	for _, name := range names {
		with = append(with, name+" = "+formatType(g.bound[name]))
		types = append(types, typeName(g.bound[name]))
	}
	key := untypedCall{g.def, strings.Join(types, "; ")}
	failure, known := u.genericChecks[key]
	if !known {
		u.genericChecks[key] = nil // a recursive call adds nothing
		failure = u.genericBodyFailure(g, owner.checker, open, sig, target)
		u.genericChecks[key] = failure
	}
	if failure == nil {
		return nil
	}
	found := *failure
	found.cause = ast.ExpressionLabel(g.call) + ": " + found.cause
	found.Notes = append(slices.Clone(found.Notes), DiagnosticNote{Node: found.Node, Path: owner.checker.nodeOrigins[found.Node], Message: "in " + defName(g.def) + ", with " + strings.Join(with, ", ")})
	found.Node = g.call
	return &found
}

func (u *untypedFunctions) genericBodyFailure(g *genericCall, owner *Checker, open *dependentCalls, sig FunctionType, target Type) *Diagnostic {
	waiting := u.genericCalls
	u.genericCalls = nil
	u.depth++
	bound := &boundParameters{types: g.bound}
	sig = bound.signature(sig)
	if target != nil {
		bound.self = substituteType(target, g.bound)
	}
	diags, _, _ := g.caller.untypedBodyPass(owner, g.def, sig, nil, functionContext(g.def, "<"+formatBound(g.bound)+">"), "", bound)
	nested := u.genericCalls
	u.genericCalls = waiting
	defer func() { u.depth-- }()
	for i := range diags {
		if _, dependent := open.calls[diags[i].Node]; dependent && diags[i].cause != "" {
			diags[i].cause = strings.TrimPrefix(diags[i].Message, "typechecker: ")
			return &diags[i]
		}
	}
	for _, call := range nested {
		if _, dependent := open.calls[call.call]; dependent {
			if failure := u.genericFailure(call); failure != nil {
				return failure
			}
		}
	}
	return nil
}

func formatBound(bound map[string]Type) string {
	parts := make([]string, 0, len(bound))
	for name, typ := range bound {
		parts = append(parts, name+"="+typeName(typ))
	}
	slices.Sort(parts)
	return strings.Join(parts, "; ")
}

// boundParameters are the types that the type parameters of the function being
// checked stand for.
type boundParameters struct {
	types map[string]Type
	self  Type
}

func (b *boundParameters) typeOf(name string) Type {
	if b == nil {
		return nil
	}
	return b.types[name]
}
