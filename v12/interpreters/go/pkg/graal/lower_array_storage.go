package graal

// Scalar signatures keep their established long carrier. Backing storage uses
// the primitive's width; widening a load restores its signed/unsigned value.
func (layout arrayLayout) loadElem(a *assembler) {
	if layout.elem.kind != kindLong || layout.dataDesc == "[J" {
		a.xaload(layout.loadOp, layout.elem.vinfo())
		return
	}
	a.xaload(layout.loadOp, vinfo{kind: vtInt})
	layout.widenElem(a)
}

// widenElem turns a stored element into its long carrier.
func (layout arrayLayout) widenElem(a *assembler) {
	if layout.elem.kind != kindLong || layout.dataDesc == "[J" {
		return
	}
	a.i2l()
	if layout.elem.unsigned {
		a.lconst(int64((uint64(1) << layout.elem.bits()) - 1))
		a.land()
	}
}

// narrowElem turns a long carrier into the stored width.
func (layout arrayLayout) narrowElem(a *assembler) {
	if layout.elem.kind != kindLong || layout.dataDesc == "[J" {
		return
	}
	a.l2i()
	switch layout.dataDesc {
	case "[B":
		a.i2b()
	case "[S":
		a.i2s()
	}
}

func (layout arrayLayout) storeElem(a *assembler) {
	if layout.elem.kind == kindLong && layout.dataDesc != "[J" {
		a.l2i()
		a.xastore(layout.storeOp, vinfo{kind: vtInt})
		return
	}
	a.xastore(layout.storeOp, layout.elem.vinfo())
}

// Kernel producers can transfer a fresh backing array without allocating and
// discarding another buffer. Callers own freshness and element validity.
func emitArrayBackingInit(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtObject, class: layout.dataDesc})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(layout.className, "data", layout.dataDesc)
	a.aload(0)
	a.aload(1)
	a.arraylength()
	a.putfield(layout.className, "size", "I")
	a.retV()
	return a.finish(0x0001, "<init>", "("+layout.dataDesc+")V")
}
