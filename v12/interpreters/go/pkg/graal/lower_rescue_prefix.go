package graal

// A JVM exception clears the operand stack. Preserve expressions evaluated
// before a rescue region in planned locals, then restore them on the handler.
func (g *gen) saveRescuePrefix(slot binding, prefix []vinfo) {
	if len(prefix) == 0 {
		return
	}
	g.a.iconst(len(prefix))
	g.a.anewarray("java/lang/Object")
	g.a.astore(slot.slot, slot.typ.class)
	for i := len(prefix) - 1; i >= 0; i-- {
		switch prefix[i].kind {
		case vtLong:
			g.a.invoke(0xb8, "java/lang/Long", "valueOf", "(J)Ljava/lang/Long;", false)
		case vtDouble:
			g.a.invoke(0xb8, "java/lang/Double", "valueOf", "(D)Ljava/lang/Double;", false)
		case vtFloat:
			g.a.invoke(0xb8, "java/lang/Float", "valueOf", "(F)Ljava/lang/Float;", false)
		case vtInt:
			g.a.invoke(0xb8, "java/lang/Integer", "valueOf", "(I)Ljava/lang/Integer;", false)
		}
		g.a.astore(g.scratchObj, "java/lang/Object")
		g.a.aload(slot.slot)
		g.a.iconst(i)
		g.a.aload(g.scratchObj)
		g.a.xastore(0x53, vinfo{kind: vtObject, class: "java/lang/Object"})
	}
	g.restoreRescuePrefix(slot, prefix)
}

func (g *gen) restoreRescuePrefix(slot binding, prefix []vinfo) {
	for i, typ := range prefix {
		if typ.kind == vtNull {
			g.a.aconstNull()
			continue
		}
		g.a.aload(slot.slot)
		g.a.iconst(i)
		g.a.xaload(0x32, vinfo{kind: vtObject, class: "java/lang/Object"})
		switch typ.kind {
		case vtLong:
			g.a.checkcast("java/lang/Long")
			g.a.invoke(0xb6, "java/lang/Long", "longValue", "()J", true)
		case vtDouble:
			g.a.checkcast("java/lang/Double")
			g.a.invoke(0xb6, "java/lang/Double", "doubleValue", "()D", true)
		case vtFloat:
			g.a.checkcast("java/lang/Float")
			g.a.invoke(0xb6, "java/lang/Float", "floatValue", "()F", true)
		case vtInt:
			g.a.checkcast("java/lang/Integer")
			g.a.invoke(0xb6, "java/lang/Integer", "intValue", "()I", true)
		case vtObject:
			g.a.checkcast(typ.class)
		}
	}
}
