package graal

func nominalCodecContext(layout *structLayout, a *assembler, firstFree int) *gen {
	if runtimeNominalCodec(layout) {
		return &gen{a: a, nextSlot: firstFree, preserveRuntimeCodec: true, nominalClass: layout.className}
	}
	base := &gen{a: a, nextSlot: firstFree, totalSlots: firstFree, subst: layout.subst, nominalClass: layout.className}
	var home *pkgScope
	if layout.owner != nil {
		home = layout.owner.home
	}
	if layout.template != nil && layout.template.home != nil {
		home = layout.template.home
	}
	if home != nil {
		base.file, base.structs, base.ifaces = home.full, home.structs, home.ifaces
		base.fns, base.generics, base.specs = home.fnByName, home.generics, home.specs
		base.fn = &fnSig{home: home}
	}
	return base
}

// Native capability emitters have no source function of their own. Retain the
// active producer scope for their semantic values, including builtin layouts.
func (g *gen) semanticSourceContext() *gen {
	context := *g
	var home *pkgScope
	if g.fn != nil {
		home = g.fn.home
	}
	if home == nil && activeGlobals != nil {
		home = activeGlobals.home
	}
	if home != nil {
		if context.structs == nil {
			context.structs = home.structs
		}
		if context.ifaces == nil {
			context.ifaces = home.ifaces
		}
		if context.fns == nil {
			context.fns = home.fnByName
		}
		if context.generics == nil {
			context.generics = home.generics
		}
		if context.specs == nil {
			context.specs = home.specs
		}
		if context.fn == nil {
			context.fn = &fnSig{home: home}
		}
	}
	return &context
}

// Implicit Display calls may evaluate defaults with ordinary arithmetic/loops.
// Those operations need this method's scratch and budget, never caller slots.
func (g *gen) prepareSemanticTextMethod() {
	for i := 0; i < tempCount; i++ {
		g.a.lconst(0)
		g.a.lstore(g.tempBase + i*2)
	}
	g.schedulerBudget = g.nextSlot
	g.nextSlot++
	g.totalSlots = max(g.totalSlots, g.nextSlot)
	g.initializeSchedulerBudget()
}

// Preserve the established small primitive packers. Composite formatting and
// source capabilities do not add scratch initialization to hot scalar transport.
func intrinsicSemanticLeaf(typ valType) bool {
	switch typ.kind {
	case kindLong, kindBool, kindString, kindFloat, kindDouble, kindWide, kindNil, kindUnit, kindHostHandle:
		return true
	}
	return false
}
