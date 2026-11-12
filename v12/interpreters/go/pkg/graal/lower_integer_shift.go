package graal

func (g *gen) emitWidthShift(op string, typ valType) {
	input := append([]vinfo(nil), g.a.stack...)
	bad, done := g.fresh("shift_width"), g.fresh("shift_done")
	g.a.dup2()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, bad)
	g.a.dup2()
	g.a.lconst(int64(typ.bits()))
	g.a.lcmp()
	g.a.ifBranch(0x9c, bad)
	g.integerShape(typ)
	name := "shiftLeft"
	if op == ".>>" {
		name = "shiftRight"
	}
	g.a.invoke(0xb8, "able/prog/Numerics", name, "(JJIZ)J", false)
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(input)
	g.a.label(bad)
	g.a.popLong()
	g.a.popLong()
	g.raiseEmpty("ShiftOutOfRangeError")
	g.a.setStack(result)
	g.a.label(done)
}
