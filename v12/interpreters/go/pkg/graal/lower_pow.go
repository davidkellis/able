package graal

func (g *gen) powTemps() (result, current, value int) {
	if !g.powReady {
		g.powBase = g.totalSlots
		g.totalSlots += 6
		g.a.growLocals(g.totalSlots)
		g.powReady = true
	}
	base := g.powBase
	return base, base + 2, base + 4
}

func (g *gen) emitPow() {
	result, current, value := g.powTemps()
	left, right, _, _ := g.euclidTemps()
	g.a.lstore(value)
	g.a.lstore(current)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.lconst(1)
	g.a.lstore(result)
	g.a.lconst(0)
	g.a.lstore(left)
	g.a.lconst(0)
	g.a.lstore(right)

	badNeg := g.fresh("powneg")
	over := g.fresh("powover")
	loop := g.fresh("powloop")
	odd := g.fresh("powodd")
	afterOdd := g.fresh("powao")
	done := g.fresh("powdone")
	end := g.fresh("powend")

	g.a.lload(value)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, badNeg)
	g.a.label(loop)
	g.a.lload(value)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9e, done)
	g.a.lload(value)
	g.a.lconst(1)
	g.a.land()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9a, odd)
	g.a.gotoLabel(afterOdd)
	g.a.setStack(prefix)
	g.a.label(odd)
	g.a.lload(result)
	g.a.lload(current)
	g.emitExactMul(left, right, result, over)
	g.a.setStack(prefix)
	g.a.label(afterOdd)
	g.a.lload(value)
	g.a.iconst(1)
	g.a.lshr()
	g.a.lstore(value)
	g.a.lload(value)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9e, loop)
	g.a.lload(current)
	g.a.dup2()
	g.emitExactMul(left, right, current, over)
	g.a.gotoLabel(loop)
	g.a.setStack(prefix)
	g.a.label(done)
	g.a.lload(result)
	g.a.gotoLabel(end)
	g.a.setStack(prefix)
	g.a.label(badNeg)
	g.raiseEmpty("NegativeExponentError")
	g.a.setStack(nil)
	g.a.label(over)
	g.raiseEmpty("OverflowError")
	g.a.setStack(append(prefix, vinfo{kind: vtLong}))
	g.a.label(end)
}
