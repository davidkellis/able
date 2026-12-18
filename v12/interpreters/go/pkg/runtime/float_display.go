package runtime

import (
	"math"
	"strconv"
)

// FormatFloatDisplay renders a float by the Display rule of spec §14.1.7:
// the shortest decimal digits that read back as the same value of the
// float's own type, in plain decimal with a fractional part when the
// magnitude is zero or in [1e-4, 1e16), otherwise as d.ddde-x (lower-case
// e, no '+', no leading exponent zeros); inf, -inf and NaN otherwise.
// This is Rust's `{:?}` for f64 and f32, whose bounds are compared in the
// float's own type.
func FormatFloatDisplay(value float64, typ FloatType) string {
	var buf [40]byte
	return string(AppendFloatDisplay(buf[:0], value, typ))
}

// AppendFloatDisplay appends FormatFloatDisplay(value, typ) to dst.
func AppendFloatDisplay(dst []byte, value float64, typ FloatType) []byte {
	switch {
	case math.IsNaN(value):
		return append(dst, "NaN"...)
	case math.IsInf(value, 1):
		return append(dst, "inf"...)
	case math.IsInf(value, -1):
		return append(dst, "-inf"...)
	}
	bits := 64
	plain := false
	if typ == FloatF32 {
		bits = 32
		narrow := float32(value)
		if math.IsInf(float64(narrow), 0) {
			// An f32 value that overflowed its type in a host conversion.
			if narrow > 0 {
				return append(dst, "inf"...)
			}
			return append(dst, "-inf"...)
		}
		value = float64(narrow)
		abs := float32(math.Abs(value))
		plain = abs == 0 || (abs >= float32(1e-4) && abs < float32(1e16))
	} else {
		abs := math.Abs(value)
		plain = abs == 0 || (abs >= 1e-4 && abs < 1e16)
	}
	if plain {
		start := len(dst)
		dst = strconv.AppendFloat(dst, value, 'f', -1, bits)
		for _, c := range dst[start:] {
			if c == '.' {
				return dst
			}
		}
		return append(dst, '.', '0')
	}
	// strconv writes "d.ddde+XX"/"d.ddde-XX": drop the '+' and the
	// exponent's leading zeros.
	start := len(dst)
	dst = strconv.AppendFloat(dst, value, 'e', -1, bits)
	mark := start
	for dst[mark] != 'e' {
		mark++
	}
	out := mark + 1
	in := mark + 1
	if dst[in] == '-' {
		out++
	}
	in++
	for in < len(dst)-1 && dst[in] == '0' {
		in++
	}
	n := copy(dst[out:], dst[in:])
	return dst[:out+n]
}
