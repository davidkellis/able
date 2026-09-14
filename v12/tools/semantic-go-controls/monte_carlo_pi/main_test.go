package main

import (
	"math"
	"testing"
)

func TestCheckedI64ArithmeticAndEuclideanDivMod(t *testing.T) {
	if got, failure := checkedMulI64(48271, 42); failure != nil || got != 2027382 {
		t.Fatalf("checkedMulI64(48271, 42) = %d, %#v", got, failure)
	}
	if _, failure := checkedMulI64(math.MaxInt64, 2); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("checkedMulI64 overflow = %#v", failure)
	}
	for _, test := range []struct {
		dividend  int64
		divisor   int64
		quotient  int64
		remainder int64
	}{
		{dividend: -7, divisor: 3, quotient: -3, remainder: 2},
		{dividend: 7, divisor: -3, quotient: -2, remainder: 1},
		{dividend: -7, divisor: -3, quotient: 3, remainder: 2},
		{dividend: 7, divisor: 3, quotient: 2, remainder: 1},
	} {
		quotient, remainder, failure := checkedDivModI64(test.dividend, test.divisor)
		if failure != nil || quotient != test.quotient || remainder != test.remainder {
			t.Fatalf(
				"checkedDivModI64(%d, %d) = %d, %d, %#v",
				test.dividend,
				test.divisor,
				quotient,
				remainder,
				failure,
			)
		}
	}
	if _, _, failure := checkedDivModI64(1, 0); failure == nil || failure.kind != controlDivision {
		t.Fatalf("zero-divisor failure = %#v", failure)
	}
	if _, _, failure := checkedDivModI64(math.MinInt64, -1); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("minimum/-1 failure = %#v", failure)
	}
}

func TestApproxPiDeterministic(t *testing.T) {
	tests := []struct {
		throws int32
		want   float64
	}{
		{throws: 1000, want: 3.168},
		{throws: 10000, want: 3.1576},
		{throws: 100000, want: 3.15176},
	}
	for _, test := range tests {
		got, failure := approxPi(test.throws)
		if failure != nil || got != test.want {
			t.Fatalf("approxPi(%d) = %v, %#v, want %v", test.throws, got, failure, test.want)
		}
	}
}
