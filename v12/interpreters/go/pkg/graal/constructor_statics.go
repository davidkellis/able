package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// constructorBound is an interface that bounds a constructor parameter, with
// the arguments before its open places (`F: Keyed String`).
type constructorBound struct {
	iface *ifaceLayout
	args  []valType
}

// constructorStaticOwner is the type that `M.pure(x)` makes where M is a
// constructor parameter (spec 7.1.6, "Making a container"): the expected type
// where M made it and the arguments fit, and else what the arguments give the
// parameters of the interface.
func (g *gen) constructorStaticOwner(constructor *selfConstructor, name string, args []ast.Expression) []valType {
	var owners []valType
	if g.hinted {
		for _, member := range append([]valType{g.staticHint()}, patternAlternatives(g.staticHint())...) {
			if constructor.appliedArguments(member) != nil {
				owners = append(owners, member)
				break
			}
		}
	}
	for _, bound := range constructor.bounds {
		for _, sig := range bound.iface.sigs {
			if sig == nil || sig.Name == nil || sig.Name.Name != name || len(sig.Params) != len(args) {
				continue
			}
			if owner, ok := g.argumentConstructorOwner(constructor, bound, sig, args); ok {
				owners = append(owners, owner)
			}
		}
	}
	return owners
}

func (g *gen) argumentConstructorOwner(constructor *selfConstructor, bound constructorBound, sig *ast.FunctionSignature, args []ast.Expression) (valType, bool) {
	pattern, ok := bound.iface.selfPattern.(*ast.GenericTypeExpression)
	if !ok || len(bound.iface.typeParams) < constructor.arity {
		return valType{}, false
	}
	// The interface's last parameters fill the places.
	_, open, _ := typechecker.DivideArguments(bound.iface.typeParams, constructor.arity)
	target := ast.NewGenericTypeExpression(pattern.Base, make([]ast.TypeExpression, len(open)))
	for i, name := range open {
		target.Arguments[i] = ast.Ty(name)
	}
	seed := map[string]valType{"Self": constructorBinder(constructor)}
	if bound.iface.selfName != "" {
		seed[bound.iface.selfName] = constructorBinder(constructor)
	}
	for i, arg := range bound.args {
		seed[bound.iface.typeParams[i]] = arg
	}
	method := &methodTarget{
		target: target, ownerParams: bound.iface.paramNodes, static: true,
		fn:      &ast.FunctionDefinition{ID: sig.Name, GenericParams: sig.GenericParams, Params: sig.Params, ReturnType: sig.ReturnType},
		structs: g.structs, ifaces: g.ifaces, types: currentTypes(),
	}
	if home := bound.iface.home; home != nil {
		method.types, method.structs, method.ifaces = home.types, home.structs, home.ifaces
	}
	parameters := slices.Concat(method.ownerParams, sig.GenericParams)
	inferred, err := g.inferMethodTargetArguments(method, 0, parameters, seed, args, nil)
	if err != nil {
		return valType{}, false
	}
	structs, ifaces, leave := method.enter()
	defer leave()
	owner, err := resolveTypeEnv(target, structs, ifaces, mergeSubst(seed, inferred))
	return owner, err == nil
}
