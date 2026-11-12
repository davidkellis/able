package graal

import "able/interpreter-go/pkg/ast"

type loopRemainder struct {
	expression *ast.BinaryExpression
	divisor    int64
	value      binding
}

// The existing private phase proves a zero-start unit counter and excludes
// callbacks or mutation in its value expression. Only native signed i64
// remainder receives this induction rule. Source operands still emit normally.
func (g *gen) planLoopRemainders(loop *ast.WhileLoop, counter string, expression ast.Expression) []*loopRemainder {
	value, found := g.lookupBinding(counter)
	if !found || !value.typ.same(longType()) {
		return nil
	}
	nodes := 0
	ast.Walk(g.fn.fn.Body, func(ast.Node) bool { nodes++; return nodes <= 512 })
	if nodes > 512 {
		return nil
	}
	var plans []*loopRemainder
	ast.Walk(expression, func(node ast.Node) bool {
		if _, annotation := node.(ast.TypeExpression); annotation {
			return false
		}
		binary, ok := node.(*ast.BinaryExpression)
		if !ok || binary.Operator != "%" {
			return true
		}
		id, named := binary.Left.(*ast.Identifier)
		constant, literal := binary.Right.(*ast.IntegerLiteral)
		if !named || id.Name != counter || !literal || constant.Value == nil || !constant.Value.IsInt64() {
			return true
		}
		divisor := constant.Value.Int64()
		if divisor <= 0 || divisor&(divisor-1) == 0 {
			return true
		} // Bit masks already handle powers of two.
		typ, err := g.inferType(binary)
		if err != nil || !typ.same(longType()) {
			return true
		}
		if _, _, found, err := g.protocolBinary(binary); found || err != nil {
			return true
		}
		plans = append(plans, &loopRemainder{expression: binary, divisor: divisor})
		return true
	})
	if len(plans) > 8 {
		return nil
	}
	for _, plan := range plans {
		plan.value = g.allocSlot(longType())
	}
	return plans
}

func (g *gen) emitLoopRemainder(expr *ast.BinaryExpression, left, right, result valType) (valType, bool, error) {
	value, found := g.loopRemainders[expr]
	if !found || !left.same(longType()) || !result.same(longType()) {
		return valType{}, false, nil
	}
	for index, operand := range []ast.Expression{expr.Left, expr.Right} {
		typ := left
		if index == 1 {
			typ = right
		}
		if _, err := g.emitExpected(operand, typ); err != nil {
			return valType{}, true, err
		}
		g.a.popLong()
	}
	g.load(value.slot, value.typ)
	return result, true, nil
}

// Cached remainders are private compiler state. Every original condition,
// element operation, counter assignment and scheduler backedge is retained.
func (g *gen) emitRemainderLoop(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	if g.arrayReserves == nil {
		return false, valType{}, nil
	}
	plan := g.arrayReserves.loops[loop]
	if plan == nil || !plan.active || plan.owner != g.fn || len(plan.remainders) == 0 {
		return false, valType{}, nil
	}
	a := g.a
	base := append([]vinfo(nil), a.stack...)
	slow, head, end := g.fresh("remainder_original"), g.fresh("remainder_induction"), g.fresh("remainder_done")
	a.iload(plan.reserved)
	a.ifBranch(0x99, slow)
	previous := g.loopRemainders
	active := make(map[*ast.BinaryExpression]binding, len(previous)+len(plan.remainders))
	for expr, value := range previous {
		active[expr] = value
	}
	for _, mod := range plan.remainders {
		a.lconst(0)
		g.store(mod.value.slot, mod.value.typ)
		active[mod.expression] = mod.value
	}
	g.loopRemainders = active
	defer func() { g.loopRemainders = previous }()
	a.label(head)
	if err := g.emitCondition(loop.Condition); err != nil {
		return true, valType{}, err
	}
	a.ifBranch(0x99, end)
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		return true, valType{}, err
	}
	for _, mod := range plan.remainders {
		done := g.fresh("remainder_incremented")
		g.load(mod.value.slot, mod.value.typ)
		a.lconst(1)
		a.ladd()
		g.store(mod.value.slot, mod.value.typ)
		g.load(mod.value.slot, mod.value.typ)
		a.lconst(mod.divisor)
		a.lcmp()
		a.ifBranch(0x9a, done)
		a.lconst(0)
		g.store(mod.value.slot, mod.value.typ)
		a.label(done)
	}
	a.gotoLabel(head)
	g.loopRemainders = previous
	a.setStack(base)
	a.label(slow)
	if err := g.emitCondition(loop.Condition); err != nil {
		return true, valType{}, err
	}
	a.ifBranch(0x99, end)
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		return true, valType{}, err
	}
	a.gotoLabel(slow)
	a.setStack(base)
	a.label(end)
	if asValue {
		g.load(result.slot, result.typ)
		return true, result.typ, nil
	}
	return true, valType{kind: kindVoid}, nil
}
