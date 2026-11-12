package graal

import "able/interpreter-go/pkg/ast"

// Strip-mine a private reduction after proving every arithmetic prefix safe.
// Inner iterations contain only native scalar operations; chunk boundaries
// retain scheduler polls. The original checked loop remains the fallback.
func (g *gen) emitReductionChunks(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	counter, bound, plan, term, ok := g.reductionChunkProof(loop)
	if !ok {
		return false, valType{}, nil
	}
	nodes := 0
	ast.Walk(g.fn.fn.Body, func(ast.Node) bool { nodes++; return nodes <= 128 })
	if nodes > 128 || len(g.a.code) > 8192 {
		return false, valType{}, nil
	}
	base := append([]vinfo(nil), g.a.stack...)
	slow, outer, inner, tail, end := g.fresh("chunk_checked"), g.fresh("chunk_head"),
		g.fresh("chunk_inner"), g.fresh("chunk_tail"), g.fresh("chunk_end")
	loadBound := func() {
		if bound != nil {
			g.load(bound.slot, bound.typ)
			return
		}
		condition := loop.Condition.(*ast.BinaryExpression)
		value := condition.Right
		if condition.Operator == ">" {
			value = condition.Left
		}
		g.a.lconst(integerLiteralValue(value).Int64())
	}
	// Linear counter/offset terms benefit from the proved scalar loop even
	// before tasks activate polling. Chunk boundaries still retain polls.
	if !term.counter || term.operator == nil {
		g.a.pollingEnabled()
		g.a.ifBranch(0x99, slow)
	}
	g.load(plan.fast.slot, plan.fast.typ)
	g.a.ifBranch(0x99, slow)
	g.emitReductionTermGuard(counter, plan, term, loadBound, slow)
	previousProofs, previousAdditions, previousBackedge := g.provenIntegerSteps, g.boundedAdditions, g.a.backedge
	g.provenIntegerSteps = make(map[ast.Node]string, len(previousProofs)+2)
	for node, op := range previousProofs {
		g.provenIntegerSteps[node] = op
	}
	g.provenIntegerSteps[plan.expression] = "+"
	if term.operator != nil {
		g.provenIntegerSteps[term.operator] = term.operator.Operator
	}
	g.boundedAdditions = make(map[ast.Node]boundedAddition, len(previousAdditions))
	for node, entry := range previousAdditions {
		if node != plan.expression {
			g.boundedAdditions[node] = entry
		}
	}
	g.a.backedge = nil
	restore := func() {
		g.provenIntegerSteps, g.boundedAdditions, g.a.backedge = previousProofs, previousAdditions, previousBackedge
	}
	g.a.label(outer)
	loadBound()
	g.load(counter.slot, counter.typ)
	g.a.lsub() // Entry proof: 0 <= counter < bound <= 2^30.
	g.a.iload(g.schedulerBudget)
	g.a.i2l()
	g.a.invoke(0xb8, "java/lang/Math", "min", "(JJ)J", false)
	g.load(counter.slot, counter.typ)
	g.a.ladd()
	// The per-term scratch is unused after the whole-interval proof.
	g.store(plan.term.slot, plan.term.typ)
	g.a.label(inner)
	g.load(counter.slot, counter.typ)
	g.load(plan.term.slot, plan.term.typ)
	g.a.lcmp()
	g.a.ifBranch(0x9c, tail)
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		restore()
		return true, valType{}, err
	}
	g.a.gotoLabel(inner)
	g.a.label(tail)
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

func (g *gen) emitReductionTermGuard(counter binding, plan boundedAddition, term reductionChunkTerm, loadBound func(), slow string) {
	loadOffset := func() {
		if term.counter && term.operator == nil {
			g.a.lconst(0)
		} else if literal := integerLiteralValue(term.value); literal != nil {
			g.a.lconst(literal.Int64())
		} else {
			id := term.value.(*ast.Identifier)
			value, _ := g.privateReductionLocal(id.Name)
			g.load(value.slot, value.typ)
		}
	}
	// L <= 2^62 and 0 <= counter < bound <= 2^30, so all guard
	// arithmetic fits i64 even when the source term itself would overflow.
	loadOffset()
	if term.operator != nil && term.operator.Operator == "-" {
		loadBound()
		g.a.lconst(1)
		g.a.lsub()
		g.load(plan.limit.slot, plan.limit.typ)
		g.a.lsub()
	} else {
		g.a.lconst(0)
		g.load(plan.limit.slot, plan.limit.typ)
		g.a.lsub()
		if term.counter {
			g.load(counter.slot, counter.typ)
			g.a.lsub()
		}
	}
	g.a.lcmp()
	g.a.ifBranch(0x9b, slow)
	loadOffset()
	g.load(plan.limit.slot, plan.limit.typ)
	if term.counter {
		if term.operator != nil && term.operator.Operator == "-" {
			g.load(counter.slot, counter.typ)
			g.a.ladd()
		} else {
			loadBound()
			g.a.lconst(1)
			g.a.lsub()
			g.a.lsub()
		}
	}
	g.a.lcmp()
	g.a.ifBranch(0x9d, slow)
}
