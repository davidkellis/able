package clr

import (
	"math"
	"math/big"
	"math/bits"
	"strconv"
)

// A division by a constant is a multiplication by its reciprocal. RyuJIT makes
// one that is right for every number of 64 bits, and repairs the result behind
// it. When the largest number that can come is known (spans.go) there is mostly
// a reciprocal that needs no repair. In a chain of remainders, as random
// numbers are made, each instruction less is a gain.

// reciprocal tells how to divide 0 to most by d: multiply by factor, and take
// the product without its lowest bits. high says that the product has 128 bits
// of which the upper 64 are taken first.
type reciprocal struct {
	factor uint64
	shift  int
	high   bool
}

// reciprocalOf finds one; false if none does without repair.
//
// With factor = ceil(2^p / d) and e = factor*d - 2^p, the product n*factor is
// 2^p * (n/d + n*e/(d * 2^p)). The quotient is right as long as the second part
// does not reach the next 1/d: n*e < 2^p.
func reciprocalOf(most, d int64) (reciprocal, bool) {
	if d < 3 || d&(d-1) == 0 {
		return reciprocal{}, false // a shift
	}
	n, by := big.NewInt(most), big.NewInt(d)
	find := func(p int) (*big.Int, bool) {
		power := new(big.Int).Lsh(big.NewInt(1), uint(p))
		factor, rest := new(big.Int).DivMod(power, by, new(big.Int))
		if rest.Sign() != 0 {
			factor.Add(factor, big.NewInt(1))
		}
		e := new(big.Int).Mul(factor, by)
		e.Sub(e, power)
		return factor, e.Mul(e, n).Cmp(power) < 0
	}
	for p := 1; p < 64; p++ {
		if factor, ok := find(p); ok {
			if new(big.Int).Mul(factor, n).BitLen() > 64 {
				break
			}
			return reciprocal{factor.Uint64(), p, false}, true
		}
	}
	for p := 64; p < 128; p++ {
		if factor, ok := find(p); ok {
			return reciprocal{factor.Uint64(), p - 64, true}, factor.BitLen() <= 64
		}
	}
	return reciprocal{}, false
}

// foldOf tells whether the remainder of 0 to most by d is better found without
// a multiplication. If d is 2^k - 1, then 2^k leaves 1, so that the bits above
// the lowest k may be added to those: n = h*2^k + l leaves what h + l leaves,
// and that is less than 2*d if h < d. To take d away once more is seldom
// necessary if h is small against d; else the processor would guess it wrong.
func foldOf(most, d int64) (k int, ok bool) {
	k = bits.Len64(uint64(d))
	return k, d >= 3 && d&(d+1) == 0 && most>>k <= d>>4
}

// divide is a division of numbers that are not negative: "div" or "rem".
func (e *emitter) divide(name string, a, b item, kind string) {
	most, by, short := e.spans.division(e.at)
	if by.lo == by.hi {
		b = item{typ: "i8", n: by.lo} // wherever it is kept
		if by.hi <= math.MaxInt32 {
			b.typ = "i4"
		}
		if k, ok := foldOf(most, b.n); ok && name == "rem" {
			e.push(a, "i8")
			e.put("ldc.i8", strconv.FormatInt(b.n, 10))
			e.put("ldc.i4", strconv.Itoa(k))
			e.callRuntime("C:able/net/Ops", "fold", true, []string{"i8", "i8", "i4"})
			if kind == "i4" {
				e.put("conv.i4", "")
			}
			e.made(kind)
			return
		}
		if r, ok := reciprocalOf(most, b.n); ok {
			e.multiply(name, a, b, kind, r)
			return
		}
	}
	for _, it := range []item{a, b} {
		e.push(it, kind)
		if short && kind == "i8" {
			e.put("conv.u4", "") // takes a third of the time
		}
	}
	e.put(name+".un", "")
	if short && kind == "i8" {
		e.put("conv.u8", "")
	}
	e.made(kind)
}

func (e *emitter) multiply(name string, a, b item, kind string, r reciprocal) {
	if a.form != inSlot && a.form != inTemp {
		e.push(a, kind)
		a = e.temp(kind)
	}
	e.push(a, "i8")
	e.put("ldc.i8", strconv.FormatInt(int64(r.factor), 10))
	if r.high {
		e.callRuntime("C:able/net/Ops", "high", true, []string{"i8", "i8"})
	} else {
		e.put("mul", "")
	}
	if r.shift > 0 {
		e.put("ldc.i4", strconv.Itoa(r.shift))
		e.put("shr.un", "")
	}
	if kind == "i4" {
		e.put("conv.i4", "")
	}
	if name == "div" {
		e.made(kind)
		return
	}
	e.push(b, kind)
	e.put("mul", "")
	quotient := e.temp(kind)
	e.push(a, kind)
	e.push(quotient, kind)
	e.put("sub", "")
	e.made(kind)
}
