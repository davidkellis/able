package graal

// The Code attribute counts local slots with u2. Category-2 values need
// both their starting slot and its successor within that count.
func (a *assembler) localInstruction(op byte, slot, width int) {
	if slot < 0 || slot > 65535-width {
		panic("local slot out of range")
	}
	if slot > 255 {
		a.u8(0xc4) // wide
		a.insnIndex(op, slot)
		return
	}
	a.u8(op)
	a.u8(byte(slot))
}
