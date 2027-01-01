package graal

import "able/interpreter-go/pkg/ast"

const openAwaitOperand = "$await_operand"

// openAwait is `await(x)` for an open x: whether it is a task or a channel
// shows at run time, and its own method waits. A list of open values has no
// arms to make, as an arm needs the type of its value.
type openAwait struct{ value, receive ast.Expression }

// openAwaitOf gives the calls for an operand of an open type, or nil.
func (g *gen) openAwaitOf(expr *ast.AwaitExpression) *openAwait {
	if _, literal := expr.Expression.(*ast.ArrayLiteral); literal {
		return nil
	}
	if known := g.openAwaits[expr]; known != nil {
		return known
	}
	defer g.withoutValueContext()()
	if typ, err := g.inferType(expr.Expression); err != nil || !g.openFieldReceiver(typ) {
		return nil
	}
	call := func(name string) ast.Expression {
		member := ast.Member(ast.ID(openAwaitOperand), name)
		made := ast.NewFunctionCall(member, nil, nil, false)
		ast.SetSpan(member, expr.Span())
		ast.SetSpan(made, expr.Span())
		return made
	}
	plan := &openAwait{value: call("value"), receive: call("receive")}
	if g.openAwaits == nil {
		g.openAwaits = map[*ast.AwaitExpression]*openAwait{}
	}
	g.openAwaits[expr] = plan
	return plan
}

func (g *gen) withOpenAwaitOperand(slot int) func() {
	saved := g.overlay
	g.overlay = g.withOverlay(openAwaitOperand, binding{slot: slot, typ: dynamicValueType()})
	return func() { g.overlay = saved }
}

func (g *gen) scanOpenAwait(expr *ast.AwaitExpression, plan *openAwait) error {
	if err := g.scanExpr(expr.Expression); err != nil {
		return err
	}
	defer g.withOpenAwaitOperand(0)()
	if err := g.scanExpr(plan.value); err != nil {
		return err
	}
	return g.scanExpr(plan.receive)
}

func (g *gen) emitOpenAwait(expr *ast.AwaitExpression, plan *openAwait) (valType, error) {
	typ, err := g.emitExpected(expr.Expression, dynamicValueType())
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(typ, dynamicValueType(), expr.Expression); err != nil {
		return valType{}, err
	}
	slot := g.storeAwaitObject(fieldValueClass)
	defer g.withOpenAwaitOperand(slot)()
	before := append([]vinfo(nil), g.a.stack...)
	var joined []vinfo
	receives, done := g.fresh("await_receives"), g.fresh("await_open_done")
	g.a.aload(slot)
	g.a.invoke(0xb8, "able/prog/AwaitNativeSupport", "isTask", "(L"+fieldValueClass+";)Z", false)
	g.a.ifBranch(0x99, receives)
	for _, call := range []ast.Expression{plan.value, plan.receive} {
		got, err := g.emitExpr(call)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, dynamicValueType(), expr); err != nil {
			return valType{}, err
		}
		joined = append([]vinfo(nil), g.a.stack...)
		if call == plan.value {
			g.a.gotoLabel(done)
			g.a.setStack(before)
			g.a.label(receives)
		}
	}
	g.a.setStack(joined)
	g.a.label(done)
	return dynamicValueType(), nil
}
