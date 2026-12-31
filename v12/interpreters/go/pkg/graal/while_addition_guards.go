package graal

import "able/interpreter-go/pkg/ast"

const (
	reductionIterations = int64(1) << 30
	reductionInitialMin = -int64(1) << 62
	reductionInitialMax = int64(1)<<62 - 1
	reductionTermMin    = -int64(1) << 32
	reductionTermMax    = int64(1)<<32 - 1
)

type boundedAddition struct {
	expression *ast.BinaryExpression
	name       string
	sum        binding
	fast       binding
	term       binding
	limit      binding
}

// Reserve real locals during scanning, before scratch/frame layout is fixed.
// The semantic proof waits until emission, when captures and scopes are known.
func (g *gen) scanWhileAdditions(loop *ast.WhileLoop) {
	condition, ok := loop.Condition.(*ast.BinaryExpression)
	if !ok || condition.Operator != "<" && condition.Operator != ">" {
		return
	}
	counterExpr := condition.Left
	if condition.Operator == ">" {
		counterExpr = condition.Right
	}
	counter, ok := counterExpr.(*ast.Identifier)
	if !ok {
		return
	}
	for _, statement := range loop.Body.Body {
		name, expr, _ := linearAssignmentBinary(statement)
		if name == nil || name.Name == counter.Name || expr.Operator != "+" {
			continue
		}
		sum, ok := g.lookupBinding(name.Name)
		if !ok || !sum.typ.same(longType()) || sum.slot < 0 {
			continue
		}
		g.whileAdditions[loop] = append(g.whileAdditions[loop], boundedAddition{
			expression: expr, name: name.Name, sum: sum,
			fast: g.allocSlot(boolType()), term: g.allocSlot(longType()),
			limit: g.allocSlot(longType()),
		})
	}
}

// A private unit counter and invariant bound limit the number of additions.
// The invocation's term limit reserves at most 2^62 of total prefix movement
// around an initial sum in [-2^62,2^62-1].
func (g *gen) enterWhileAdditionGuards(loop *ast.WhileLoop) func() {
	previous := g.boundedAdditions
	leave := func() { g.boundedAdditions = previous }
	if len(g.whileAdditions[loop]) == 0 {
		return leave
	}
	counter, bound, plans := g.boundedAdditionPlans(loop)
	if len(plans) == 0 {
		return leave
	}
	g.boundedAdditions = make(map[ast.Node]boundedAddition, len(previous)+len(plans))
	for node, old := range previous {
		g.boundedAdditions[node] = old
	}
	for _, plan := range plans {
		g.boundedAdditions[plan.expression] = plan
		g.initializeReductionGuard(plan, counter, bound, loop)
	}
	return leave
}

func (g *gen) boundedAdditionPlans(loop *ast.WhileLoop) (binding, *binding, []boundedAddition) {
	counter, bound, writes, ok := g.boundedAdditionLoop(loop)
	if !ok {
		return binding{}, nil, nil
	}
	var plans []boundedAddition
	for _, plan := range g.whileAdditions[loop] {
		sum, ok := g.privateReductionLocal(plan.name)
		if ok && sum.slot == plan.sum.slot && writes[plan.name] == 1 &&
			sum.slot != counter.slot && (bound == nil || sum.slot != bound.slot) {
			plans = append(plans, plan)
		}
	}
	return counter, bound, plans
}

func (g *gen) privateReductionLocal(name string) (binding, bool) {
	value, ok := g.lookupBinding(name)
	if !ok || value.slot < 0 || !value.typ.same(longType()) {
		return binding{}, false
	}
	_, captured := g.cellSlot(value.slot)
	return value, !captured
}

