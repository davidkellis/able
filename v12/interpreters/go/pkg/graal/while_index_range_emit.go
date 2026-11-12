package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitIndexRangeLoop(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	plan := g.whileIndexRanges[loop]
	if plan == nil || len(g.a.code) > 8192 {
		return false, valType{}, nil
	}
	nodes := 0
	ast.Walk(g.fn.fn.Body, func(ast.Node) bool { nodes++; return nodes <= 128 })
	if nodes > 128 {
		return false, valType{}, nil
	}
	update, step, counter, bound, ok := g.indexRangeLoopProof(loop)
	if !ok {
		return false, valType{}, nil
	}
	plan.update, plan.step, plan.counter, plan.bound = update, step, counter, bound
	id := update.target.Object.(*ast.Identifier)
	plan.receiver, _ = g.privateIndexRangeLocal(id.Name)
	plan.keyUpper = indexRangeKeyUpper(update.target.Index)
	for _, local := range []binding{plan.storage, plan.data, plan.length, plan.key32, plan.term} {
		g.zeroLocal(local)
	}
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	fast, slow, end := g.fresh("index_range"), g.fresh("index_checked"), g.fresh("index_range_done")
	g.load(plan.receiver.slot, plan.receiver.typ)
	g.load(counter.slot, counter.typ)
	if bound != nil {
		g.load(bound.slot, bound.typ)
	} else {
		condition := loop.Condition.(*ast.BinaryExpression)
		value := condition.Right
		if condition.Operator == ">" {
			value = condition.Left
		}
		g.a.lconst(integerLiteralValue(value).Int64())
	}
	g.a.invoke(0xb8, indexRangesClass, "probe", "(L"+fieldValueClass+";JJ)L"+indexRangesClass+";", false)
	g.store(plan.storage.slot, plan.storage.typ)
	g.load(plan.storage.slot, plan.storage.typ)
	g.a.ifNull(slow)
	g.load(plan.storage.slot, plan.storage.typ)
	g.a.getfield(indexRangesClass, "data", "[J")
	g.store(plan.data.slot, plan.data.typ)
	g.load(plan.storage.slot, plan.storage.typ)
	g.a.getfield(indexRangesClass, "length", "I")
	g.store(plan.length.slot, plan.length.typ)
	// Keep the logical/physical bound relation visible beside the JVM accesses.
	g.load(plan.length.slot, plan.length.typ)
	g.load(plan.data.slot, plan.data.typ)
	g.a.arraylength()
	g.a.ifIcmp(0xa3, slow)
	if plan.keyUpper != nil {
		g.load(plan.length.slot, plan.length.typ)
		g.a.iconst(int(*plan.keyUpper))
		g.a.ifIcmp(0xa4, slow)
		g.load(plan.data.slot, plan.data.typ)
		g.a.arraylength()
		g.a.iconst(int(*plan.keyUpper))
		g.a.ifIcmp(0xa4, slow)
	}
	if err := g.emitIndexRangeBatches(plan, loop, fast); err != nil {
		return true, valType{}, err
	}
	g.a.label(fast)
	if err := g.emitCondition(loop.Condition); err != nil {
		return true, valType{}, err
	}
	g.a.ifBranch(0x99, end)
	if err := g.emitIndexRangeUpdate(plan, nil); err != nil {
		return true, valType{}, err
	}
	if _, err := g.emitStmt(step); err != nil {
		return true, valType{}, err
	}
	g.a.gotoLabel(fast)
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), locals...)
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
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(end)
	if asValue {
		g.load(result.slot, result.typ)
		return true, result.typ, nil
	}
	return true, valType{kind: kindVoid}, nil
}

func (g *gen) emitIndexRangeUpdate(plan *indexRangeLoop, knownKey *int64) error {
	if value := integerLiteralValue(plan.update.rhs); value != nil {
		g.a.lconst(value.Int64())
	} else {
		g.load(plan.counter.slot, plan.counter.typ)
	}
	g.store(plan.term.slot, plan.term.typ)
	if knownKey != nil {
		g.a.iconst(int(*knownKey))
		g.store(plan.key32.slot, plan.key32.typ)
	} else {
		key := plan.update.target.Index
		if value := integerLiteralValue(key); value != nil && untypedInteger(key) {
			g.a.lconst(value.Int64())
		} else {
			leave := g.withoutValueContext()
			got, err := g.emitExpr(key)
			leave()
			if err != nil {
				return err
			}
			if err := g.coerce(got, longType(), key); err != nil {
				return err
			}
		}
		g.a.l2i()
		g.store(plan.key32.slot, plan.key32.typ)
	}
	g.load(plan.data.slot, plan.data.typ)
	g.load(plan.key32.slot, plan.key32.typ)
	g.load(plan.data.slot, plan.data.typ)
	g.load(plan.key32.slot, plan.key32.typ)
	g.a.xaload(0x2f, longType().vinfo())
	g.load(plan.term.slot, plan.term.typ)
	g.a.ladd()
	g.a.xastore(0x50, longType().vinfo())
	return nil
}
