package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type methodTarget struct {
	id           string
	file         string
	target       ast.TypeExpression
	ownerParams  []*ast.GenericParameter
	where        []*ast.WhereClauseConstraint
	fn           *ast.FunctionDefinition
	static       bool
	kernelNative bool
	site         *globalScope
	types        typeScope
	structs      map[string]*structLayout
	ifaces       map[string]*ifaceLayout
	cache        map[string]*fnSig
}

var methodTargets []*methodTarget

func noteMethodTargets(file string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for index, stmt := range module.Body {
		block, ok := stmt.(*ast.MethodsDefinition)
		if !ok {
			continue
		}
		native := nativeKernelMethodTarget(block.TargetType)
		probe := &ast.FunctionDefinition{GenericParams: append([]*ast.GenericParameter(nil), block.GenericParams...), WhereClause: block.WhereClause, Params: []*ast.FunctionParameter{{ParamType: block.TargetType}}}
		inferFreeGenerics(probe, nil, structs, ifaces)
		var owners []string
		for _, p := range probe.GenericParams {
			if p == nil || p.Name == nil {
				return fmt.Errorf("%s:%d: invalid method type parameter", file, lineOf(block))
			}
			owners = append(owners, p.Name.Name)
		}
		for methodIndex, fn := range block.Definitions {
			if native {
				fn = kernelMethodExport(fn, block.TargetType)
				if fn == nil {
					continue
				}
			}
			expandMethodShorthand(fn)
			fn = inferFunctionParameters(fn)
			inferFreeGenerics(fn, owners, structs, ifaces)
			if _, err := acceptMethod(file, block, fn); err != nil {
				return err
			}
			digest := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%d", file, index, methodIndex)))
			methodTargets = append(methodTargets, &methodTarget{id: fmt.Sprintf("inherent_%x", digest[:12]), file: file, target: block.TargetType, ownerParams: probe.GenericParams, where: block.WhereClause, fn: fn, static: methodIsStatic(fn, block.TargetType), kernelNative: native, site: activeGlobals, types: currentTypes(), structs: structs, ifaces: ifaces, cache: map[string]*fnSig{}})
			addMethodBinding(activeGlobals, fn.ID.Name, methodTargets[len(methodTargets)-1])
		}
	}
	return nil
}

func (m *methodTarget) enter() (map[string]*structLayout, map[string]*ifaceLayout, func()) {
	previous := currentTypes()
	m.types.activate()
	structs, ifaces := m.structs, m.ifaces
	if m.site != nil && m.site.home != nil {
		home := m.site.home
		home.types.activate()
		structs, ifaces = home.structs, home.ifaces
	}
	return structs, ifaces, previous.activate
}

func (m *methodTarget) visible() bool {
	if activeGlobals == m.site {
		return true
	}
	if m.fn.IsPrivate || activeGlobals == nil || activeGlobals.home == nil || m.site == nil || m.site.home == nil {
		return false
	}
	return activeGlobals.home == m.site.home || packageReaches(activeGlobals.home, m.site.home)
}

func setMethodTargetHomes(home *pkgScope) {
	for _, m := range methodTargets {
		if m.site == home.types.globals {
			for _, sig := range m.cache {
				sig.home = home
			}
		}
	}
}

// Receiver binding is exact after alias expansion. It never supplies covariance
// or an interface conversion to a nominal type argument.
func (m *methodTarget) receiverBindings(value valType) (map[string]valType, bool) {
	caller := activeGlobals
	structs, ifaces, leave := m.enter()
	defer leave()
	activeGlobals = caller
	params := map[string]bool{}
	for _, p := range m.ownerParams {
		params[p.Name.Name] = true
	}
	bound := map[string]valType{}
	if err := bindExactTypePattern(m.target, value, bound, params, structs, ifaces); err != nil {
		return nil, false
	}
	bound["Self"] = value
	return bound, true
}

func (g *gen) methodTargetSig(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, static bool) (*fnSig, bool, error) {
	var candidates []*methodTarget
	var bindings []map[string]valType
	for _, m := range methodTargets {
		if m.static != static || m.fn.ID.Name != name || !m.visible() {
			continue
		}
		bound, ok := m.receiverBindings(value)
		if ok {
			candidates = append(candidates, m)
			bindings = append(bindings, bound)
		}
	}
	if len(candidates) == 0 {
		return nil, false, nil
	}
	var bound []*callableCandidate
	var failure error
	for i, m := range candidates {
		sig, err := g.bindMethodTarget(m, value, bindings[i], args, explicit)
		if err != nil {
			failure = err
			continue
		}
		bound = append(bound, &callableCandidate{declaration: m, sig: sig, params: sig.params, ret: sig.ret, inherent: true})
	}
	switch len(bound) {
	case 0:
		return nil, true, failure
	case 1:
		return bound[0].sig, true, nil
	}
	selected, err := g.overloadedMethodTarget(bound, name, args)
	if err != nil {
		return nil, true, err
	}
	return selected.sig, true, nil
}

// overloadedMethodTarget chooses among bound declarations by their argument
// types, as the receiver-call pool does (spec 9.4).
func (g *gen) overloadedMethodTarget(bound []*callableCandidate, name string, args []ast.Expression) (*callableCandidate, error) {
	var matching []*callableCandidate
	for _, candidate := range bound {
		offset := 1
		if candidate.declaration.static {
			offset = 0
		}
		params := candidate.params[offset:]
		candidate.arguments = completeCallArguments(params, args)
		if !g.callableArgumentsMatch(params, candidate.arguments) {
			continue
		}
		structs, ifaces, leave := candidate.declaration.enter()
		candidate.patterns, candidate.generic = methodCallableShapes(candidate.declaration, candidate.sig.subst, structs, ifaces)
		leave()
		matching = append(matching, candidate)
	}
	if len(matching) == 0 {
		return nil, g.fail(nil, "no overload of %s accepts these arguments", name)
	}
	return g.selectCallable(matching, name)
}

func (g *gen) emitMethodTarget(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	sig, found, err := g.methodTargetSig(value, name, args, explicit, false)
	if !found || err != nil {
		return valType{}, found, err
	}
	for i, arg := range args {
		got, err := g.emitExpected(arg, sig.params[i+1])
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(got, sig.params[i+1], arg); err != nil {
			return valType{}, true, err
		}
	}
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return sig.ret, true, nil
}

func (g *gen) staticMethodTarget(owner, name string, args []ast.Expression, explicit []ast.TypeExpression) (*fnSig, bool, error) {
	if g.boundStatic(g.staticSite) {
		return nil, false, nil
	}
	typ, err := g.typeOf(ast.Ty(owner))
	if value, ok := g.definitionReceiver(owner); ok {
		typ, err = value, nil
	}
	if err != nil {
		return g.genericStaticTarget(owner, name, args, explicit)
	}
	return g.methodTargetSig(typ, name, args, explicit, true)
}

func (g *gen) emitStaticMethodTarget(owner, name string, args []ast.Expression, explicit []ast.TypeExpression) (valType, bool, error) {
	sig, found, err := g.staticMethodTarget(owner, name, args, explicit)
	if !found || err != nil {
		return valType{}, found, err
	}
	if err := g.emitCallArguments(sig, &ast.FunctionCall{Arguments: args}); err != nil {
		return valType{}, true, err
	}
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return sig.ret, true, nil
}
