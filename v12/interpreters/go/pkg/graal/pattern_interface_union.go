package graal

import "able/interpreter-go/pkg/ast"

// emitInterfaceUnionPattern matches an interface value against a union, `?T`
// or `!T` pattern type: it holds a value of one of the union's members.
func (g *gen) emitInterfaceUnionPattern(p *ast.TypedPattern, subject, union valType, miss string, load func()) error {
	converted, planned := g.typedConversions[p]
	if !planned {
		return g.fail(p, "typed pattern conversion was not planned")
	}
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("interface_union_match")
	for _, member := range patternAlternatives(union) {
		if !g.errorsView() && subject.class == errorClass && member.kind != kindStruct && member.kind != kindInterface {
			continue // An error value is a struct or a view.
		}
		next := g.fresh("interface_union_next")
		if err := g.emitInterfaceMemberValue(p, subject, member, next, load); err != nil {
			return err
		}
		if err := g.coerce(member, union, p); err != nil {
			return err
		}
		g.store(converted.slot, union)
		g.a.setStack(base)
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(next)
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return g.emitPatternOn(p.Pattern, union, miss, func() { g.load(converted.slot, union) })
}

// emitInterfaceMemberValue leaves the value subject holds, as a member, or
// jumps to miss when it holds another.
func (g *gen) emitInterfaceMemberValue(p *ast.TypedPattern, subject, member valType, miss string, load func()) error {
	switch {
	case member.same(subject):
		load()
	case member.kind == kindInterface:
		return g.emitInterfacePatternValue(subject, member, p, miss, load)
	case g.errorsView() && subject.class == errorClass:
		g.emitValueOfError(member, miss, load)
	case subject.class == errorClass:
		load()
		g.a.instanceof(member.class)
		g.a.ifBranch(0x99, miss)
		load()
		g.a.checkcast(member.class)
	default:
		load()
		g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
		g.a.ldcString(typeIdentity(member))
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		g.a.ifBranch(0x99, miss)
		load()
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
		g.unbox(member)
	}
	return nil
}

// emitStaticInterfacePattern matches an interface pattern on a value whose
// static type implements the interface: every such value matches. A union can
// have an implementation of its own, which its members do not have.
func (g *gen) emitStaticInterfacePattern(p *ast.TypedPattern, subject, target valType, miss string, load func()) error {
	var failed error
	err := g.emitPatternOn(p.Pattern, target, miss, func() {
		load()
		if err := g.coerce(subject, target, p); err != nil && failed == nil {
			failed = err
		}
	})
	if failed != nil {
		return failed
	}
	return err
}

// unionImplementsWhole reports a union with an implementation of its own. One
// made from those of its members is no reason to take the value whole: it is
// itself written as a match over the members.
func (g *gen) unionImplementsWhole(union, iface valType) bool {
	layout := allIfaces[iface.class]
	if layout == nil || !typeImplementsClass(union, iface.class, g.structs) {
		return false
	}
	selected, err := selectTypeInterfaceImplementation(union, layout, g.structs)
	return err == nil && !followsMembers(selected)
}

// servingGroup finds the named union that member was written in (`AB | i32`)
// where that union has an implementation of its own of the interface that a
// pattern names: it serves each of its values (spec 10.2.5).
func (g *gen) servingGroup(layout *unionLayout, member, iface valType) (valType, bool) {
	if iface.kind != kindInterface {
		return valType{}, false
	}
	for _, group := range layout.groups {
		if !unionTargetContains(group, member) {
			continue
		}
		if iface.class == errorClass && valueError(group, g.structs) || iface.class != errorClass && g.unionImplementsWhole(group, iface) {
			return group, true
		}
	}
	return valType{}, false
}
