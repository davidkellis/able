package graal

// Copy only up to the current capacity and scheduler boundary. Invoke the
// original native push for growth, so allocation failures retain the same prefix
// and the public capacity follows exactly the per-element growth policy.
func (g *gen) emitPrimitiveAppendFunction() (bool, error) {
	plan, ok := g.primitiveAppendProof()
	if !ok {
		return false, nil
	}
	a := g.a
	layout := layoutArray(plan.source.typ.class, *plan.source.typ.elem)
	freshInt := func() int {
		slot := g.fieldTransportSlot(boolType(), true).slot
		a.iconst(0)
		a.istore(slot)
		return slot
	}
	count, index, free, chunk := freshInt(), freshInt(), freshInt(), freshInt()
	g.load(plan.source.slot, plan.source.typ)
	a.getfield(layout.className, "size", "I")
	a.istore(count)
	head, single, charge, pollDone, end := g.fresh("copy_head"), g.fresh("copy_single"), g.fresh("copy_charge"), g.fresh("copy_polled"), g.fresh("copy_end")
	previous := a.backedge
	a.backedge = nil
	defer func() { a.backedge = previous }()
	a.label(head)
	a.iload(index)
	a.iload(count)
	a.ifIcmp(0xa2, end)
	g.load(plan.target.slot, plan.target.typ)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	g.load(plan.target.slot, plan.target.typ)
	a.getfield(layout.className, "size", "I")
	a.isub()
	a.istore(free)
	a.iload(free)
	a.ifBranch(0x9e, single)

	// Distinct Array objects can expose one backing buffer. A forward source
	// loop may then observe its own earlier writes; memmove cannot replace it.
	separate := g.fresh("copy_separate")
	g.load(plan.target.slot, plan.target.typ)
	g.load(plan.source.slot, plan.source.typ)
	a.pop(vtObject)
	a.pop(vtObject)
	a.branch(0xa5, separate) // if_acmpeq: self-append writes beyond the source.
	g.load(plan.target.slot, plan.target.typ)
	a.getfield(layout.className, "data", layout.dataDesc)
	g.load(plan.source.slot, plan.source.typ)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.pop(vtObject)
	a.pop(vtObject)
	a.branch(0xa5, single)
	a.label(separate)
	a.iload(count)
	a.iload(index)
	a.isub()
	a.iload(free)
	a.invoke(0xb8, "java/lang/Math", "min", "(II)I", false)
	a.iload(g.schedulerBudget)
	a.invoke(0xb8, "java/lang/Math", "min", "(II)I", false)
	a.istore(chunk)
	g.load(plan.source.slot, plan.source.typ)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.iload(index)
	g.load(plan.target.slot, plan.target.typ)
	a.getfield(layout.className, "data", layout.dataDesc)
	g.load(plan.target.slot, plan.target.typ)
	a.getfield(layout.className, "size", "I")
	a.iload(chunk)
	a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	g.load(plan.target.slot, plan.target.typ)
	a.dup()
	a.getfield(layout.className, "size", "I")
	a.iload(chunk)
	a.iadd()
	a.putfield(layout.className, "size", "I")
	a.iload(index)
	a.iload(chunk)
	a.iadd()
	a.istore(index)
	a.iload(g.schedulerBudget)
	a.iload(chunk)
	a.isub()
	a.istore(g.schedulerBudget)
	a.gotoLabel(charge)

	a.label(single)
	g.load(plan.target.slot, plan.target.typ)
	g.load(plan.source.slot, plan.source.typ)
	a.iload(index)
	a.i2l()
	a.invoke(0xb6, layout.className, "get", "(J)"+layout.elem.descriptor(), true)
	a.invoke(0xb6, layout.className, "push", "("+layout.elem.descriptor()+")V", true)
	a.iload(index)
	a.iconst(1)
	a.iadd()
	a.istore(index)
	a.iload(g.schedulerBudget)
	a.iconst(1)
	a.isub()
	a.istore(g.schedulerBudget)
	a.label(charge)
	a.iload(g.schedulerBudget)
	a.ifBranch(0x9d, head)
	a.pollingEnabled()
	a.ifBranch(0x99, pollDone)
	a.invoke(0xb8, futuresClass, "poll", "()V", false)
	a.label(pollDone)
	a.iconst(schedulerQuantum)
	a.istore(g.schedulerBudget)
	a.gotoLabel(head)
	a.label(end)
	if g.fn.ret.kind == kindUnit {
		g.emitUnit()
		a.areturn()
	} else {
		a.retV()
	}
	return true, nil
}
