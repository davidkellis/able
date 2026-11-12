package graal

import "fmt"

// Keep the complete invalid-index domain explicit. For a binary selector,
// known low bits can fold this guard before the remaining one-bit branch.
func (a *assembler) binarySwitch(labels []string, fallback string) {
	index := a.pop(vtInt)
	prefix := append([]vinfo(nil), a.stack...)
	a.push(index)
	original := append([]vinfo(nil), a.stack...)
	invalid := fmt.Sprintf("$binary_invalid_%d", len(a.code))
	zero := fmt.Sprintf("$binary_zero_%d", len(a.code))
	a.dup()
	a.iconst(-2)
	a.iand()
	a.ifBranch(0x9a, invalid)
	a.ifBranch(0x99, zero)
	a.gotoWide(labels[1])
	a.label(zero)
	a.gotoWide(labels[0])
	a.setStack(original)
	a.label(invalid)
	a.pop(vtInt)
	a.u8(0x57)
	a.gotoWide(fallback)
	a.setStack(prefix)
}
func (a *assembler) gotoWide(label string) {
	base := len(a.code)
	a.u8(0xc8)
	a.targets[label] = true
	a.widePatches = append(a.widePatches, widePatch{base, len(a.code), label})
	a.code = append(a.code, 0, 0, 0, 0)
}
