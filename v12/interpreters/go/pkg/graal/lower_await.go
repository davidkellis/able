package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) futureMethodType(obj valType, name string, at ast.Node) (valType, error) {
	if name == "status" {
		return futureStatusType(), nil
	}
	if name == "cancel" {
		return valType{kind: kindVoid}, nil
	}
	if name != "value" {
		return valType{}, g.fail(at, "a task has no method '%s'%s", name, taskHint(obj))
	}
	return futureValueType(obj.futureResult()), nil
}

func (g *gen) emitFutureMethod(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	if name == "status" && len(args) == 0 {
		return g.emitFutureStatus(at)
	}
	if name == "cancel" && len(args) == 0 {
		g.a.iconst(1)
		g.a.invoke(0xb6, futureClass, "cancel", "(Z)Z", true)
		g.a.popInt()
		return valType{kind: kindVoid}, nil
	}
	if name != "value" || len(args) != 0 {
		return valType{}, g.fail(at, "future method %s is not lowered yet", name)
	}
	return g.emitFutureValue(obj.futureResult())
}

func (g *gen) emitAwait(expr *ast.AwaitExpression) (valType, error) {
	// Arm collection temporaries die with this expression. A surrounding loop
	// or conditional may skip it, so later joins cannot require those locals.
	localCount := len(g.a.locals)
	defer func() { g.a.locals = g.a.locals[:localCount] }()
	if open := g.openAwaitOf(expr); open != nil {
		return g.emitOpenAwait(expr, open)
	}
	typ, found, err := g.emitSourceAwait(expr)
	if !found && err == nil {
		err = g.awaitOperandFailure(expr)
	}
	return typ, err
}

func (g *gen) awaitOperandFailure(expr *ast.AwaitExpression) error {
	typ, err := g.inferType(expr.Expression)
	if err != nil {
		return err
	}
	return g.fail(expr, "await takes a task, a channel, another Awaitable value or a list of these (got %s)", typ)
}

type awaitArmSpec struct {
	kind     int
	carrier  ast.Expression
	payload  ast.Expression
	callback ast.Expression
}

func (g *gen) awaitArm(element ast.Expression) (awaitArmSpec, error) {
	if lambda, ok, err := g.defaultCallback(element); ok || err != nil {
		return awaitArmSpec{kind: 1, callback: lambda}, err
	}
	call, ok := element.(*ast.FunctionCall)
	if !ok {
		return awaitArmSpec{carrier: element}, nil
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return awaitArmSpec{carrier: element}, nil
	}
	member, _ := mem.Member.(*ast.Identifier)
	obj, _ := mem.Object.(*ast.Identifier)
	if member == nil {
		return awaitArmSpec{}, g.fail(element, "await needs a spawn handle")
	}
	if g.ambientAwaitObject(obj) && (member.Name == "sleep" || member.Name == "sleep_ms") {
		if len(call.Arguments) != 2 {
			return awaitArmSpec{}, g.fail(call, "Await.sleep needs a duration and a callback")
		}
		lambda := call.Arguments[1]
		return awaitArmSpec{kind: 5, payload: call.Arguments[0], callback: lambda}, nil
	}
	switch member.Name {
	case "await_lock":
		if typ, err := g.inferType(mem.Object); err != nil || typ.kind != kindMutex {
			return awaitArmSpec{carrier: element}, err
		}
		lambda, err := g.armLambda(call, 1)
		if err != nil {
			return awaitArmSpec{}, err
		}
		return awaitArmSpec{kind: 4, carrier: mem.Object, callback: lambda}, nil
	default:
		return awaitArmSpec{carrier: element}, nil
	}
}

func (g *gen) armLambda(call *ast.FunctionCall, count int) (ast.Expression, error) {
	if len(call.Arguments) != count {
		return nil, g.fail(call, "this await arm needs a callback")
	}
	return call.Arguments[count-1], nil
}

func (g *gen) emitArmRef(expr ast.Expression) error {
	if expr == nil {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		return nil
	}
	typ, err := g.emitExpr(expr)
	if err != nil {
		return err
	}
	g.box(typ)
	return nil
}

func (a *assembler) putstatic(class, name, desc string) {
	want := singleFieldType(desc)
	a.pop(want.kind)
	a.insnIndex(0xb3, a.pool.fieldRef(class, name, desc))
}

func (g *gen) ambientAwaitObject(obj *ast.Identifier) bool {
	if obj == nil || obj.Name != "Await" || g.structs[obj.Name] != nil || g.fns[obj.Name] != nil || g.generics[obj.Name] != nil || g.aliases[obj.Name] != nil {
		return false
	}
	_, bound := g.lookupBinding(obj.Name)
	return !bound
}

func (g *gen) defaultCallback(element ast.Expression) (ast.Expression, bool, error) {
	call, ok := element.(*ast.FunctionCall)
	if !ok {
		return nil, false, nil
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return nil, false, nil
	}
	obj, _ := mem.Object.(*ast.Identifier)
	member, _ := mem.Member.(*ast.Identifier)
	if !g.ambientAwaitObject(obj) || member == nil || member.Name != "default" {
		return nil, false, nil
	}
	if len(call.Arguments) != 1 {
		return nil, false, g.fail(call, "Await.default needs a zero-argument function")
	}
	return call.Arguments[0], true, nil
}
