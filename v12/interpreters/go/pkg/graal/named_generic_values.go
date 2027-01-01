package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var namedGenericValues map[string]*genericLambdaPlan

// A single generic declaration has a forall scheme even without a concrete
// callable context. Reuse polymorphic closure demand/bridges; direct calls and
// monomorphic projections keep their existing typed lowering.
func (g *gen) namedGenericValue(concrete, generic *fnSig) (*genericLambdaPlan, bool, error) {
	if g.hinted && g.hint.kind == kindFunc {
		return nil, false, nil
	}
	group := functionGroup(concrete, generic)
	if len(group) != 1 || !group[0].generic {
		return nil, false, nil
	}
	declaration := group[0]
	if len(declaration.captureTypes) != 0 {
		return nil, true, g.fail(declaration.fn, "captured named generic function values are not lowered yet")
	}
	copy := *declaration
	home := ""
	if declaration.home != nil {
		home = declaration.home.full
	}
	key := home + ":" + specBase(declaration) + ":" + genericLambdaContext(declaration.subst, declaration.self, nil)
	if plan := namedGenericValues[key]; plan != nil {
		return plan, true, nil
	}
	digest := sha256.Sum256([]byte(key))
	name := fmt.Sprintf("named_poly_%x", digest[:12])
	copy.jvm = "$" + name
	copy.overloads = nil
	plan := &genericLambdaPlan{source: declaration.fn, template: &copy, typ: valType{kind: kindPolyFunc, class: "able/prog/" + name},
		ambient: copyEnv(declaration.subst), specs: map[string]*fnSig{}, emitted: map[string]bool{}, adapters: map[string]string{}}
	plan.storage = plan.typ.class
	context := *g
	context.fn, context.subst = &copy, copy.subst
	context.bindings, context.overlay = map[string]binding{}, nil
	if copy.home != nil {
		context.structs, context.ifaces = copy.home.structs, copy.home.ifaces
		context.fns, context.generics, context.specs = copy.home.fnByName, copy.home.generics, copy.home.specs
	}
	lambda := ast.NewLambdaExpression(copy.fn.Params, copy.fn.Body, copy.fn.ReturnType, copy.fn.GenericParams, copy.fn.WhereClause, true)
	leave := enterFunctionTypes(&copy)
	err := context.registerGenericLambdaFamily(plan, lambda)
	leave()
	if err != nil {
		return nil, true, err
	}
	if namedGenericValues == nil {
		namedGenericValues = map[string]*genericLambdaPlan{}
	}
	namedGenericValues[key] = plan
	return plan, true, nil
}

func (g *gen) packageGenericValue(expr *ast.MemberAccessExpression) (*genericLambdaPlan, bool, error) {
	id, ok := expr.Object.(*ast.Identifier)
	if !ok || g.aliases[id.Name] == nil {
		return nil, false, nil
	}
	member, ok := expr.Member.(*ast.Identifier)
	if !ok {
		return nil, false, nil
	}
	pkg := g.aliases[id.Name]
	if len(functionGroup(pkg.fnByName[member.Name], pkg.generics[member.Name])) == 0 {
		if pkg.types.globals == nil || len(pkg.types.globals.methodNames[member.Name]) == 0 {
			return nil, false, nil
		}
		if expr.Safe || pkg.private[member.Name] {
			return nil, true, g.fail(expr, "function %s is not available", member.Name)
		}
		return g.unboundMethodValue(pkg.types.globals, member.Name)
	}
	if expr.Safe || pkg.private[member.Name] {
		return nil, true, g.fail(expr, "function %s is not available", member.Name)
	}
	if pkg.types.globals.hasMethodNamed(member.Name) {
		return nil, false, nil
	}
	return g.namedGenericValue(pkg.fnByName[member.Name], pkg.generics[member.Name])
}

func (g *gen) emitNamedGenericValue(plan *genericLambdaPlan) (valType, error) {
	plan.class = true
	g.a.newObject(plan.storage)
	g.a.dup()
	g.a.invoke(0xb7, plan.storage, "<init>", "()V", true)
	return plan.typ, nil
}
