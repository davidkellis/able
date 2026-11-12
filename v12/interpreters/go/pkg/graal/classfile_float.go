package graal

import (
	"encoding/binary"
	"math"
)

// Float constants retain their IEEE bits, including the sign of zero.
func (a *assembler) floatConst(value float64, typ vinfo) {
	var body []byte
	var tag byte
	width := 1
	if typ.kind == vtFloat {
		body = make([]byte, 4)
		binary.BigEndian.PutUint32(body, math.Float32bits(float32(value)))
		tag = 4
	} else {
		body = make([]byte, 8)
		binary.BigEndian.PutUint64(body, math.Float64bits(value))
		tag, width = 6, 2
	}
	index := a.pool.add(tag, body, width)
	if width == 2 {
		a.insnIndex(0x14, index) // ldc2_w
	} else {
		a.insnIndex(0x13, index) // ldc_w
	}
	a.push(typ)
}

func (a *assembler) floatLoad(slot int, typ vinfo) {
	op := byte(0x17)
	if typ.kind == vtDouble {
		op = 0x18
	}
	a.localInstruction(op, slot, a.slotWidth(typ))
	a.push(typ)
	if end := slot + a.slotWidth(typ); end > a.maxLocal {
		a.maxLocal = end
	}
}

func (a *assembler) floatStore(slot int, typ vinfo) {
	a.pop(typ.kind)
	op := byte(0x38)
	if typ.kind == vtDouble {
		op = 0x39
	}
	a.localInstruction(op, slot, a.slotWidth(typ))
	a.noteLocal(slot, typ)
}

func (a *assembler) floatPop(typ vinfo) {
	a.pop(typ.kind)
	if typ.kind == vtDouble {
		a.u8(0x58)
	} else {
		a.u8(0x57)
	}
}

func (a *assembler) floatReturn(typ vinfo) {
	a.pop(typ.kind)
	if typ.kind == vtDouble {
		a.u8(0xaf)
	} else {
		a.u8(0xae)
	}
	a.stack = nil
}

func (a *assembler) floatOp(op byte, typ vinfo) {
	a.pop(typ.kind)
	a.pop(typ.kind)
	a.u8(op)
	a.push(typ)
}

func (a *assembler) floatNeg(typ vinfo) {
	a.pop(typ.kind)
	if typ.kind == vtDouble {
		a.u8(0x77)
	} else {
		a.u8(0x76)
	}
	a.push(typ)
}

func (a *assembler) floatCompare(typ vinfo, nanGreater bool) {
	a.pop(typ.kind)
	a.pop(typ.kind)
	op := byte(0x95) // fcmpl
	if typ.kind == vtDouble {
		op = 0x97
	}
	if nanGreater {
		op++
	}
	a.u8(op)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) numericConvert(from, to valType) {
	if from.kind == kindWide {
		if to.kind == kindWide {
			return
		}
		if to.kind == kindLong {
			a.getfield(wideClass, "low", "J")
			return
		}
		if to.floating() {
			a.iconst(boolInt(from.unsigned))
			name := "toDouble"
			if to.kind == kindFloat {
				name = "toFloat"
			}
			a.invoke(0xb8, wideClass, name, "("+from.descriptor()+"Z)"+to.descriptor(), false)
			return
		}
	}
	if from.kind == kindLong && to.kind == kindWide {
		a.iconst(boolInt(from.unsigned))
		a.invoke(0xb8, wideClass, "fromLong", "(JZ)"+to.descriptor(), false)
		return
	}
	if from.kind == kindLong && to.kind == kindLong {
		return
	}
	if from.kind == kindLong && from.unsigned && from.bits() == 64 && to.floating() {
		a.invoke(0xb8, "able/prog/Numerics", "unsignedDouble", "(J)D", false)
		a.numericConvert(doubleType(), to)
		return
	}
	if from.same(to) {
		return
	}
	ops := map[[2]kindTag]byte{
		{kindLong, kindFloat}: 0x89, {kindLong, kindDouble}: 0x8a,
		{kindFloat, kindDouble}: 0x8d, {kindDouble, kindFloat}: 0x90,
	}
	op, ok := ops[[2]kindTag{from.kind, to.kind}]
	if !ok {
		panic("unsupported primitive conversion")
	}
	a.pop(from.vinfo().kind)
	a.u8(op)
	a.push(to.vinfo())
}
