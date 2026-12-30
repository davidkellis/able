package graal

const (
	euclidQuot = iota
	euclidRem
	euclidPair
	divModClass = "able/prog/S_kernel_DivMod_i64" // structClassName of its layout
)

func divModType() valType {
	return valType{kind: kindStruct, class: divModClass}
}

func (g *gen) euclidTemps() (left, right, quot, rem int) {
	if !g.euclidReady {
		g.euclidBase = g.totalSlots
		g.totalSlots += 8
		g.a.growLocals(g.totalSlots)
		g.euclidReady = true
	}
	base := g.euclidBase
	return base, base + 2, base + 4, base + 6
}

func (g *gen) zeroEuclid() {
	left, right, quot, rem := g.euclidTemps()
	for _, slot := range []int{left, right, quot, rem} {
		g.a.lconst(0)
		g.a.lstore(slot)
	}
}

// emitEuclidRem leaves the Euclidean remainder of the two longs on the stack.
// JVM lrem gives MIN % -1 == 0, and 0 <= r < |b| fits every operand type, so
// only a zero divisor raises: `%` never checks the quotient (spec 6.3.2).
func (g *gen) emitEuclidRem() {
	left, right, _, _ := g.euclidTemps()
	g.a.lstore(right)
	g.a.lstore(left)
	prefix := append([]vinfo(nil), g.a.stack...)
	result := append(append([]vinfo(nil), prefix...), vinfo{kind: vtLong})
	badZero := g.fresh("rem0")
	negDiv := g.fresh("remneg")
	done := g.fresh("remdone")

	g.a.lload(right)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, badZero)
	g.a.lload(left)
	g.a.lload(right)
	g.a.lrem()
	g.a.dup2()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9c, done)
	g.a.lload(right)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, negDiv)
	g.a.lload(right)
	g.a.ladd()
	g.a.gotoLabel(done)
	g.a.setStack(result)
	g.a.label(negDiv)
	g.a.lload(right)
	g.a.lsub()
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(badZero)
	g.raiseEmpty("DivisionByZeroError")
	g.a.setStack(result)
	g.a.label(done)
}

func (g *gen) emitEuclid(mode int, types ...valType) {
	if mode == euclidRem {
		g.emitEuclidRem()
		return
	}
	left, right, quot, rem := g.euclidTemps()
	g.a.lstore(right)
	g.a.lstore(left)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.lconst(0)
	g.a.lstore(quot)
	g.a.lconst(0)
	g.a.lstore(rem)

	badZero := g.fresh("div0")
	badOver := g.fresh("divover")
	compute := g.fresh("divgo")
	adjust := g.fresh("divadj")
	negDiv := g.fresh("divneg")
	finish := g.fresh("divfin")
	done := g.fresh("divdone")

	g.a.lload(right)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, badZero)
	g.a.lload(right)
	g.a.lconst(-1)
	g.a.lcmp()
	g.a.ifBranch(0x9a, compute)
	g.a.lload(left)
	g.a.lconst(-9223372036854775808)
	g.a.lcmp()
	g.a.ifBranch(0x99, badOver)
	g.a.gotoLabel(compute)
	g.a.setStack(prefix)
	g.a.label(compute)
	g.a.lload(left)
	g.a.lload(right)
	g.a.ldiv()
	g.a.lstore(quot)
	g.a.lload(left)
	g.a.lload(right)
	g.a.lrem()
	g.a.lstore(rem)
	g.a.lload(rem)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, adjust)
	g.a.gotoLabel(finish)
	g.a.setStack(prefix)
	g.a.label(adjust)
	g.a.lload(right)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9e, negDiv)
	g.a.lload(rem)
	g.a.lload(right)
	g.a.ladd()
	g.a.lstore(rem)
	g.a.lload(quot)
	g.a.lconst(1)
	g.a.lsub()
	g.a.lstore(quot)
	g.a.gotoLabel(finish)
	g.a.setStack(prefix)
	g.a.label(negDiv)
	g.a.lload(rem)
	g.a.lload(right)
	g.a.lsub()
	g.a.lstore(rem)
	g.a.lload(quot)
	g.a.lconst(1)
	g.a.ladd()
	g.a.lstore(quot)
	g.a.gotoLabel(finish)
	g.a.setStack(prefix)
	g.a.label(finish)
	if len(types) > 0 && types[0].bits() < 64 {
		g.a.lload(quot)
		g.checkIntegerRange(types[0])
		g.a.popLong()
	}
	switch mode {
	case euclidPair:
		g.emitDivMod(quot, rem)
	default:
		g.a.lload(quot)
	}
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(badZero)
	g.raiseEmpty("DivisionByZeroError")
	g.a.setStack(prefix)
	g.a.label(badOver)
	g.raiseOverflow()
	result := []vinfo{{kind: vtLong}}
	if mode == euclidPair {
		result = []vinfo{{kind: vtObject, class: divModClass}}
	}
	g.a.setStack(append(prefix, result...))
	g.a.label(done)
}

func (g *gen) emitDivMod(quot, rem int) {
	g.a.newObject(divModClass)
	g.a.dup()
	g.a.invoke(0xb7, divModClass, "<init>", "()V", true)
	g.a.dup()
	g.a.lload(quot)
	g.a.putfield(divModClass, "quotient", "J")
	g.a.dup()
	g.a.lload(rem)
	g.a.putfield(divModClass, "remainder", "J")
}

func (a *assembler) lsub() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x65)
	a.push(vinfo{kind: vtLong})
}

// emitUnsignedLongDivision leaves the u64 quotient (`//`) or remainder (`%`)
// of the two longs on the stack. Unsigned operands make Euclidean and
// truncating division agree, and the quotient always fits, so only a zero
// divisor raises; the JDK's unsigned divide keeps the operation on longs.
func (g *gen) emitUnsignedLongDivision(op string) {
	left, right, _, _ := g.euclidTemps()
	g.a.lstore(right)
	g.a.lstore(left)
	prefix := append([]vinfo(nil), g.a.stack...)
	result := append(append([]vinfo(nil), prefix...), vinfo{kind: vtLong})
	badZero, done := g.fresh("udiv0"), g.fresh("udivdone")
	g.a.lload(right)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, badZero)
	g.a.lload(left)
	g.a.lload(right)
	name := "divideUnsigned"
	if op == "%" {
		name = "remainderUnsigned"
	}
	g.a.invoke(0xb8, "java/lang/Long", name, "(JJ)J", false)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(badZero)
	g.raiseEmpty("DivisionByZeroError")
	g.a.setStack(result)
	g.a.label(done)
}
