package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) mapUnion(got, want valType, at ast.Node) error {
	layout := unionValueLayout(got)
	if layout == nil || !g.assignable(got, want) && !g.inDynamicRealm() {
		return g.fail(at, "union value does not match %s", want.String())
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("union_convert")
	}
	bad, done := g.fresh("union_invalid"), g.fresh("union_converted")
	g.a.dup()
	g.a.getfield(got.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for i, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
		g.a.label(label)
		g.loadUnionPayload(got, i)
		variant := layout.variants[i]
		if group, grouped := assignableGroup(got, variant, want, g.structs); grouped {
			if err := g.coerce(variant, group, at); err != nil {
				return err
			}
			variant = group
		}
		if err := g.coerce(variant, want, at); err != nil {
			return err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(append(prefix, want.vinfo()))
	g.a.label(done)
	return nil
}

// hasOwnText reports a union, an optional or an array whose text its own
// implementation gives, rather than its members or elements (spec 10.2.8).
func (g *gen) hasOwnText(typ valType) (bool, error) {
	if err := ensureInterfaceImpls(typ, g.structs); err != nil {
		return false, err
	}
	for _, method := range implementedMethods(typ, "to_string", g.structs) {
		implementation := method.iface.implementation
		if implementation != nil && !implementation.follows && !kernelImplementation(method.iface) {
			return true, nil
		}
	}
	return false, nil
}

func (g *gen) stringifyUnion(typ valType) error {
	layout := unionValueLayout(typ)
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("union_text")
	}
	bad, done := g.fresh("union_text_invalid"), g.fresh("union_text_done")
	g.a.dup()
	g.a.getfield(typ.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for i, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
		g.a.label(label)
		g.loadUnionPayload(typ, i)
		if err := g.stringify(nil, layout.variants[i]); err != nil {
			return err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(append(prefix, stringType().vinfo()))
	g.a.label(done)
	return nil
}

func (g *gen) stringifyOutcome(typ valType) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	absent, done := g.fresh("outcome_text_absent"), g.fresh("outcome_text_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, absent)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*typ.elem)
	if err := g.stringify(nil, *typ.elem); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
	g.a.label(absent)
	if typ.kind == kindOption {
		g.a.popCat1()
		g.a.ldcString("nil")
	} else {
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.a.checkcast(errorClass)
		g.a.invokeInterface(errorClass, "message", "()Ljava/lang/String;")
	}
	g.a.label(done)
	return nil
}
