package runtime

import (
	"math"
	"testing"
)

func TestFormatFloatDisplay(t *testing.T) {
	cases := []struct {
		value float64
		typ   FloatType
		want  string
	}{
		{0, FloatF64, "0.0"},
		{math.Copysign(0, -1), FloatF64, "-0.0"},
		{1, FloatF64, "1.0"},
		{-2.5, FloatF64, "-2.5"},
		{0.1, FloatF64, "0.1"},
		{1.0 / 3.0, FloatF64, "0.3333333333333333"},
		{536870912, FloatF64, "536870912.0"},
		{123456789.5, FloatF64, "123456789.5"},
		{1e15, FloatF64, "1000000000000000.0"},
		{9999999999999998, FloatF64, "9999999999999998.0"},
		{1e16, FloatF64, "1e16"},
		{-1e16, FloatF64, "-1e16"},
		{1e21, FloatF64, "1e21"},
		{1.5e300, FloatF64, "1.5e300"},
		{0.0001, FloatF64, "0.0001"},
		{0.00001, FloatF64, "1e-5"},
		{1.5e-7, FloatF64, "1.5e-7"},
		{1e-10, FloatF64, "1e-10"},
		{5e-324, FloatF64, "5e-324"},
		{math.MaxFloat64, FloatF64, "1.7976931348623157e308"},
		{math.Inf(1), FloatF64, "inf"},
		{math.Inf(-1), FloatF64, "-inf"},
		{math.NaN(), FloatF64, "NaN"},
		{float64(float32(3.14)), FloatF32, "3.14"},
		{float64(float32(1e-5)), FloatF32, "1e-5"},
		{float64(float32(0.0001)), FloatF32, "0.0001"},
		{16777216, FloatF32, "16777216.0"},
		{float64(float32(1e16)), FloatF32, "1e16"},
		{float64(math.SmallestNonzeroFloat32), FloatF32, "1e-45"},
		{float64(math.MaxFloat32), FloatF32, "3.4028235e38"},
		{math.Inf(-1), FloatF32, "-inf"},
		// An exact tie between two shortest candidates keeps the even
		// digit, as Go's strconv and the JDK do.
		{2022824.25, FloatF32, "2022824.2"},
	}
	for _, tc := range cases {
		if got := FormatFloatDisplay(tc.value, tc.typ); got != tc.want {
			t.Errorf("FormatFloatDisplay(%v, %s) = %q, want %q", tc.value, tc.typ, got, tc.want)
		}
	}
}
