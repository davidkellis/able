package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const awaitClass = "able/prog/Await"

func (g *gen) emitHandle(expr ast.Expression) (valType, error) {
	prev := g.rawFuture
	g.rawFuture = true
	typ, err := g.emitExpr(expr)
	g.rawFuture = prev
	return typ, err
}

func (g *gen) inferHandleType(expr ast.Expression) (valType, error) {
	prev := g.rawFuture
	g.rawFuture = true
	typ, err := g.inferType(expr)
	g.rawFuture = prev
	return typ, err
}

func (g *gen) futureMethodType(obj valType, name string, at ast.Node) (valType, error) {
	if name == "status" {
		return futureStatusType(), nil
	}
	if name == "cancel" {
		return valType{kind: kindVoid}, nil
	}
	if name != "value" {
		return valType{}, g.fail(at, "future method %s is not lowered yet", name)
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
	if typ, found, err := g.emitSourceAwait(expr); found || err != nil {
		return typ, err
	}
	resultType, err := g.awaitResultType(expr)
	if err != nil {
		return valType{}, err
	}
	list, ok := expr.Expression.(*ast.ArrayLiteral)
	if !ok || len(list.Elements) == 0 {
		return valType{}, g.fail(expr, "await needs a list of spawn handles")
	}
	arms := "[L" + armClass + ";"
	g.a.iconst(len(list.Elements))
	g.a.anewarray(armClass)
	slot := g.totalSlots
	g.totalSlots++
	g.a.growLocals(g.totalSlots)
	g.a.astore(slot, arms)
	defaults := 0
	for i, element := range list.Elements {
		spec, err := g.awaitArm(element)
		if err != nil {
			return valType{}, err
		}
		if spec.kind == 1 {
			defaults++
			if defaults > 1 {
				return valType{}, g.fail(element, "await accepts at most one default arm")
			}
		}
		carrier, payload, callback, err := g.emitAwaitArmValues(spec)
		if err != nil {
			return valType{}, err
		}
		g.a.aload(slot)
		g.a.iconst(i)
		g.a.newObject(armClass)
		g.a.dup()
		g.a.iconst(spec.kind)
		g.a.aload(carrier)
		g.a.aload(payload)
		g.a.aload(callback)
		g.a.invoke(0xb7, armClass, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V", true)
		g.a.xastore(0x53, vinfo{kind: vtObject, class: armClass})
	}
	return g.emitKernelOperation(func() (valType, error) {
		g.a.aload(slot)
		g.a.invoke(0xb8, awaitClass, "choose", "("+arms+")Ljava/lang/Object;", false)
		g.unbox(resultType)
		return resultType, nil
	})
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
	case "await_receive":
		if typ, err := g.inferHandleType(mem.Object); err != nil || typ.kind != kindChannel {
			return awaitArmSpec{carrier: element}, err
		}
		lambda, err := g.armLambda(call, 1)
		if err != nil {
			return awaitArmSpec{}, err
		}
		return awaitArmSpec{kind: 2, carrier: mem.Object, callback: lambda}, nil
	case "await_send":
		if typ, err := g.inferHandleType(mem.Object); err != nil || typ.kind != kindChannel {
			return awaitArmSpec{carrier: element}, err
		}
		if len(call.Arguments) != 2 {
			return awaitArmSpec{}, g.fail(call, "await_send needs a value and a callback")
		}
		lambda := call.Arguments[1]
		return awaitArmSpec{kind: 3, carrier: mem.Object, payload: call.Arguments[0], callback: lambda}, nil
	case "await_lock":
		if typ, err := g.inferHandleType(mem.Object); err != nil || typ.kind != kindMutex {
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

func (g *gen) emitSleepDeadline(expr ast.Expression) error {
	g.a.invoke(0xb8, "java/lang/System", "currentTimeMillis", "()J", false)
	typ, err := g.emitExpr(expr)
	if err != nil {
		return err
	}
	if typ.kind != kindLong {
		return g.fail(expr, "Await.sleep duration must be i64 milliseconds")
	}
	g.a.dup2()
	g.a.lconst(0)
	g.a.lcmp()
	keep := g.fresh("sleepms")
	g.a.ifBranch(0x9c, keep)
	g.a.popLong()
	g.a.lconst(0)
	g.a.label(keep)
	g.a.ladd()
	g.a.invoke(0xb8, "java/lang/Long", "valueOf", "(J)Ljava/lang/Long;", false)
	return nil
}

func (g *gen) emitArmRef(expr ast.Expression, future bool) error {
	if expr == nil {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		return nil
	}
	var typ valType
	var err error
	if future {
		typ, err = g.emitHandle(expr)
	} else {
		typ, err = g.emitExpr(expr)
	}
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

func (a *assembler) irem() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x70)
	a.push(vinfo{kind: vtInt})
}

func emitAwaitClass() ([]byte, error) {
	pool := newConstPool()
	cursor := "Ljava/util/concurrent/atomic/AtomicInteger;"
	init, err := emitAwaitInit(pool, cursor)
	if err != nil {
		return nil, err
	}
	choose, err := emitAwaitChoose(pool, cursor)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:   awaitClass,
		super:  "java/lang/Object",
		access: 0x0031,
		fields: []fieldInfo{{
			access: 0x000a,
			name:   "cursor",
			desc:   cursor,
		}},
		methods: []methodInfo{init, choose},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitAwaitInit(pool *constPool, cursor string) (methodInfo, error) {
	a := newAssembler(pool)
	a.newObject("java/util/concurrent/atomic/AtomicInteger")
	a.dup()
	a.invoke(0xb7, "java/util/concurrent/atomic/AtomicInteger", "<init>", "()V", true)
	a.putstatic(awaitClass, "cursor", cursor)
	a.retV()
	return a.finish(0x0008, "<clinit>", "()V")
}

func emitAwaitChoose(pool *constPool, cursor string) (methodInfo, error) {
	a := newAssembler(pool)
	arms := "[L" + armClass + ";"
	a.noteLocal(0, vinfo{kind: vtObject, class: arms})
	a.growLocals(7)
	a.iconst(0)
	a.istore(1)
	a.iconst(0)
	a.istore(2)
	a.iconst(0)
	a.istore(3)
	a.aload(0)
	a.iconst(0)
	a.xaload(0x32, vinfo{kind: vtObject, class: armClass})
	a.astore(4, armClass)
	a.label("loop")
	a.aload(0)
	a.arraylength()
	a.istore(1)
	a.iconst(0)
	a.istore(2)
	a.iconst(0)
	a.istore(3)
	a.label("scan")
	a.iload(3)
	a.iload(1)
	a.ifIcmp(0xa2, "counted")
	a.aload(0)
	a.iload(3)
	a.xaload(0x32, vinfo{kind: vtObject, class: armClass})
	a.invoke(0xb6, armClass, "isReady", "()Z", true)
	a.ifBranch(0x99, "next")
	a.iload(2)
	a.iconst(1)
	a.iadd()
	a.istore(2)
	a.label("next")
	a.iload(3)
	a.iconst(1)
	a.iadd()
	a.istore(3)
	a.gotoLabel("scan")
	a.setStack(nil)
	a.label("counted")
	a.iload(2)
	a.ifBranch(0x9d, "pick")
	a.iconst(0)
	a.istore(3)
	a.label("defs")
	a.iload(3)
	a.iload(1)
	a.ifIcmp(0xa2, "pause")
	a.aload(0)
	a.iload(3)
	a.xaload(0x32, vinfo{kind: vtObject, class: armClass})
	a.astore(4, armClass)
	a.aload(4)
	a.invoke(0xb6, armClass, "isDefault", "()Z", true)
	a.ifBranch(0x99, "nextDef")
	a.aload(4)
	a.invoke(0xb6, armClass, "commit", "()Ljava/lang/Object;", true)
	a.areturn()
	a.setStack(nil)
	a.label("nextDef")
	a.iload(3)
	a.iconst(1)
	a.iadd()
	a.istore(3)
	a.gotoLabel("defs")
	a.setStack(nil)
	a.label("pause")
	a.invoke(0xb8, futuresClass, "awaitPause", "()V", false)
	a.gotoLabel("loop")
	a.setStack(nil)
	a.label("pick")
	a.getstatic(awaitClass, "cursor", cursor)
	a.invoke(0xb6, "java/util/concurrent/atomic/AtomicInteger", "getAndIncrement", "()I", true)
	a.iload(2)
	a.invoke(0xb8, "java/lang/Math", "floorMod", "(II)I", false)
	a.istore(5)
	a.iconst(0)
	a.istore(3)
	a.iconst(0)
	a.istore(6)
	a.aload(0)
	a.iconst(0)
	a.xaload(0x32, vinfo{kind: vtObject, class: armClass})
	a.astore(4, armClass)
	a.label("find")
	a.iload(3)
	a.iload(1)
	a.ifIcmp(0xa2, "missing")
	a.aload(0)
	a.iload(3)
	a.xaload(0x32, vinfo{kind: vtObject, class: armClass})
	a.astore(4, armClass)
	a.aload(4)
	a.invoke(0xb6, armClass, "isReady", "()Z", true)
	a.ifBranch(0x99, "advance")
	a.iload(6)
	a.iload(5)
	a.ifIcmp(0xa0, "bump")
	a.aload(4)
	a.invoke(0xb6, armClass, "commit", "()Ljava/lang/Object;", true)
	a.dup()
	a.invoke(0xb8, futuresClass, "awaitRetry", "(Ljava/lang/Object;)Z", false)
	a.ifBranch(0x9a, "retry")
	a.areturn()
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Object"}})
	a.label("retry")
	a.popCat1()
	a.gotoLabel("loop")
	a.setStack(nil)
	a.label("bump")
	a.iload(6)
	a.iconst(1)
	a.iadd()
	a.istore(6)
	a.label("advance")
	a.iload(3)
	a.iconst(1)
	a.iadd()
	a.istore(3)
	a.gotoLabel("find")
	a.setStack(nil)
	a.label("missing")
	a.gotoLabel("loop")
	return a.finish(0x0009, "choose", "("+arms+")Ljava/lang/Object;")
}

type awaitFallback struct {
	method methodInfo
	desc   string
}

var awaitFallbacks []awaitFallback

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

func (g *gen) emitDefaultCallback(lambda *ast.LambdaExpression) (int, error) {
	if len(lambda.Params) > 1 || len(lambda.GenericParams) > 0 || len(lambda.WhereClause) > 0 {
		return 0, g.fail(lambda, "this await callback is not lowered yet")
	}
	if lambda.ReturnType != nil {
		typ, err := resolveTypeEnv(lambda.ReturnType, g.structs, g.ifaces, g.subst)
		if err != nil || typ.kind != kindLong {
			return 0, g.fail(lambda, "Await.default callback must return i64")
		}
	}
	block, ok := lambda.Body.(*ast.BlockExpression)
	if !ok {
		stmt, ok := lambda.Body.(ast.Statement)
		if !ok {
			return 0, g.fail(lambda, "Await.default callback must return i64")
		}
		block = &ast.BlockExpression{Body: []ast.Statement{stmt}}
	}
	desc := "()J"
	if len(lambda.Params) == 1 {
		desc = "(L" + outcomeClass + ";)J"
	}
	jvm := fmt.Sprintf("await_cb_%d", len(awaitFallbacks))
	def := &ast.FunctionDefinition{ID: ast.NewIdentifier(jvm), Body: block, ReturnType: lambda.ReturnType, Params: lambda.Params}
	sig := &fnSig{name: jvm, jvm: jvm, ret: longType(), desc: desc, fn: def, params: []valType{outcomeType(kindOption, stringType())}, subst: g.subst, home: g.fn.home}
	if len(lambda.Params) == 0 {
		sig.params = nil
	}
	// Reserve the ID before lowering a callback which can itself contain await.
	id := len(awaitFallbacks)
	awaitFallbacks = append(awaitFallbacks, awaitFallback{})
	method, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return 0, err
	}
	awaitFallbacks[id] = awaitFallback{method: method, desc: desc}
	return id, nil
}

func emitAwaitFallback(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtInt})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	for i, fallback := range awaitFallbacks {
		next := fmt.Sprintf("fb_%d", i)
		a.iload(0)
		a.iconst(i)
		a.ifIcmp(0xa0, next)
		if fallback.desc != "()J" {
			a.aload(1)
			a.checkcast(outcomeClass)
		}
		a.invoke(0xb8, programClass, fallback.method.name, fallback.desc, false)
		a.lreturn()
		a.setStack(nil)
		a.label(next)
	}
	emitStateThrow(a, "missing await callback")
	return a.finish(0x0009, "await_fallback", "(ILjava/lang/Object;)J")
}