func (g *gen) boundedAdditionLoop(loop *ast.WhileLoop) (binding, *binding, map[string]int, bool) {
	condition, ok := loop.Condition.(*ast.BinaryExpression)
	if !ok {
		return binding{}, nil, nil, false
	}
	var counterExpr, boundExpr ast.Expression
	switch condition.Operator {
	case "<":
		counterExpr, boundExpr = condition.Left, condition.Right
	case ">":
		counterExpr, boundExpr = condition.Right, condition.Left
	default:
		return binding{}, nil, nil, false
	}
	id, ok := counterExpr.(*ast.Identifier)
	if !ok {
		return binding{}, nil, nil, false
	}
	if step, _ := g.proveBoundedStep(loop.Body, counterExpr, boundExpr, "+"); step == nil {
		return binding{}, nil, nil, false
	}
	counter, ok := g.privateReductionLocal(id.Name)
	if !ok {
		return binding{}, nil, nil, false
	}
	privateNames := []string{id.Name}
	if bound, ok := boundExpr.(*ast.Identifier); ok {
		privateNames = append(privateNames, bound.Name)
	}
	for _, plan := range g.whileAdditions[loop] {
		privateNames = append(privateNames, plan.name)
	}
	writes, barrier := map[string]int{}, false
	ast.Walk(loop.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression:
			barrier = barrier || deferredMentionsLoopBindings(node, privateNames...)
			return false
		case *ast.IteratorLiteral, *ast.SpawnExpression,
			*ast.ContinueStatement, *ast.ForLoop, *ast.WhileLoop, *ast.LoopExpression:
			barrier = true
			return false
		}
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			ast.Walk(assignment.Left, func(node ast.Node) bool {
				if id, ok := node.(*ast.Identifier); ok {
					writes[id.Name]++
				}
				return true
			})
		}
		return true
	})
	if barrier || writes[id.Name] != 1 {
		return binding{}, nil, nil, false
	}
	if literal := integerLiteralValue(boundExpr); literal != nil && literal.IsInt64() {
		return counter, nil, writes, true
	}
	id, ok = boundExpr.(*ast.Identifier)
	if !ok || writes[id.Name] != 0 {
		return binding{}, nil, nil, false
	}
	bound, ok := g.privateReductionLocal(id.Name)
	if !ok || bound.slot == counter.slot {
		return binding{}, nil, nil, false
	}
	return counter, &bound, writes, true
}

func (g *gen) initializeReductionGuard(plan boundedAddition, counter binding, bound *binding, loop *ast.WhileLoop) {
	slow, ready := g.fresh("reduction_checked"), g.fresh("reduction_ready")
	g.a.iconst(0)
	g.store(plan.fast.slot, plan.fast.typ)
	g.a.lconst(0)
	g.store(plan.limit.slot, plan.limit.typ)
	g.load(counter.slot, counter.typ)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, slow)
	loadBound := func() {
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
	}
	loadBound()
	g.a.lconst(reductionIterations)
	g.a.lcmp()
	g.a.ifBranch(0x9d, slow)
	loadBound()
	g.load(counter.slot, counter.typ)
	g.a.lcmp()
	g.a.ifBranch(0x9e, slow)
	g.load(plan.sum.slot, plan.sum.typ)
	g.a.lconst(reductionInitialMin)
	g.a.lcmp()
	g.a.ifBranch(0x9b, slow)
	g.load(plan.sum.slot, plan.sum.typ)
	g.a.lconst(reductionInitialMax)
	g.a.lcmp()
	g.a.ifBranch(0x9d, slow)
	// At most C=bound-counter updates remain. Rounding C up to a power of
	// two gives L=2^(62-ceil(log2(C))), so every prefix has magnitude budget
	// C*L <= 2^62. All arithmetic here follows the guards above.
	g.a.lconst(1)
	loadBound()
	g.load(counter.slot, counter.typ)
	g.a.lsub()
	g.a.lconst(1)
	g.a.lsub()
	g.a.invoke(0xb8, "java/lang/Long", "numberOfLeadingZeros", "(J)I", false)
	g.a.iconst(2)
	g.a.isub()
	g.a.lshl()
	g.store(plan.limit.slot, plan.limit.typ)
	g.a.iconst(1)
	g.store(plan.fast.slot, plan.fast.typ)
	g.a.gotoLabel(ready)
	g.a.label(slow)
	g.a.label(ready)
}

// Operands are already evaluated in source order. An out-of-range term switches
// permanently to ordinary checked arithmetic before committing that addition.
func (g *gen) emitBoundedAddition(plan boundedAddition) {
	g.store(plan.term.slot, plan.term.typ)
	base := append([]vinfo(nil), g.a.stack...)
	checked, disable, done := g.fresh("reduction_exact"), g.fresh("reduction_disable"), g.fresh("reduction_added")
	g.load(plan.fast.slot, plan.fast.typ)
	g.a.ifBranch(0x99, checked)
	g.load(plan.term.slot, plan.term.typ)
	g.load(plan.limit.slot, plan.limit.typ)
	g.a.ladd()
	g.load(plan.limit.slot, plan.limit.typ)
	g.a.iconst(1)
	g.a.lshl()
	// Wrapping the offset is intentional: this unsigned interval recognizes
	// exactly [-L,L], including when its width is the unsigned value 2^63.
	g.a.invoke(0xb8, "java/lang/Long", "compareUnsigned", "(JJ)I", false)
	g.a.ifBranch(0x9d, disable)
	g.load(plan.term.slot, plan.term.typ)
	g.a.ladd()
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(base)
	g.a.label(disable)
	g.a.iconst(0)
	g.store(plan.fast.slot, plan.fast.typ)
	g.a.label(checked)
	g.load(plan.term.slot, plan.term.typ)
	g.a.invoke(0xb8, "java/lang/Math", "addExact", "(JJ)J", false)
	g.a.setStack(result)
	g.a.label(done)
}
