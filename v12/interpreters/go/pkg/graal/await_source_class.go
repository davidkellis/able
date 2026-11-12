package graal

func (g *gen) emitSourceAwaitClass(class string, plan sourceAwaitArm, result valType) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, plan.typ.vinfo())
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	loadPartialLocal(init, 1, plan.typ)
	init.putfield(class, "value", plan.typ.descriptor())
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", methodDesc([]valType{plan.typ}, valType{kind: kindVoid}))
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{constructor}
	for _, entry := range []struct {
		name      string
		candidate *callableCandidate
		boolean   bool
	}{{"isReady", plan.ready, true}, {"isDefault", plan.fallback, true}, {"commit", plan.commit, false}} {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		context := g.awaitAdapterContext(a)
		if err := context.loadSourceAwaitReceiver(class, plan, entry.candidate); err != nil {
			return nil, err
		}
		ret, _, err := context.invokeMemberCandidate(entry.candidate, plan.typ, plan.expr)
		if err != nil {
			return nil, err
		}
		desc := "()Z"
		if entry.boolean {
			a.ireturn()
		} else {
			if ret.kind == kindVoid {
				a.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
				ret = unitType()
			}
			if err := context.coerce(ret, result, plan.expr); err != nil {
				return nil, err
			}
			context.box(result)
			a.areturn()
			desc = "()Ljava/lang/Object;"
		}
		method, err := a.finish(0x0001, entry.name, desc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	wait, err := g.emitSourceAwaitRegister(pool, class, plan)
	if err != nil {
		return nil, err
	}
	methods = append(methods, wait)
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
		interfaces: []string{awaitProtocolArmClass}, fields: []fieldInfo{{access: 0x0012, name: "value", desc: plan.typ.descriptor()}}, methods: methods}).bytes(), nil
}

func (g *gen) awaitAdapterContext(a *assembler) *gen {
	context := *g
	context.a = a
	context.labelN = 0
	context.tempBase = 3
	context.scratchInt, context.scratchRef, context.scratchObj = 19, 20, 21
	context.totalSlots = 22
	context.holdReady, context.euclidReady, context.powReady = false, false, false
	return &context
}

func (g *gen) loadSourceAwaitReceiver(class string, plan sourceAwaitArm, candidate *callableCandidate) error {
	g.a.aload(0)
	g.a.getfield(class, "value", plan.typ.descriptor())
	return g.coerce(plan.typ, candidate.params[0], plan.expr)
}

func (g *gen) emitSourceAwaitRegister(pool *constPool, class string, plan sourceAwaitArm) (methodInfo, error) {
	wakerAdapter, err := awaitRunnableClass(plan.wake.typ, true)
	if err != nil {
		return methodInfo{}, err
	}
	cancelAdapter, err := awaitRunnableClass(plan.cancel.typ, false)
	if err != nil {
		return methodInfo{}, err
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtObject, class: javaRunnableClass})
	context := g.awaitAdapterContext(a)
	if err := context.loadSourceAwaitReceiver(class, plan, plan.wait); err != nil {
		return methodInfo{}, err
	}
	waker := plan.wait.params[1]
	a.newObject(waker.class)
	a.dup()
	a.invoke(0xb7, waker.class, "<init>", "()V", true)
	a.dup()
	a.newObject(wakerAdapter)
	a.dup()
	a.aload(1)
	a.invoke(0xb7, wakerAdapter, "<init>", "(Ljava/lang/Runnable;)V", true)
	a.putfield(waker.class, plan.wake.name, plan.wake.typ.descriptor())
	if _, _, err := context.invokeMemberCandidate(plan.wait, plan.typ, plan.expr); err != nil {
		return methodInfo{}, err
	}
	a.getfield(plan.wait.ret.class, plan.cancel.name, plan.cancel.typ.descriptor())
	a.astore(2, plan.cancel.typ.class)
	a.newObject(cancelAdapter)
	a.dup()
	a.aload(2)
	a.invoke(0xb7, cancelAdapter, "<init>", methodDesc([]valType{plan.cancel.typ}, valType{kind: kindVoid}), true)
	a.areturn()
	return a.finish(0x0001, "register", "(Ljava/lang/Runnable;)Ljava/lang/Runnable;")
}
