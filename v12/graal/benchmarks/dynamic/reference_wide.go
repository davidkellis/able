package main

import "math/bits"

type wideValue struct{ high, low uint64 }

func wideAdd(a, b wideValue) wideValue {
	low, carry := bits.Add64(a.low, b.low, 0)
	high, overflow := bits.Add64(a.high, b.high, carry)
	if overflow != 0 {
		panic("integer overflow")
	}
	return wideValue{high, low}
}
func wideWrappingMultiply(a, b wideValue) wideValue {
	high, low := bits.Mul64(a.low, b.low)
	return wideValue{high + a.high*b.low + a.low*b.high, low}
}
func wideLeft(value wideValue, count uint) wideValue {
	if count >= 128 {
		panic("shift out of range")
	}
	var result wideValue
	if count >= 64 {
		result.high = value.low << (count - 64)
	} else if count == 0 {
		return value
	} else {
		result = wideValue{value.high<<count | value.low>>(64-count), value.low << count}
	}
	if wideRight(result, count) != value {
		panic("integer overflow")
	}
	return result
}
func wideRight(value wideValue, count uint) wideValue {
	if count >= 128 {
		panic("shift out of range")
	}
	if count >= 64 {
		return wideValue{low: value.high >> (count - 64)}
	}
	if count == 0 {
		return value
	}
	return wideValue{value.high >> count, value.low>>count | value.high<<(64-count)}
}
func wideLess(a, b wideValue) bool { return a.high < b.high || (a.high == b.high && a.low < b.low) }
func wideDivide(a, b wideValue) (wideValue, wideValue) {
	if b.high|b.low == 0 {
		panic("division by zero")
	}
	if wideLess(a, b) {
		return wideValue{}, a
	}
	if a.high == 0 && b.high == 0 {
		return wideValue{low: a.low / b.low}, wideValue{low: a.low % b.low}
	}
	width := func(v wideValue) int {
		if v.high != 0 {
			return 64 + bits.Len64(v.high)
		}
		return bits.Len64(v.low)
	}
	shift := width(a) - width(b)
	aligned := wideLeft(b, uint(shift))
	var quotient wideValue
	for index := shift; index >= 0; index-- {
		if !wideLess(a, aligned) {
			low, borrow := bits.Sub64(a.low, aligned.low, 0)
			high, _ := bits.Sub64(a.high, aligned.high, borrow)
			a = wideValue{high, low}
			if index >= 64 {
				quotient.high |= 1 << uint(index-64)
			} else {
				quotient.low |= 1 << uint(index)
			}
		}
		aligned = wideRight(aligned, 1)
	}
	return quotient, a
}
func wideFromSigned(n int64) wideValue {
	if n < 0 {
		return wideValue{^uint64(0), uint64(n)}
	}
	return wideValue{low: uint64(n)}
}
func wideInteger(n int64) int64 {
	a := wideLeft(wideFromSigned(n), 64)
	b := wideValue{low: 18446744073709551613}
	value := wideWrappingMultiply(wideAdd(a, b), wideValue{low: 3})
	return int64(wideRight(value, 64).low) + (int64(value.low) & 65535)
}
func wideIntegerDivision(n int64) int64 {
	a := wideLeft(wideAdd(wideFromSigned(n), wideValue{low: 1}), 80)
	b := wideValue{high: 65536, low: 3}
	q, r := wideDivide(a, b)
	return int64(q.low) + int64(wideRight(r, 64).low)
}
