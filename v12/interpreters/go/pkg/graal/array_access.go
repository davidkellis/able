package graal

const arrayAccessClass = "able/prog/ArrayAccess"

// emitElementCheck leaves the backing array of `this` in slot data and jumps to
// miss unless the index in slot 1 is an element. After it, loadChecked and
// storeChecked access primitive elements without a second check by the JVM.
func (layout arrayLayout) emitElementCheck(a *assembler, data int, miss string) {
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.astore(data, layout.dataDesc)
	if layout.refClass != "" && nativeImage {
		// One branch: the image builder does not join the two below.
		a.lload(1)
		a.aload(0)
		a.getfield(layout.className, "size", "I")
		a.i2l() // not negative
		a.invoke(0xb8, "java/lang/Long", "compareUnsigned", "(JJ)I", false)
		a.rarely(0x9c, miss) // ifge
		return
	}
	if layout.refClass != "" {
		a.lload(1)
		a.lconst(0)
		a.lcmp()
		a.ifBranch(0x9b, miss)
		a.lload(1)
		a.aload(0)
		a.getfield(layout.className, "size", "I")
		a.i2l()
		a.lcmp()
		a.ifBranch(0x9c, miss)
		return
	}
	a.lload(1)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.aload(data)
	a.arraylength()
	a.invoke(0xb8, arrayAccessClass, "outside", "(JII)Z", false)
	a.rarely(0x9a, miss)
}

// emitLength pushes the array's length as the number that checks compare an
// index with, so that a test against the length and the check of the access
// behind it are one test to the JIT.
func (layout arrayLayout) emitLength(a *assembler) {
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	if layout.refClass != "" {
		a.i2l()
		return
	}
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	a.invoke(0xb8, arrayAccessClass, "length", "(II)J", false)
}

// loadChecked pushes the element at the checked index in slot 1.
func (layout arrayLayout) loadChecked(a *assembler, data int) {
	a.aload(data)
	a.lload(1)
	if layout.refClass != "" {
		a.l2i()
		layout.loadElem(a)
		return
	}
	a.invoke(0xb8, arrayAccessClass, "get", "("+layout.dataDesc+"J)"+layout.dataDesc[1:], false)
	layout.widenElem(a)
}

// loadArrayElement pushes the element at the index in slot index of the
// primitive array in slot ref, or jumps to miss. It reads the backing array
// once: the length it checks must be that of the array it then loads from.
func (g *gen) loadArrayElement(layout arrayLayout, ref, index int, miss string) {
	g.holdSlots()
	data := g.holdBase + holdData
	g.a.aload(ref)
	g.a.checkcast(layout.className)
	g.a.getfield(layout.className, "data", layout.dataDesc)
	g.a.astore(data, "java/lang/Object")
	g.a.lload(index)
	g.a.aload(ref)
	g.a.checkcast(layout.className)
	g.a.getfield(layout.className, "size", "I")
	g.a.aload(data)
	g.a.checkcast(layout.dataDesc)
	g.a.arraylength()
	g.a.invoke(0xb8, arrayAccessClass, "outside", "(JII)Z", false)
	g.a.rarely(0x9a, miss)
	g.a.aload(data)
	g.a.checkcast(layout.dataDesc)
	g.a.lload(index)
	g.a.invoke(0xb8, arrayAccessClass, "get", "("+layout.dataDesc+"J)"+layout.dataDesc[1:], false)
	layout.widenElem(g.a)
}

// storeChecked stores the value in slot value at the checked index in slot 1.
func (layout arrayLayout) storeChecked(a *assembler, data, value int) {
	a.aload(data)
	a.lload(1)
	if layout.refClass != "" {
		a.l2i()
		layout.loadValue(a, value)
		layout.storeElem(a)
		return
	}
	layout.loadValue(a, value)
	layout.narrowElem(a)
	a.invoke(0xb8, arrayAccessClass, "set", "("+layout.dataDesc+"J"+layout.dataDesc[1:]+")V", false)
}

func (layout arrayLayout) loadValue(a *assembler, slot int) {
	switch layout.elem.kind {
	case kindFloat, kindDouble:
		a.floatLoad(slot, layout.elem.vinfo())
	case kindLong:
		a.lload(slot)
	case kindBool:
		a.iload(slot)
	default:
		a.aload(slot)
	}
}

func (a *assembler) i2b() { a.narrowInt(0x91) }
func (a *assembler) i2s() { a.narrowInt(0x93) }

func (a *assembler) narrowInt(op byte) {
	a.pop(vtInt)
	a.u8(op)
	a.push(vinfo{kind: vtInt})
}
