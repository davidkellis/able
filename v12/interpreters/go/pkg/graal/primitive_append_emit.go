package graal

// emitPrimitiveAppend goes at the head of a loop that primitiveAppendPlan
// describes. It copies as many elements as one step can take and returns to
// head; otherwise it falls through to the original iteration. That iteration
// alone ends the loop, reads outside the source, grows the target and raises,
// so errors keep the same prefix and capacities follow the growth of push.
func (g *gen) emitPrimitiveAppend(plan primitiveAppendPlan, chunk binding, head string) {
	a := g.a
	layout := layoutArray(plan.source.typ.class, *plan.source.typ.elem)
	one, separate := g.fresh("append_one"), g.fresh("append_separate")
	source := func() { g.load(plan.source.slot, plan.source.typ) }
	target := func() { g.load(plan.target.slot, plan.target.typ) }
	index := func() { g.load(plan.counter.slot, plan.counter.typ) }
	size := func() { a.getfield(layout.className, "size", "I") }
	data := func() { a.getfield(layout.className, "data", layout.dataDesc) }
	bound := func() {
		switch {
		case plan.sourceLength:
			source()
			size()
			a.i2l()
		case plan.bound != nil:
			g.load(plan.bound.slot, plan.bound.typ)
		default:
			a.lconst(plan.literal)
		}
	}
	previous := a.backedge
	a.backedge = nil // The budget is charged for each element copied.
	defer func() { a.backedge = previous }()

	index()
	bound()
	a.lcmp()
	a.ifBranch(0x9c, one)
	index()
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, one)
	index()
	source()
	size()
	a.i2l()
	a.lcmp()
	a.ifBranch(0x9c, one)
	target()
	data()
	a.arraylength()
	target()
	size()
	a.isub()
	a.istore(chunk.slot)
	a.iload(chunk.slot)
	a.ifBranch(0x9e, one)

	// Distinct Array objects can expose one backing buffer. A forward source
	// loop may then observe its own earlier writes; memmove cannot replace it.
	// One object appended to itself writes beyond every element it reads.
	target()
	source()
	a.pop(vtObject)
	a.pop(vtObject)
	a.branch(0xa5, separate) // if_acmpeq
	target()
	data()
	source()
	data()
	a.pop(vtObject)
	a.pop(vtObject)
	a.branch(0xa5, one)
	a.label(separate)

	// 0 <= index < min(size, bound), so neither difference can overflow.
	a.iload(chunk.slot)
	a.iload(g.schedulerBudget)
	a.invoke(0xb8, "java/lang/Math", "min", "(II)I", false)
	source()
	size()
	index()
	a.l2i()
	a.isub()
	a.invoke(0xb8, "java/lang/Math", "min", "(II)I", false)
	if !plan.sourceLength {
		a.i2l()
		bound()
		index()
		a.lsub()
		a.invoke(0xb8, "java/lang/Math", "min", "(JJ)J", false)
		a.l2i()
	}
	a.istore(chunk.slot)
	source()
	data()
	index()
	a.l2i()
	target()
	data()
	target()
	size()
	a.iload(chunk.slot)
	a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	target()
	a.dup()
	size()
	a.iload(chunk.slot)
	a.iadd()
	a.putfield(layout.className, "size", "I")
	index()
	a.iload(chunk.slot)
	a.i2l()
	a.ladd()
	g.store(plan.counter.slot, plan.counter.typ)
	a.iload(g.schedulerBudget)
	a.iload(chunk.slot)
	a.isub()
	a.istore(g.schedulerBudget)
	a.iload(g.schedulerBudget)
	a.ifBranch(0x9d, head)
	polled := g.fresh("append_polled")
	a.pollingEnabled()
	a.ifBranch(0x99, polled)
	a.invoke(0xb8, futuresClass, "poll", "()V", false)
	a.label(polled)
	a.iconst(schedulerQuantum)
	a.istore(g.schedulerBudget)
	a.gotoLabel(head)
	a.label(one)
}

// appendChunkSlot is the int local the bulk step uses. It is set before the
// loop head, so every path into the head agrees on its type. The caller calls
// release behind the loop: an enclosing loop leaves without having set it.
func (g *gen) appendChunkSlot() (chunk binding, release func()) {
	chunk = g.fieldTransportSlot(boolType(), true)
	g.a.iconst(0)
	g.a.istore(chunk.slot)
	return chunk, func() { g.a.locals[chunk.slot] = vinfo{kind: vtTop} }
}
