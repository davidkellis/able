package graal

import "able/interpreter-go/pkg/ast"

type wideEuclidPlan struct {
	x, y      binding
	xName     string
	yName     string
	left      binding
	right     binding
	remainder binding
}

// Version the closed primitive recurrence x,y = y,x%y. The guarded version
// keeps nonnegative signed-limb values in native locals; every other input
// executes the original checked 128-bit loop.
func (g *gen) planWideEuclid(loop *ast.LoopExpression) *wideEuclidPlan {
	if len(loop.Body.Body) != 4 || g.fn == nil || g.fn.fn == nil {
		return nil
	}
	guard, ok := loop.Body.Body[0].(*ast.IfExpression)
	if !ok || guard.IfBody == nil || len(guard.IfBody.Body) != 1 || guard.ElseBody != nil || len(guard.ElseIfClauses) != 0 {
		return nil
	}
	stop, ok := guard.IfBody.Body[0].(*ast.BreakStatement)
	if !ok || stop.Value != nil {
		return nil
	}
	condition, ok := guard.IfCondition.(*ast.BinaryExpression)
	if !ok || condition.Operator != "==" {
		return nil
	}
	var checked *ast.Identifier
	for _, pair := range [][2]ast.Expression{{condition.Left, condition.Right}, {condition.Right, condition.Left}} {
		if zero := integerLiteralValue(pair[1]); zero != nil && zero.Sign() == 0 {
			checked, _ = pair[0].(*ast.Identifier)
		}
	}
	if checked == nil {
		return nil
	}
	step, ok := loop.Body.Body[1].(*ast.AssignmentExpression)
	if !ok || step.Operator != ast.AssignmentDeclare {
		return nil
	}
	temporary, ok := step.Left.(*ast.Identifier)
	if !ok || temporary.Name == "_" {
		return nil
	}
	remainder, ok := step.Right.(*ast.BinaryExpression)
	if !ok || remainder.Operator != "%" {
		return nil
	}
	x, xOK := remainder.Left.(*ast.Identifier)
	y, yOK := remainder.Right.(*ast.Identifier)
	if !xOK || !yOK || x.Name == y.Name || checked.Name != y.Name ||
		!wideEuclidMove(loop.Body.Body[2], x.Name, y.Name) || !wideEuclidMove(loop.Body.Body[3], y.Name, temporary.Name) {
		return nil
	}
	left, leftOK := g.lookupBinding(x.Name)
	right, rightOK := g.lookupBinding(y.Name)
	if !leftOK || !rightOK || left.slot < 0 || right.slot < 0 || left.typ.kind != kindWide || !left.typ.same(right.typ) {
		return nil
	}
	// A handler or escaping lexical cell could observe an intermediate value
	// when a scheduler poll transfers control. Keep those loops unchanged.
	observable := false
	ast.Walk(g.fn.fn.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral,
			*ast.RescueExpression, *ast.EnsureExpression:
			observable = true
		}
		return !observable
	})
	if observable {
		return nil
	}
	return &wideEuclidPlan{x: left, y: right, xName: x.Name, yName: y.Name,
		left: g.allocSlot(longType()), right: g.allocSlot(longType()), remainder: g.allocSlot(longType())}
}

func wideEuclidMove(statement ast.Statement, target, source string) bool {
	assignment, ok := statement.(*ast.AssignmentExpression)
	if !ok || assignment.Operator != ast.AssignmentAssign {
		return false
	}
	left, leftOK := assignment.Left.(*ast.Identifier)
	right, rightOK := assignment.Right.(*ast.Identifier)
	return leftOK && rightOK && left.Name == target && right.Name == source
}

func (g *gen) canEmitWideEuclid(plan *wideEuclidPlan) bool {
	if plan == nil || len(g.ensureStack) != 0 || g.handling {
		return false
	}
	for _, item := range []struct {
		name  string
		value binding
	}{{plan.xName, plan.x}, {plan.yName, plan.y}} {
		value, ok := g.lookupBinding(item.name)
		_, captured := g.cellSlot(item.value.slot)
		if !ok || value.slot != item.value.slot || !value.typ.same(item.value.typ) || captured || g.undefinedSlots[value.slot] != "" {
			return false
		}
	}
	return true
}

func (g *gen) emitWideEuclid(loop *ast.LoopExpression, asValue bool, info loopInfo) (valType, error) {
	plan := info.euclid
	base := append([]vinfo(nil), g.a.stack...)
	slow, done := g.fresh("wide_euclid_checked"), g.fresh("wide_euclid_done")
	for _, value := range []binding{plan.x, plan.y} {
		g.load(value.slot, value.typ)
		g.a.getfield(wideClass, "high", "J")
	}
	g.a.lor()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9a, slow)
	for index, value := range []binding{plan.x, plan.y} {
		g.load(value.slot, value.typ)
		g.a.getfield(wideClass, "low", "J")
		local := []binding{plan.left, plan.right}[index]
		g.store(local.slot, local.typ)
	}
	g.load(plan.left.slot, plan.left.typ)
	g.load(plan.right.slot, plan.right.typ)
	g.a.lor()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, slow)
	head, finished := g.fresh("wide_euclid_limb"), g.fresh("wide_euclid_limb_end")
	g.a.label(head)
	g.load(plan.right.slot, plan.right.typ)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, finished)
	regular, ready := g.fresh("wide_euclid_remainder"), g.fresh("wide_euclid_remainder_ready")
	g.load(plan.right.slot, plan.right.typ)
	g.a.lconst(1)
	g.a.lcmp()
	g.a.ifBranch(0x9a, regular)
	g.a.lconst(0)
	g.store(plan.remainder.slot, plan.remainder.typ)
	g.a.gotoLabel(ready)
	g.a.setStack(base)
	g.a.label(regular)
	g.load(plan.left.slot, plan.left.typ)
	g.load(plan.right.slot, plan.right.typ)
	g.a.lrem()
	g.store(plan.remainder.slot, plan.remainder.typ)
	g.a.label(ready)
	g.load(plan.right.slot, plan.right.typ)
	g.store(plan.left.slot, plan.left.typ)
	g.load(plan.remainder.slot, plan.remainder.typ)
	g.store(plan.right.slot, plan.right.typ)
	g.a.gotoLabel(head) // The assembler retains the ordinary scheduler poll.
	g.a.setStack(base)
	g.a.label(finished)
	for index, value := range []binding{plan.x, plan.y} {
		g.a.newObject(wideClass)
		g.a.dup()
		g.a.lconst(0)
		local := []binding{plan.left, plan.right}[index]
		g.load(local.slot, local.typ)
		g.a.invoke(0xb7, wideClass, "<init>", "(JJ)V", true)
		g.store(value.slot, value.typ)
	}
	if asValue {
		g.emitUnit()
	}
	g.a.gotoLabel(done)
	g.a.setStack(base)
	g.a.label(slow)
	typ, err := g.emitPlainLoop(loop, asValue, info)
	if err != nil {
		return valType{}, err
	}
	stack := append([]vinfo(nil), base...)
	if asValue {
		stack = append(stack, typ.vinfo())
	}
	g.a.setStack(stack)
	g.a.label(done)
	return typ, nil
}
