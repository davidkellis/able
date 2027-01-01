package graal

const armClass = "able/prog/Arm"

func emitArmClass() ([]byte, error) {
	pool := newConstPool()
	init, err := emitArmInit(pool)
	if err != nil {
		return nil, err
	}
	ready, err := emitArmReady(pool)
	if err != nil {
		return nil, err
	}
	commit, err := emitArmCommit(pool)
	if err != nil {
		return nil, err
	}
	isDefault, err := emitArmDefault(pool)
	if err != nil {
		return nil, err
	}
	register, err := emitArmRegister(pool)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:       armClass,
		super:      "java/lang/Object",
		access:     0x0031,
		interfaces: []string{awaitProtocolArmClass},
		fields: []fieldInfo{
			{access: 0x0001, name: "kind", desc: "I"},
			{access: 0x0001, name: "carrier", desc: "Ljava/lang/Object;"},
			{access: 0x0001, name: "payload", desc: "Ljava/lang/Object;"},
			{access: 0x0001, name: "callback", desc: "Ljava/util/function/Function;"},
		},
		methods: []methodInfo{init, ready, commit, isDefault, register},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitArmInit(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: armClass})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.noteLocal(3, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.noteLocal(4, vinfo{kind: vtObject, class: awaitFunctionClass})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.iload(1)
	a.putfield(armClass, "kind", "I")
	a.aload(0)
	a.aload(2)
	a.putfield(armClass, "carrier", "Ljava/lang/Object;")
	a.aload(0)
	a.aload(3)
	a.putfield(armClass, "payload", "Ljava/lang/Object;")
	a.aload(0)
	a.aload(4)
	a.putfield(armClass, "callback", "Ljava/util/function/Function;")
	a.retV()
	return a.finish(0x0001, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V")
}

func emitArmDefault(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: armClass})
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(1)
	other := "notDefault"
	a.ifIcmp(0xa0, other)
	a.iconst(1)
	a.ireturn()
	a.setStack(nil)
	a.label(other)
	a.iconst(0)
	a.ireturn()
	return a.finish(0x0001, "isDefault", "()Z")
}

func emitArmReady(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: armClass})
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(0)
	notFuture := "readyNotFuture"
	a.ifIcmp(0xa0, notFuture)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.dup()
	a.ifNull("readyDrop")
	a.checkcast(futureClass)
	a.invoke(0xb6, futureClass, "isDone", "()Z", true)
	a.ireturn()
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Object"}})
	a.label("readyDrop")
	a.popCat1()
	a.iconst(0)
	a.ireturn()
	a.setStack(nil)
	a.label(notFuture)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(2)
	notRecv := "readyNotRecv"
	a.ifIcmp(0xa0, notRecv)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.dup()
	a.ifNull("readyDrop")
	a.checkcast(chanClass)
	a.aload(0)
	a.invoke(0xb6, chanClass, "awaitRecvReady", "(Ljava/lang/Object;)Z", true)
	a.ireturn()
	a.setStack(nil)
	a.label(notRecv)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(3)
	notSend := "readyNotSend"
	a.ifIcmp(0xa0, notSend)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.dup()
	a.ifNull("readyDrop")
	a.checkcast(chanClass)
	a.aload(0)
	a.invoke(0xb6, chanClass, "awaitSendReady", "(Ljava/lang/Object;)Z", true)
	a.ireturn()
	a.setStack(nil)
	a.label(notSend)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(4)
	notLock := "readyNotLock"
	a.ifIcmp(0xa0, notLock)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(mutexClass)
	a.invoke(0xb6, mutexClass, "awaitLockReady", "()Z", true)
	a.ireturn()
	a.setStack(nil)
	a.label(notLock)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(5)
	a.ifIcmp(0xa0, "readyNo")
	a.invoke(0xb8, "java/lang/System", "currentTimeMillis", "()J", false)
	a.aload(0)
	a.getfield(armClass, "payload", "Ljava/lang/Object;")
	a.checkcast("java/lang/Long")
	a.invoke(0xb6, "java/lang/Long", "longValue", "()J", true)
	a.lcmp()
	early := "sleepEarly"
	a.ifBranch(0x9b, early)
	a.iconst(1)
	a.ireturn()
	a.setStack(nil)
	a.label(early)
	a.iconst(0)
	a.ireturn()
	a.setStack(nil)
	a.label("readyNo")
	a.iconst(0)
	a.ireturn()
	return a.finish(0x0001, "isReady", "()Z")
}

func emitArmCommit(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: armClass})
	a.growLocals(3)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(1, "java/lang/Object")
	a.aconstNull()
	a.checkcast(outcomeClass)
	a.astore(2, outcomeClass)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(0)
	notFuture := "commitNotFuture"
	a.ifIcmp(0xa0, notFuture)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(futureClass)
	a.invoke(0xb8, futuresClass, "value", "(L"+futureClass+";)Ljava/lang/Object;", false)
	a.areturn()
	a.setStack(nil)
	a.label(notFuture)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(2)
	notRecv := "commitNotRecv"
	a.ifIcmp(0xa0, notRecv)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(chanClass)
	a.aload(0)
	a.invoke(0xb6, chanClass, "commitAwaitReceive", "(Ljava/lang/Object;)Ljava/lang/Object;", true)
	a.astore(1, "java/lang/Object")
	a.aload(1)
	a.invoke(0xb8, futuresClass, "awaitRetry", "(Ljava/lang/Object;)Z", false)
	a.ifBranch(0x9a, "retry")
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
	a.astore(2, outcomeClass)
	a.aload(1)
	a.ifNull("nilRecv")
	a.aload(2)
	a.iconst(1)
	a.putfield(outcomeClass, "ok", "Z")
	a.aload(2)
	a.aload(1)
	a.checkcast(chanClass + "$Received")
	a.getfield(chanClass+"$Received", "value", "Ljava/lang/Object;")
	a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
	a.label("nilRecv")
	a.aload(0)
	a.getfield(armClass, "callback", "Ljava/util/function/Function;")
	a.ifNonNull("callRecv")
	a.aload(2)
	a.areturn()
	a.setStack(nil)
	a.label("callRecv")
	a.aload(0)
	a.getfield(armClass, "callback", "Ljava/util/function/Function;")
	a.aload(2)
	a.invokeInterface(awaitFunctionClass, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;")
	a.areturn()
	a.setStack(nil)
	a.label(notRecv)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(3)
	notSend := "commitNotSend"
	a.ifIcmp(0xa0, notSend)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(chanClass)
	a.aload(0)
	a.aload(0)
	a.getfield(armClass, "payload", "Ljava/lang/Object;")
	a.invoke(0xb6, chanClass, "commitAwaitSend", "(Ljava/lang/Object;Ljava/lang/Object;)Z", true)
	a.ifBranch(0x99, "retry")
	a.gotoLabel("plainCallback")
	a.setStack(nil)
	a.label(notSend)
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.iconst(4)
	a.ifIcmp(0xa0, "plainCallback")
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(mutexClass)
	a.invoke(0xb6, mutexClass, "tryLock", "()Z", true)
	a.ifBranch(0x99, "retry")
	a.label("plainCallback")
	a.aload(0)
	a.getfield(armClass, "callback", "Ljava/util/function/Function;")
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.invokeInterface(awaitFunctionClass, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;")
	a.areturn()
	a.setStack(nil)
	a.label("retry")
	a.getstatic(futuresClass, "AWAIT_RETRY", "Ljava/lang/Object;")
	a.areturn()
	return a.finish(0x0001, "commit", "()Ljava/lang/Object;")
}
