package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// projectedReceiver is the type a method call converts its receiver to when
// the receiver's own type does not have the method.
func (g *gen) projectedReceiver(typ valType, mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	if typ.kind == kindFuture {
		return g.evaluatedFutureReceiver(typ, mem, call)
	}
	return g.interfaceTargetReceiver(typ, mem, call)
}

// interfaceTargetReceiver finds the interface through which a concrete value
// reaches a method: `impl Iterable T for Iterator T` gives every type that
// implements Iterator the methods of Iterable (spec 9.4), so
// `countdown.each(f)` runs on the value's Iterator view.
func (g *gen) interfaceTargetReceiver(typ valType, mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	name, named := mem.Member.(*ast.Identifier)
	if typ.kind != kindStruct || !named || mem.Safe || call == nil {
		return typ, nil
	}
	var view valType
	for _, template := range interfaceImplTemplates {
		if template.target == nil || template.definition.ImplName != nil || !declaresMethod(template.iface, name.Name) {
			continue
		}
		application, err := g.openInterfaceApplication(typ, template.target, nil, nil)
		if err != nil {
			continue
		}
		candidate := valType{kind: kindInterface, class: application.className}
		if view.kind == kindInterface && !view.same(candidate) {
			return typ, nil
		}
		view = candidate
	}
	if view.kind != kindInterface {
		return typ, nil
	}
	if _, found, err := g.memberCallable(typ, name.Name, call.Arguments, call.TypeArguments, mem); found || err != nil {
		return typ, err
	}
	return view, nil
}

func declaresMethod(iface *ifaceLayout, name string) bool {
	for _, sig := range iface.sigs { // A generic interface not yet applied.
		if sig != nil && sig.Name != nil && sig.Name.Name == name {
			return true
		}
	}
	named := func(method ifaceMethod) bool { return method.name == name && !method.static }
	return slices.ContainsFunc(iface.methods, named) || slices.ContainsFunc(iface.genericMethods, named)
}
