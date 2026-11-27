package graal

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

// interfaceBridge finds the interface through which a non-interface value
// reaches want by an interface-target implementation: `impl Iterable T for
// Iterator T` makes a struct implementing `Iterator i32` (or an iterator
// literal) an `Iterable i32`. The value is first viewed as the bridge
// interface, whose dictionary the implementation then receives. ok is false
// unless exactly one bridge exists.
func (g *gen) interfaceBridge(got, want valType) (valType, bool) {
	if want.kind != kindInterface || got.kind == kindInterface || got.kind == kindVoid || got.kind == kindNever {
		return valType{}, false
	}
	relevant := false
	for _, template := range interfaceImplTemplates {
		relevant = relevant || template.target != nil && template.iface != nil && interfaceFamilyProvides(template.iface, want.class)
	}
	if !relevant {
		return valType{}, false
	}
	var found []valType
	for _, bridge := range g.bridgeInterfaces(got) {
		if bridge.class != want.class && typeImplementsClass(bridge, want.class, g.structs) {
			found = append(found, bridge)
		}
	}
	if len(found) != 1 {
		return valType{}, false
	}
	return found[0], true
}

// interfaceFamilyProvides reports whether an implementation of iface (or of
// any instance of its generic family) provides class.
func interfaceFamilyProvides(iface *ifaceLayout, class string) bool {
	if interfaceProvides(iface, class) {
		return true
	}
	family := iface
	if family.template != nil {
		family = family.template
	}
	if layout := allIfaces[class]; layout != nil {
		if layout == family || layout.template == family {
			return true
		}
	}
	return false
}

// emitInterfaceBridge views got as bridge, then as want.
func (g *gen) emitInterfaceBridge(got, bridge, want valType, at ast.Node) error {
	if err := g.emitInterfaceView(got, bridge, at); err != nil {
		return err
	}
	return g.coerce(bridge, want, at)
}

// bridgeMemberReceiver handles a method call on a non-interface value whose
// method comes only through an interface-target implementation: an iterator
// literal has `collect` from `impl Iterable T for Iterator T`. The receiver is
// rewritten to a cast to the one bridge interface (`Iterator i32`) through
// which the method exists, so every later pass lowers the ordinary
// interface call.
func (g *gen) bridgeMemberReceiver(member *ast.MemberAccessExpression, receiver valType, name string, call *ast.FunctionCall) bool {
	if member.Safe || receiver.kind == kindInterface || receiver.kind == kindVoid || receiver.kind == kindNever || len(g.subst) != 0 {
		return false
	}
	var found []valType
	for _, bridge := range g.bridgeInterfaces(receiver) {
		if candidate, ok, err := g.memberCallable(bridge, name, call.Arguments, call.TypeArguments, member); ok && err == nil && candidate != nil {
			found = append(found, bridge)
		}
	}
	if len(found) != 1 {
		return false
	}
	target, ok := resolvedTypeExpression(found[0])
	if !ok {
		return false
	}
	cast := ast.NewTypeCastExpression(member.Object, target)
	ast.SetSpan(cast, member.Object.Span())
	member.Object = cast
	return true
}

// bridgeInterfaces are the instances of interface-target implementation
// targets that value implements.
func (g *gen) bridgeInterfaces(value valType) []valType {
	targets := map[*ifaceLayout]bool{}
	for _, template := range interfaceImplTemplates {
		if template.target != nil {
			targets[template.target] = true
		}
	}
	var names []string
	for name, layout := range allIfaces {
		family := layout
		if family.template != nil {
			family = family.template
		}
		if targets[family] && (layout.template != nil || len(layout.typeParams) == 0) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var out []valType
	for _, name := range names {
		layout := allIfaces[name]
		bridge := valType{kind: kindInterface, class: layout.className, arguments: append([]valType(nil), layout.args...)}
		if typeImplementsClass(value, bridge.class, g.structs) {
			out = append(out, bridge)
		}
	}
	return out
}
