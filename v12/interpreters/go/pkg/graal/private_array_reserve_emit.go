package graal

import "able/interpreter-go/pkg/ast"

// Reservation is bounded by backing bytes, independently of the source program.
// Larger/empty fills retain their actual source/kernel calls and growth policy.
const privateArrayReserveBytes = 1 << 20

func (g *gen) enterPrivateArrayReserve(loop *ast.WhileLoop) func() {
	if g.arrayReserves == nil || len(g.ensureStack) != 0 || len(g.a.code) > 8192 {
		return func() {}
	}
	plan := g.arrayReserves.loops[loop]
	if plan == nil || plan.owner != g.fn || openArrayClass(plan.array.typ.class) {
		return func() {}
	}
	candidate, valid := g.phaseKernelPush(plan.array.typ, plan.member, plan.call)
	if !valid {
		return func() {}
	}
	plan.candidate = candidate
	layout := layoutArray(plan.array.typ.class, *plan.array.typ.elem)
	width := 1
	switch layout.dataDesc {
	case "[S":
		width = 2
	case "[I", "[F":
		width = 4
	case "[J", "[D":
		width = 8
	}
	g.load(plan.array.slot, plan.array.typ)
	g.store(plan.wrapper.slot, plan.wrapper.typ)
	g.load(plan.wrapper.slot, plan.wrapper.typ)
	g.a.getfield(plan.array.typ.class, "data", layout.dataDesc)
	g.a.astore(plan.backingSlot, layout.dataDesc)
	g.a.iconst(0)
	g.a.istore(plan.size)
	g.a.iconst(0)
	g.a.istore(plan.reserved)
	g.a.iconst(0)
	g.a.istore(plan.capacity)
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("private_reservation_checked")
	g.load(plan.bound.slot, plan.bound.typ)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9e, done) // Nonpositive counts leave the original empty array.
	g.load(plan.bound.slot, plan.bound.typ)
	g.a.lconst(int64(privateArrayReserveBytes / width))
	g.a.lcmp()
	g.a.ifBranch(0x9d, done)
	// Repeated push starts at four and doubles; reserve exactly that final
	// capacity, rather than exposing the requested length as the capacity.
	g.load(plan.bound.slot, plan.bound.typ)
	g.a.l2i()
	g.a.iconst(1)
	g.a.isub()
	g.a.invoke(0xb8, "java/lang/Integer", "highestOneBit", "(I)I", false)
	g.a.iconst(1)
	g.a.ishl()
	g.a.iconst(4)
	g.a.invoke(0xb8, "java/lang/Math", "max", "(II)I", false)
	g.a.istore(plan.capacity)
	g.a.iload(plan.capacity)
	layout.newBacking(g.a)
	g.a.astore(plan.backingSlot, layout.dataDesc)
	g.a.iconst(1)
	g.a.istore(plan.reserved)
	g.a.setStack(base)
	g.a.label(done)
	plan.active = true
	return func() {
		plan.active = false
		base := append([]vinfo(nil), g.a.stack...)
		done := g.fresh("private_reservation_published")
		g.a.iload(plan.reserved)
		g.a.ifBranch(0x99, done)
		g.load(plan.wrapper.slot, plan.wrapper.typ)
		g.a.aload(plan.backingSlot)
		g.a.putfield(plan.array.typ.class, "data", layout.dataDesc)
		g.load(plan.wrapper.slot, plan.wrapper.typ)
		g.a.iload(plan.size)
		g.a.putfield(plan.array.typ.class, "size", "I")
		g.a.setStack(base)
		g.a.label(done)
	}
}

func (g *gen) emitPrivateArrayAppend(call *ast.FunctionCall) (valType, bool, error) {
	if g.arrayReserves == nil {
		return valType{}, false, nil
	}
	plan := g.arrayReserves.calls[call]
	if plan == nil || !plan.active || plan.owner != g.fn {
		return valType{}, false, nil
	}
	elem := *plan.array.typ.elem
	got, err := g.emitExpected(call.Arguments[0], elem)
	if err != nil {
		return valType{}, true, err
	}
	if err := g.coerce(got, elem, call.Arguments[0]); err != nil {
		return valType{}, true, err
	}
	g.store(plan.value.slot, elem)
	base := append([]vinfo(nil), g.a.stack...)
	fit, done := g.fresh("private_reserved_append"), g.fresh("private_array_appended")
	g.a.iload(plan.reserved)
	g.a.ifBranch(0x9a, fit)
	g.load(plan.wrapper.slot, plan.wrapper.typ)
	g.load(plan.value.slot, elem)
	if plan.candidate != nil {
		if _, _, err := g.invokeMemberCandidate(plan.candidate, plan.array.typ, call); err != nil {
			return valType{}, true, err
		}
		g.discard(plan.candidate.ret)
	} else {
		g.a.invoke(0xb6, plan.array.typ.class, "push", "("+elem.descriptor()+")V", true)
	}
	g.a.gotoLabel(done)
	g.a.setStack(base)
	g.a.label(fit)
	g.a.aload(plan.backingSlot)
	g.a.iload(plan.size)
	g.load(plan.value.slot, elem)
	layoutArray(plan.array.typ.class, elem).storeElem(g.a)
	g.a.iload(plan.size)
	g.a.iconst(1)
	g.a.iadd()
	g.a.istore(plan.size)
	g.a.setStack(base)
	g.a.label(done)
	return valType{kind: kindVoid}, true, nil
}
