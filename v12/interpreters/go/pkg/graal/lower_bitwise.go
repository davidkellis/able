package graal

func (g *gen) emitBitwise(op string) error {
	switch op {
	case ".&":
		g.a.land()
	case ".|":
		g.a.lor()
	case ".^":
		g.a.lxor()
	case ".<<":
		return g.emitShift(true)
	case ".>>":
		return g.emitShift(false)
	default:
		return g.fail(nil, "operator %s is not lowered yet", op)
	}
	return nil
}

func (g *gen) emitShift(left bool) error {
	bad := g.fresh("shbad")
	ok := g.fresh("shok")
	g.a.dup2()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, bad)
	g.a.dup2()
	g.a.lconst(64)
	g.a.lcmp()
	g.a.ifBranch(0x9c, bad)
	g.a.l2i()
	if left {
		g.emitCheckedLeftShift()
	} else {
		g.a.lshr()
	}
	g.a.gotoLabel(ok)
	g.a.setStack([]vinfo{{kind: vtLong}, {kind: vtLong}})
	g.a.label(bad)
	g.a.popLong()
	g.a.popLong()
	g.raiseEmpty("ShiftOutOfRangeError")
	g.a.setStack([]vinfo{{kind: vtLong}})
	g.a.label(ok)
	return nil
}

func (g *gen) emitCheckedLeftShift() {
	g.a.istore(g.scratchInt)
	over := g.fresh("shover")
	done := g.fresh("shfit")
	g.a.dup2()
	g.a.lconst(9223372036854775807)
	g.a.iload(g.scratchInt)
	g.a.lshr()
	g.a.lcmp()
	g.a.ifBranch(0x9d, over)
	g.a.dup2()
	g.a.lconst(-9223372036854775808)
	g.a.iload(g.scratchInt)
	g.a.lshr()
	g.a.lcmp()
	g.a.ifBranch(0x9b, over)
	g.a.iload(g.scratchInt)
	g.a.lshl()
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtLong}})
	g.a.label(over)
	g.a.popLong()
	g.raiseEmpty("OverflowError")
	g.a.setStack([]vinfo{{kind: vtLong}})
	g.a.label(done)
}

func (a *assembler) land() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x7f)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lor() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x81)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lxor() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x83)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lshl() {
	a.pop(vtInt)
	a.pop(vtLong)
	a.u8(0x79)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lshr() {
	a.pop(vtInt)
	a.pop(vtLong)
	a.u8(0x7b)
	a.push(vinfo{kind: vtLong})
}
