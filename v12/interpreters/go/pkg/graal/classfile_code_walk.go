package graal

import (
	"encoding/binary"
	"fmt"
)

// constRemap maps a constant pool index of one class to the index of the same
// constant in another class's pool. Collecting callers return it unchanged.
type constRemap func(index int) (int, error)

// remapCodeAttribute rewrites every constant pool reference of a method's Code
// attribute: the attribute names, instruction operands, exception catch types
// and StackMapTable class entries. Instruction lengths never change, so
// branch offsets, switch padding and line numbers stay valid. Only the
// attributes the assembler emits are accepted; names reads an attribute name
// from the source pool.
func remapCodeAttribute(attr []byte, wide map[int]int, names func(index int) string, remap constRemap) ([]byte, error) {
	out := append([]byte(nil), attr...)
	rw := &codeRewriter{out: out, wide: wide, remap: remap}
	if len(out) < 18 {
		return nil, fmt.Errorf("truncated Code attribute")
	}
	if err := rw.u2(0); err != nil {
		return nil, err
	}
	if int(binary.BigEndian.Uint32(out[2:6])) != len(out)-6 {
		return nil, fmt.Errorf("Code attribute length mismatch")
	}
	codeLen := int(binary.BigEndian.Uint32(out[10:14]))
	codeStart := 14
	if codeStart+codeLen > len(out) {
		return nil, fmt.Errorf("truncated method code")
	}
	if err := rw.instructions(codeStart, codeLen); err != nil {
		return nil, err
	}
	at := codeStart + codeLen
	if at+2 > len(out) {
		return nil, fmt.Errorf("truncated exception table")
	}
	handlers := int(binary.BigEndian.Uint16(out[at:]))
	at += 2
	for i := 0; i < handlers; i++ {
		if at+8 > len(out) {
			return nil, fmt.Errorf("truncated exception table")
		}
		if binary.BigEndian.Uint16(out[at+6:]) != 0 {
			if err := rw.u2(at + 6); err != nil {
				return nil, err
			}
		}
		at += 8
	}
	if at+2 > len(out) {
		return nil, fmt.Errorf("truncated Code attributes")
	}
	count := int(binary.BigEndian.Uint16(out[at:]))
	at += 2
	for i := 0; i < count; i++ {
		if at+6 > len(out) {
			return nil, fmt.Errorf("truncated Code attribute header")
		}
		name := rw.index(at)
		size := int(binary.BigEndian.Uint32(out[at+2:]))
		body := at + 6
		if body+size > len(out) {
			return nil, fmt.Errorf("truncated Code attribute body")
		}
		kind := names(name)
		if err := rw.u2(at); err != nil {
			return nil, err
		}
		switch kind {
		case "StackMapTable":
			if err := rw.stackMap(body, size); err != nil {
				return nil, err
			}
		case "LineNumberTable":
		default:
			return nil, fmt.Errorf("unsupported Code attribute %q", kind)
		}
		at = body + size
	}
	if at != len(out) {
		return nil, fmt.Errorf("trailing bytes after Code attributes")
	}
	return out, nil
}

// codeRewriter edits a copy of a Code attribute in place; offsets are
// attribute offsets, the keys of wide.
type codeRewriter struct {
	out   []byte
	wide  map[int]int
	remap constRemap
}

// index reads the constant index stored at an attribute offset.
func (rw *codeRewriter) index(at int) int {
	if index, ok := rw.wide[at]; ok {
		return index
	}
	return int(binary.BigEndian.Uint16(rw.out[at:]))
}

func (rw *codeRewriter) u2(at int) error {
	index, err := rw.remap(rw.index(at))
	if err != nil {
		return err
	}
	if index <= 0 || index > 0xffff {
		return fmt.Errorf("constant index %d out of range", index)
	}
	binary.BigEndian.PutUint16(rw.out[at:], uint16(index))
	return nil
}

func remapU2(buf []byte, at int, remap constRemap) error {
	index, err := remap(int(binary.BigEndian.Uint16(buf[at:])))
	if err != nil {
		return err
	}
	if index <= 0 || index > 0xffff {
		return fmt.Errorf("constant index %d out of range", index)
	}
	binary.BigEndian.PutUint16(buf[at:], uint16(index))
	return nil
}

func (rw *codeRewriter) instructions(start, length int) error {
	code := rw.out[start : start+length]
	for pc := 0; pc < len(code); {
		op := code[pc]
		size, err := instructionSize(code, pc)
		if err != nil {
			return err
		}
		if pc+size > len(code) {
			return fmt.Errorf("truncated instruction 0x%02x at %d", op, pc)
		}
		switch {
		case op == 0x12: // ldc: a one-byte index
			index, err := rw.remap(int(code[pc+1]))
			if err != nil {
				return err
			}
			if index <= 0 || index > 0xff {
				return fmt.Errorf("ldc constant index %d out of range", index)
			}
			code[pc+1] = byte(index)
		case op == 0x13 || op == 0x14 || (op >= 0xb2 && op <= 0xbb) || op == 0xbd || op == 0xc0 || op == 0xc1 || op == 0xc5:
			if err := rw.u2(start + pc + 1); err != nil {
				return err
			}
		}
		pc += size
	}
	return nil
}

