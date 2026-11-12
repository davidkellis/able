package graal

func emitArmRegister(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: armClass})
	a.noteLocal(1, vinfo{kind: vtObject, class: javaRunnableClass})
	a.aload(0)
	a.getfield(armClass, "kind", "I")
	a.aload(0)
	a.aload(0)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.aload(0)
	a.getfield(armClass, "payload", "Ljava/lang/Object;")
	a.aload(1)
	a.invoke(0xb8, "able/prog/AwaitNativeSupport", "register", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Runnable;)Ljava/lang/Runnable;", false)
	a.areturn()
	return a.finish(0x0001, "register", "(Ljava/lang/Runnable;)Ljava/lang/Runnable;")
}
