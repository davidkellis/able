package graal

import (
	"able/interpreter-go/pkg/ast"
	"encoding/binary"
)

// A private unit counter starting even alternates known low bits. Preserve the
// real induction variable; expose those bits only to each iteration's reads.
func (g *gen) emitPairedReduction(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	// Three body copies must fit the JVM's short branch offsets. Reserve
	// duplication for small methods and keep large methods on normal lowering.
	nodes := 0
	ast.Walk(g.fn.fn.Body, func(ast.Node) bool { nodes++; return nodes <= 128 })
	if nodes > 128 || len(g.a.code) > 8192 {
		return false, valType{}, nil
	}
	if loop.Body == nil || len(loop.Body.Body) != 2 {
		return false, valType{}, nil
	}
	counter, limit, plans := g.boundedAdditionPlans(loop)
	if len(plans) != 1 || limit == nil || limit.slot != 0 || len(g.fn.params) != 1 || len(g.fn.captureTypes) != 0 {
		return false, valType{}, nil
	}
	plan := plans[0]
	first, ok := loop.Body.Body[0].(*ast.AssignmentExpression)
	if !ok || first.Right != plan.expression {
		return false, valType{}, nil
	}
	step, ok := loop.Body.Body[1].(*ast.AssignmentExpression)
	if !ok {
		return false, valType{}, nil
	}
	name, ok := step.Left.(*ast.Identifier)
	if !ok {
		return false, valType{}, nil
	}
	bound, ok := g.lookupBinding(name.Name)
	if !ok || bound.slot != counter.slot {
		return false, valType{}, nil
	}
	unsafe := false
	ast.Walk(plan.expression.Right, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.RescueExpression, *ast.EnsureExpression, *ast.OrElseExpression, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.BlockExpression, *ast.IfExpression, *ast.MatchExpression:
			unsafe = true
		}
		return !unsafe
	})
	if unsafe {
		return false, valType{}, nil
	}
	base := append([]vinfo(nil), g.a.stack...)
	head, plain, end := g.fresh("paired_reduction"), g.fresh("plain_reduction"), g.fresh("paired_reduction_end")
	g.a.pairedLoops = true
	g.a.invokeDynamicIndex(g.a.pool.loopPolicyCallIndex(), "()Z")
	g.a.ifBranch(0x99, plain)
	g.load(counter.slot, counter.typ)
	g.a.lconst(1)
	g.a.land()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9a, plain)
	emitCondition := func() error {
		if err := g.emitCondition(loop.Condition); err != nil {
			return err
		}
		g.a.ifBranch(0x99, end)
		return nil
	}
	emitIteration := func(odd bool) error {
		g.load(counter.slot, counter.typ)
		if odd {
			g.a.lconst(1)
			g.a.lor()
		} else {
			g.a.lconst(-2)
			g.a.land()
		}
		g.store(plan.term.slot, plan.term.typ)
		previous := g.overlay
		overlay := make(map[string]binding, len(previous)+1)
		for key, value := range previous {
			overlay[key] = value
		}
		overlay[name.Name] = plan.term
		g.overlay = overlay
		err := g.emitAssign(first)
		g.overlay = previous
		if err != nil {
			return err
		}
		return g.emitAssign(step)
	}
	g.a.label(head)
	if err := emitCondition(); err != nil {
		return true, valType{}, err
	}
	leave := g.enterConditionFacts(loop.Condition)
	defer leave()
	if err := emitIteration(false); err != nil {
		return true, valType{}, err
	}
	// The original loop polls before testing the next iteration, including
	// when that test fails. Pairing must retain both polling opportunities.
	if g.a.backedge != nil {
		g.a.backedge()
	}
	if err := emitCondition(); err != nil {
		return true, valType{}, err
	}
	if err := emitIteration(true); err != nil {
		return true, valType{}, err
	}
	g.a.gotoLabel(head)
	g.a.setStack(base)
	g.a.label(plain)
	if err := emitCondition(); err != nil {
		return true, valType{}, err
	}
	if _, err := g.emitStmtList(loop.Body.Body); err != nil {
		return true, valType{}, err
	}
	g.a.gotoLabel(plain)
	g.a.setStack(base)
	g.a.label(end)
	if asValue {
		g.load(result.slot, result.typ)
		return true, result.typ, nil
	}
	return true, valType{kind: kindVoid}, nil
}

func (p *constPool) loopPolicyCallIndex() int {
	ref := p.methodRef(callProfilesClass, "loopPolicy", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.add(15, handle[:], 1)})
	var data [4]byte
	binary.BigEndian.PutUint16(data[:2], uint16(bootstrap))
	binary.BigEndian.PutUint16(data[2:], uint16(p.nameAndType("pair", "()Z")))
	return p.add(18, data[:], 1)
}