// instructionSize is the length of the instruction at pc, operands included.
func instructionSize(code []byte, pc int) (int, error) {
	op := code[pc]
	switch {
	case op <= 0x0f:
		return 1, nil
	case op == 0x10, op == 0x12:
		return 2, nil
	case op == 0x11, op == 0x13, op == 0x14:
		return 3, nil
	case op >= 0x15 && op <= 0x19:
		return 2, nil
	case op >= 0x1a && op <= 0x35:
		return 1, nil
	case op >= 0x36 && op <= 0x3a:
		return 2, nil
	case op >= 0x3b && op <= 0x83:
		return 1, nil
	case op == 0x84:
		return 3, nil
	case op >= 0x85 && op <= 0x98:
		return 1, nil
	case op >= 0x99 && op <= 0xa8:
		return 3, nil
	case op == 0xa9:
		return 2, nil
	case op == 0xaa:
		base := (pc + 4) &^ 3
		if base+12 > len(code) {
			return 0, fmt.Errorf("truncated tableswitch at %d", pc)
		}
		low := int32(binary.BigEndian.Uint32(code[base+4:]))
		high := int32(binary.BigEndian.Uint32(code[base+8:]))
		if high < low {
			return 0, fmt.Errorf("invalid tableswitch at %d", pc)
		}
		return base + 12 + 4*int(int64(high)-int64(low)+1) - pc, nil
	case op == 0xab:
		base := (pc + 4) &^ 3
		if base+8 > len(code) {
			return 0, fmt.Errorf("truncated lookupswitch at %d", pc)
		}
		pairs := int32(binary.BigEndian.Uint32(code[base+4:]))
		if pairs < 0 {
			return 0, fmt.Errorf("invalid lookupswitch at %d", pc)
		}
		return base + 8 + 8*int(pairs) - pc, nil
	case op >= 0xac && op <= 0xb1:
		return 1, nil
	case op >= 0xb2 && op <= 0xb8:
		return 3, nil
	case op == 0xb9, op == 0xba:
		return 5, nil
	case op == 0xbb:
		return 3, nil
	case op == 0xbc:
		return 2, nil
	case op == 0xbd:
		return 3, nil
	case op == 0xbe, op == 0xbf:
		return 1, nil
	case op == 0xc0, op == 0xc1:
		return 3, nil
	case op == 0xc2, op == 0xc3:
		return 1, nil
	case op == 0xc4:
		if pc+1 >= len(code) {
			return 0, fmt.Errorf("truncated wide at %d", pc)
		}
		if code[pc+1] == 0x84 {
			return 6, nil
		}
		return 4, nil
	case op == 0xc5:
		return 4, nil
	case op == 0xc6, op == 0xc7:
		return 3, nil
	case op == 0xc8, op == 0xc9:
		return 5, nil
	}
	return 0, fmt.Errorf("unknown opcode 0x%02x at %d", op, pc)
}

func (rw *codeRewriter) stackMap(start, size int) error {
	table := rw.out[start : start+size]
	if len(table) < 2 {
		return fmt.Errorf("truncated StackMapTable")
	}
	entries := int(binary.BigEndian.Uint16(table))
	at := 2
	var err error
	types := func(n int) {
		for i := 0; i < n && err == nil; i++ {
			at, err = rw.verificationType(table, start, at)
		}
	}
	need := func(n int) bool {
		if at+n > len(table) {
			err = fmt.Errorf("truncated StackMapTable frame")
			return false
		}
		return true
	}
	for i := 0; i < entries && err == nil; i++ {
		if !need(1) {
			break
		}
		frame := table[at]
		at++
		switch {
		case frame <= 63:
		case frame <= 127:
			types(1)
		case frame == 247:
			if need(2) {
				at += 2
				types(1)
			}
		case frame >= 248 && frame <= 251:
			if need(2) {
				at += 2
			}
		case frame >= 252 && frame <= 254:
			if need(2) {
				at += 2
				types(int(frame) - 251)
			}
		case frame == 255:
			if need(4) {
				locals := int(binary.BigEndian.Uint16(table[at+2:]))
				at += 4
				types(locals)
				if err == nil && need(2) {
					stack := int(binary.BigEndian.Uint16(table[at:]))
					at += 2
					types(stack)
				}
			}
		default:
			err = fmt.Errorf("reserved StackMapTable frame type %d", frame)
		}
	}
	if err == nil && at != len(table) {
		err = fmt.Errorf("trailing bytes in StackMapTable")
	}
	return err
}

func (rw *codeRewriter) verificationType(table []byte, start, at int) (int, error) {
	if at >= len(table) {
		return at, fmt.Errorf("truncated verification type")
	}
	tag := table[at]
	switch tag {
	case 7: // Object_variable_info
		if at+3 > len(table) {
			return at, fmt.Errorf("truncated verification type")
		}
		return at + 3, rw.u2(start + at + 1)
	case 8: // Uninitialized_variable_info
		if at+3 > len(table) {
			return at, fmt.Errorf("truncated verification type")
		}
		return at + 3, nil
	}
	if tag > 8 {
		return at, fmt.Errorf("unknown verification type %d", tag)
	}
	return at + 1, nil
}
