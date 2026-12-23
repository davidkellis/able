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
	g.totalSlots += holdSlotCount
	g.floatBase = g.totalSlots
	g.totalSlots += 6
}

func (g *gen) arithmeticScratchSlots(visit func(int, vinfo)) {
	for i := g.euclidBase; i < g.holdBase; i += 2 {
		visit(i, vinfo{kind: vtLong})
	}
	for _, off := range []int{0, 5, holdData} {
		visit(g.holdBase+off, vinfo{kind: vtObject, class: "java/lang/Object"})
	}
	for _, off := range []int{1, 3, 6} {
		visit(g.holdBase+off, vinfo{kind: vtLong})
	}
	for _, typ := range []valType{floatType(), doubleType()} {
		left, right := g.floatTemps(typ)
		visit(left, typ.vinfo())
		visit(right, typ.vinfo())
	}
}

func (g *gen) zeroArithmeticScratch() {
	g.arithmeticScratchSlots(g.a.zeroScratch)
}
