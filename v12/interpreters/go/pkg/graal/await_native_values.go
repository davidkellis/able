package graal

func (g *gen) emitNativeAwaitArm(spec awaitArmSpec) error {
	if spec.kind == 1 || spec.kind == 5 {
		duration := -1
		if spec.kind == 5 {
			typ, err := g.emitExpected(spec.payload, longType())
			if err != nil {
				return err
			}
			if err := g.coerce(typ, longType(), spec.payload); err != nil {
				return err
			}
			duration = g.totalSlots
			g.totalSlots += 2
			g.a.growLocals(g.totalSlots)
			g.a.lstore(duration)
		}
		if err := g.emitAwaitCallback(spec); err != nil {
			return err
		}
		callback := g.storeAwaitObject(awaitFunctionClass)
		method, desc := "defaultArm", "(Ljava/util/function/Function;)L"+awaitProtocolArmClass+";"
		if spec.kind == 5 {
			g.a.lload(duration)
			method, desc = "sleep", "(JLjava/util/function/Function;)L"+awaitProtocolArmClass+";"
		}
		g.a.aload(callback)
		g.a.invoke(0xb8, "able/prog/AwaitBuiltins", method, desc, false)
		return nil
	}
	carrier, payload, callback, err := g.emitAwaitArmValues(spec)
	if err != nil {
		return err
	}
	g.a.newObject(armClass)
	g.a.dup()
	g.a.iconst(spec.kind)
	g.a.aload(carrier)
	g.a.aload(payload)
	g.a.aload(callback)
	g.a.invoke(0xb7, armClass, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V", true)
	return nil
}

func (g *gen) emitNativeAwaitFromSlot(kind, slot int, typ valType) {
	g.a.newObject(armClass)
	g.a.dup()
	g.a.iconst(kind)
	g.load(slot, typ)
	g.a.aconstNull()
	g.a.checkcast("java/lang/Object")
	g.a.aconstNull()
	g.a.checkcast(awaitFunctionClass)
	g.a.invoke(0xb7, armClass, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V", true)
}
