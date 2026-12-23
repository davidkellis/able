package graal

// Reserve verification types before emitting any branches. The assembler
// discovers which scratch slots the function needs as it emits local accesses.
type scratchInitializers struct {
	base  int
	types []vinfo
	used  uint64
}

func (g *gen) planScratchInitializers() {
	a := g.a
	for i := g.tempBase; i < g.scratchInt; i += 2 {
		a.noteLocal(i, vinfo{kind: vtLong})
	}
	a.noteLocal(g.scratchInt, vinfo{kind: vtInt})
	a.noteLocal(g.scratchRef, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(g.scratchObj, vinfo{kind: vtObject, class: "java/lang/Object"})
	g.arithmeticScratchSlots(a.noteLocal)
	types := append([]vinfo(nil), a.locals[g.tempBase:g.totalSlots]...)
	if len(types) > 64 {
		panic("too many scratch slots")
	}
	a.scratch = &scratchInitializers{base: g.tempBase, types: types}
}

// scratchClass is the verification type of a reference stored in slot. A
// scratch slot keeps its planned type whatever is stored: a narrower one would
// hold on one path only and fail to verify where paths join.
func (a *assembler) scratchClass(slot int, class string) string {
	if s := a.scratch; s != nil && slot >= s.base && slot < s.base+len(s.types) && s.types[slot-s.base].kind == vtObject {
		return s.types[slot-s.base].class
	}
	return class
}

func (a *assembler) zeroScratch(slot int, t vinfo) {
	switch t.kind {
	case vtLong:
		a.lconst(0)
		a.lstore(slot)
	case vtInt:
		a.iconst(0)
		a.istore(slot)
	case vtObject:
		a.aconstNull()
		a.astoreNull(slot)
		a.noteLocal(slot, t)
	case vtFloat, vtDouble:
		if t.kind == vtFloat {
			a.u8(0x0b) // fconst_0
		} else {
			a.u8(0x0e) // dconst_0
		}
		a.push(t)
		a.floatStore(slot, t)
	}
}

// A scratch slot used on even one path needs a typed value on every
// incoming edge. Unused slots stay Top in all stack map frames.
func (a *assembler) initializeUsedScratch() {
	s := a.scratch
	if s == nil {
		return
	}
	a.scratch = nil
	start := &assembler{}
	for i, t := range s.types {
		if t.kind == vtPad {
			continue
		}
		slot := s.base + i
		if s.used&(1<<i) == 0 {
			for _, f := range a.frames {
				if slot < len(f.locals) {
					clear(f.locals[slot:min(slot+a.slotWidth(t), len(f.locals))])
				}
			}
			continue
		}
		start.zeroScratch(slot, t)
	}
	if len(start.code) == 0 {
		return
	}
	// Preserve tableswitch alignment and relocate all method-relative PCs
	// before any branch, line table or stack map is serialized.
	for len(a.widePatches) != 0 && len(start.code)%4 != 0 {
		start.u8(0)
	}
	delta := len(start.code)
	a.code = append(start.code, a.code...)
	a.maxStack = max(a.maxStack, start.maxStack)
	for name := range a.labels {
		a.labels[name] += delta
	}
	for i := range a.patches {
		a.patches[i].opPos += delta
	}
	for i := range a.widePatches {
		a.widePatches[i].base += delta
		a.widePatches[i].operand += delta
	}
	for i := range a.frames {
		a.frames[i].pc += delta
	}
	for i := range a.sourcePositions {
		a.sourcePositions[i].pc += delta
	}
	for i := range a.wideCode {
		a.wideCode[i].at += delta
	}
}
