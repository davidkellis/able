package graal

// Scratch locals must exist on every incoming edge. Allocating them while
// emitting an expression inside a branch makes later loop/join frames claim
// initialized locals on paths which never executed the expression.
func (g *gen) planArithmeticScratch() {
	g.euclidBase, g.euclidReady = g.totalSlots, true
	g.totalSlots += 8
	g.powBase, g.powReady = g.totalSlots, true
	g.totalSlots += 6
	g.holdBase, g.holdReady = g.totalSlots, true
	g.totalSlots += 8
	g.floatBase = g.totalSlots
	g.totalSlots += 6
}

func (g *gen) zeroArithmeticScratch() {
	for _, typ := range []valType{floatType(), doubleType()} {
		left, right := g.floatTemps(typ)
		for _, slot := range []int{left, right} {
			g.a.floatConst(0, typ.vinfo())
			g.a.floatStore(slot, typ.vinfo())
		}
	}
	for slot := g.euclidBase; slot < g.holdBase; slot += 2 {
		g.a.lconst(0)
		g.a.lstore(slot)
	}
	for _, offset := range []int{0, 5} {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		g.a.astore(g.holdBase+offset, "java/lang/Object")
	}
	for _, offset := range []int{1, 3, 6} {
		g.a.lconst(0)
		g.a.lstore(g.holdBase + offset)
	}
}
