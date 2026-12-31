package graal

import (
	"bytes"
	"fmt"
)

func labelTargeted(a *assembler, pc int) bool {
	for label, at := range a.labels {
		if at == pc && a.targets[label] {
			return true
		}
	}
	return false
}

func (a *assembler) stackMapAttribute() ([]byte, error) {
	a.wideFrames = nil
	var needed []frameSnap
	seen := map[int]bool{}
	for _, frame := range a.frames {
		name := ""
		for label, pc := range a.labels {
			if pc == frame.pc {
				name = label
				break
			}
		}
		if name == "" || seen[frame.pc] {
			continue
		}
		if frame.pc == 0 && !labelTargeted(a, 0) {
			continue
		}
		seen[frame.pc] = true
		needed = append(needed, frame)
	}
	if len(needed) == 0 {
		return nil, nil
	}
	for i := 1; i < len(needed); i++ {
		if needed[i].pc < needed[i-1].pc {
			return nil, fmt.Errorf("stack map frames are out of order")
		}
	}
	var buf bytes.Buffer
	writeU2(&buf, uint16(len(needed)))
	prev := -1
	var locals []vinfo
	for _, frame := range needed {
		delta := frame.pc
		if prev >= 0 {
			delta = frame.pc - prev - 1
		}
		prev = frame.pc
		if delta < 0 || delta > 65535 {
			return nil, fmt.Errorf("stack map offset %d", delta)
		}
		buf.WriteByte(255)
		writeU2(&buf, uint16(delta))
		var err error
		locals, err = encodeLocals(locals[:0], frame.locals)
		if err != nil {
			return nil, err
		}
		if err := writeVerificationList(&buf, a.pool, locals, &a.wideFrames); err != nil {
			return nil, err
		}
		if err := writeVerificationList(&buf, a.pool, frame.stack, &a.wideFrames); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

// encodeLocals appends the entries of a frame to out.
func encodeLocals(out, slots []vinfo) ([]vinfo, error) {
	for i := 0; i < len(slots); {
		switch slots[i].kind {
		case vtLong, vtDouble:
			if i+1 >= len(slots) || slots[i+1].kind != vtPad {
				return nil, fmt.Errorf("long local at slot %d is missing its second slot", i)
			}
			out = append(out, slots[i])
			i += 2
		case vtPad:
			return nil, fmt.Errorf("stack map hit a long padding slot at %d", i)
		case vtInt, vtFloat, vtTop, vtObject, vtNull:
			out = append(out, slots[i])
			i++
		default:
			return nil, fmt.Errorf("unknown local kind %d", slots[i].kind)
		}
	}
	return out, nil
}

func writeVerificationList(buf *bytes.Buffer, pool *constPool, items []vinfo, wide *[]wideConst) error {
	writeU2(buf, uint16(len(items)))
	for _, item := range items {
		switch item.kind {
		case vtTop:
			buf.WriteByte(0)
		case vtNull:
			buf.WriteByte(5)
		case vtInt:
			buf.WriteByte(1)
		case vtFloat:
			buf.WriteByte(2)
		case vtDouble:
			buf.WriteByte(3)
		case vtLong:
			buf.WriteByte(4)
		case vtObject:
			buf.WriteByte(7)
			index := pool.classIndex(item.class)
			if index > 0xffff {
				*wide = append(*wide, wideConst{at: buf.Len(), index: index})
			}
			writeU2(buf, uint16(index))
		default:
			return fmt.Errorf("cannot encode verification type %d", item.kind)
		}
	}
	return nil
}
