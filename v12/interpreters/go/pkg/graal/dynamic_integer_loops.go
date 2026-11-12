package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanOpenBoundLoop(loop *ast.WhileLoop) {
	condition, ok := loop.Condition.(*ast.BinaryExpression)
	if !ok || condition.Operator != "<" && condition.Operator != ">" {
		return
	}
	left, l := condition.Left.(*ast.Identifier)
	right, r := condition.Right.(*ast.Identifier)
	if !l || !r {
		return
	}
	counter, l := g.lookupBinding(left.Name)
	bound, r := g.lookupBinding(right.Name)
	if l && r && counter.typ.same(longType()) && bound.typ.same(fieldValueType()) {
		g.openLoopBounds[loop] = g.allocSlot(longType())
	}
}

// Expose an invariant primitive bound as a native counted loop. The body still
// sees its original open binding; other bound shapes execute the general loop.
func (g *gen) emitOpenBoundLoop(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	limit, reserved := g.openLoopBounds[loop]
	if !reserved || len(g.a.code) > 8192 {
		return false, valType{}, nil
	}
	nodes := 0
	ast.Walk(g.fn.fn.Body, func(ast.Node) bool { nodes++; return nodes <= 128 })
	if nodes > 128 {
		return false, valType{}, nil
	}
	condition := loop.Condition.(*ast.BinaryExpression)
	op := "+"
	if condition.Operator == ">" {
		op = "-"
	}
	node := g.proveUnitStep(loop.Body, condition.Left, op)
	bound, proven := g.openIntegerSteps[node]
	if !proven {
		return false, valType{}, nil
	}
	counter, found := g.lookupBinding(condition.Left.(*ast.Identifier).Name)
	if !found || g.undefinedSlots[counter.slot] != "" {
		return false, valType{}, nil
	}
	g.zeroLocal(limit)
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	slow, fast, end := g.fresh("open_bound_general"), g.fresh("open_bound_native"), g.fresh("open_bound_end")
	g.load(bound.slot, bound.typ)
	g.a.invoke(0xb8, "able/prog/DynamicIntegerBounds", "signed", "(L"+fieldValueClass+";)Z", false)
	g.a.ifBranch(0x99, slow)
	g.load(bound.slot, bound.typ)
	g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	g.a.checkcast("java/lang/Long")
	g.a.invoke(0xb6, "java/lang/Long", "longValue", "()J", true)
	g.a.invokeDynamicIndex(g.a.pool.profileTargetIndex("able/prog/DynamicIntegerBounds", "identity", "(J)J", false), "(J)J")
	g.store(limit.slot, limit.typ)
	g.a.label(fast)
	g.load(counter.slot, counter.typ)
	g.load(limit.slot, limit.typ)
	g.a.lcmp()
	branch := byte(0x9c)
	if op == "-" {
		branch = 0x9e
	}
	g.a.ifBranch(branch, end)
	previous := g.provenIntegerSteps
	g.provenIntegerSteps = make(map[ast.Node]string, len(previous)+1)
	for n, operation := range previous {
		g.provenIntegerSteps[n] = operation
	}
	g.provenIntegerSteps[node] = op
	err := g.emitOpenBoundBody(loop, asValue, result, fast, end, base)
	g.provenIntegerSteps = previous
	if err != nil {
		return true, valType{}, err
	}
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(slow)
	if err := g.emitCondition(loop.Condition); err != nil {
		return true, valType{}, err
	}
	g.a.ifBranch(0x99, end)
	if err := g.emitOpenBoundBody(loop, asValue, result, slow, end, base); err != nil {
		return true, valType{}, err
	}
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(end)
	if asValue {
		g.load(result.slot, result.typ)
		return true, result.typ, nil
	}
	return true, valType{kind: kindVoid}, nil
}

func (g *gen) emitOpenBoundBody(loop *ast.WhileLoop, asValue bool, result binding, head, end string, base []vinfo) error {
	defer g.enterConditionFacts(loop.Condition)()
	g.loopStack = append(g.loopStack, loopTarget{cont: head, brk: end, valued: asValue, result: result, depth: len(g.ensureStack), prefix: base})
	terminated, err := g.emitStmtList(loop.Body.Body)
	g.endLoop()
	if err != nil {
		return err
	}
	if !terminated {
		g.a.gotoLabel(head)
	}
	return nil
}
