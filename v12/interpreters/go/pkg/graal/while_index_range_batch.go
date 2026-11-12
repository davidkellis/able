package graal

import "able/interpreter-go/pkg/ast"

// A complete low-bit cycle has constant keys when its initial counter is
// aligned. Keep every native store, counter write and polling opportunity.
func (g *gen) emitIndexRangeBatches(plan *indexRangeLoop, loop *ast.WhileLoop, tail string) error {
	key, ok := plan.update.target.Index.(*ast.BinaryExpression)
	if !ok || key.Operator != ".&" || plan.keyUpper == nil {
		return nil
	}
	mask := *plan.keyUpper
	if mask < 1 || mask > 7 || mask&(mask+1) != 0 {
		return nil
	}
	counterExpr := key.Left
	if integerLiteralValue(key.Left) != nil {
		counterExpr = key.Right
	}
	name, ok := counterExpr.(*ast.Identifier)
	if !ok {
		return nil
	}
	counter, ok := g.lookupBinding(name.Name)
	if !ok || counter.slot != plan.counter.slot {
		return nil
	}
	head := g.fresh("index_range_batch")
	g.load(counter.slot, counter.typ)
	g.a.lconst(mask)
	g.a.land()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9a, tail)
	g.a.label(head)
	g.load(counter.slot, counter.typ)
	g.a.lconst(mask + 1)
	g.a.ladd() // Both operands have the entry guard's signed range proof.
	if plan.bound != nil {
		g.load(plan.bound.slot, plan.bound.typ)
	} else {
		condition := loop.Condition.(*ast.BinaryExpression)
		bound := condition.Right
		if condition.Operator == ">" {
			bound = condition.Left
		}
		g.a.lconst(integerLiteralValue(bound).Int64())
	}
	g.a.lcmp()
	g.a.ifBranch(0x9d, tail)
	for lane := int64(0); lane <= mask; lane++ {
		if err := g.emitIndexRangeUpdate(plan, &lane); err != nil {
			return err
		}
		if _, err := g.emitStmt(plan.step); err != nil {
			return err
		}
		if lane < mask && g.a.backedge != nil {
			g.a.backedge()
		}
	}
	g.a.gotoLabel(head)
	return nil
}
