package graal

import (
	"encoding/binary"
	"fmt"
)

type widePatch struct {
	base, operand int
	label         string
}

func (a *assembler) tableSwitch(labels []string, fallback string) {
	if len(labels) == 2 {
		a.binarySwitch(labels, fallback)
		return
	}
	if len(labels) == 0 {
		panic("empty tableswitch")
	}
	a.pop(vtInt)
	base := len(a.code)
	a.u8(0xaa)
	for len(a.code)%4 != 0 {
		a.u8(0)
	}
	addTarget := func(label string) {
		a.targets[label] = true
		a.widePatches = append(a.widePatches, widePatch{base, len(a.code), label})
		a.code = append(a.code, 0, 0, 0, 0)
	}
	addTarget(fallback)
	var bounds [8]byte // low = 0, high = len(labels)-1
	binary.BigEndian.PutUint32(bounds[4:], uint32(len(labels)-1))
	a.code = append(a.code, bounds[:]...)
	for _, label := range labels {
		addTarget(label)
	}
}

func (a *assembler) patchWideBranches() error {
	for _, patch := range a.widePatches {
		target, ok := a.labels[patch.label]
		if !ok {
			return fmt.Errorf("undefined switch target %s", patch.label)
		}
		binary.BigEndian.PutUint32(a.code[patch.operand:patch.operand+4], uint32(int32(target-patch.base)))
	}
	return nil
}
