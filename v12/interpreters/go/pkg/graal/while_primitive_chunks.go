package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanPrimitiveChunks(loop *ast.WhileLoop) {
	if _, _, _, ok := g.primitiveChunkProof(loop); ok {
		g.whilePrimitiveChunks[loop] = g.allocSlot(longType())
	}
}

// Only private scalar state may cross the inner backedge. Preserve every store
// and checked operation; a second induction variable charges completed source
// iterations even if a later iteration throws before reaching the chunk end.
func (g *gen) emitPrimitiveChunks(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	limit, reserved := g.whilePrimitiveChunks[loop]
	counter, bound, literal, valid := g.primitiveChunkProof(loop)
	if !reserved || !valid || g.schedulerBudget < 0 || len(g.a.code) > 8192 {
		return false, valType{}, nil
	}
	loadBound := func() {
		if bound != nil {
			g.load(bound.slot, bound.typ)
		} else {
			g.a.lconst(literal)
		}
	}
	base := append([]vinfo(nil), g.a.stack...)
	slow, outer, inner, tail, poll, end := g.fresh("private_checked"), g.fresh("private_outer"),
		g.fresh("private_inner"), g.fresh("private_tail"), g.fresh("private_poll"), g.fresh("private_end")
	g.a.pollingEnabled()
	g.a.ifBranch(0x99, slow)
	g.load(counter.slot, counter.typ)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, slow)
	g.a.iload(g.schedulerBudget)
	g.a.ifBranch(0x9e, slow)
	g.load(counter.slot, counter.typ)
	loadBound()
	g.a.lcmp()
	g.a.ifBranch(0x9c, end)
	previousBackedge := g.a.backedge
	g.a.backedge = nil
	restore := func() { g.a.backedge = previousBackedge }
	g.a.label(outer)
	loadBound()
	g.load(counter.slot, counter.typ)
	g.a.lsub() // Nonnegative counter < invariant signed bound: difference fits.
	g.a.iload(g.schedulerBudget)
	g.a.i2l()
	g.a.invoke(0xb8, "java/lang/Math", "min", "(JJ)J", false)
	g.load(counter.slot, counter.typ)
	g.a.ladd() // At most bound, so the chunk limit cannot overflow.
	g.store(limit.slot, limit.typ)
	g.a.label(inner)
	g.load(counter.slot, counter.typ)
	g.load(limit.slot, limit.typ)
	g.a.lcmp()
	g.a.ifBranch(0x9c, tail)
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		restore()
		return true, valType{}, err
	}
	g.a.iload(g.schedulerBudget)
	g.a.iconst(-1)
	g.a.iadd()
	g.a.istore(g.schedulerBudget)
	g.a.gotoLabel(inner)
	g.a.label(tail)
	g.a.iload(g.schedulerBudget)
	g.a.ifBranch(0x9e, poll)
	g.a.gotoLabel(end) // Only a short final chunk can retain positive budget.
	g.a.label(poll)
	g.a.invoke(0xb8, futuresClass, "poll", "()V", false)
	g.a.iconst(schedulerQuantum)
	g.a.istore(g.schedulerBudget)
	g.load(counter.slot, counter.typ)
	loadBound()
	g.a.lcmp()
	g.a.ifBranch(0x9b, outer)
	g.a.gotoLabel(end)
	restore()
	g.a.setStack(base)
	g.a.label(slow)
	if err := g.emitCondition(loop.Condition); err != nil {
		return true, valType{}, err
	}
	g.a.ifBranch(0x99, end)
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		return true, valType{}, err
	}
	g.a.gotoLabel(slow)
	g.a.setStack(base)
	g.a.label(end)
	if asValue {
		g.load(result.slot, result.typ)
		return true, result.typ, nil
	}
	return true, valType{kind: kindVoid}, nil
}
