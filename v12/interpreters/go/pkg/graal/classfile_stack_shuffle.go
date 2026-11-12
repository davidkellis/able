package graal

func (a *assembler) dupX2Cat1() {
	top, middle, bottom := a.pop(-1), a.pop(-1), a.pop(-1)
	if a.slotWidth(top) != 1 || a.slotWidth(middle) != 1 || a.slotWidth(bottom) != 1 {
		panic("dup_x2 form 1 needs category-1 values")
	}
	a.push(top)
	a.push(bottom)
	a.push(middle)
	a.push(top)
	a.u8(0x5b)
}
