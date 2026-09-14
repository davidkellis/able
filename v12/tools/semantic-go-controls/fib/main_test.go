package main

import (
	"math"
	"testing"
)

func TestCheckedI32Arithmetic(t *testing.T) {
	if got, failure := checkedAddI32(1, 2); failure != nil || got != 3 {
		t.Fatalf("checkedAddI32(1, 2) = %d, %#v", got, failure)
	}
	if _, failure := checkedAddI32(math.MaxInt32, 1); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("checkedAddI32 overflow = %#v", failure)
	}
	if _, failure := checkedMulI32(math.MaxInt32, 10); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("checkedMulI32 overflow = %#v", failure)
	}
}

func TestFibSuccess(t *testing.T) {
	if got, failure := fib(10); failure != nil || got != 55 {
		t.Fatalf("fib(10) = %d, %#v", got, failure)
	}
}

func TestParsePositiveI32(t *testing.T) {
	if got, failure := parsePositiveI32("45"); failure != nil || got != 45 {
		t.Fatalf("parsePositiveI32(45) = %d, %#v", got, failure)
	}
	if got, failure := parsePositiveI32("4x"); failure != nil || got != 0 {
		t.Fatalf("parsePositiveI32(4x) = %d, %#v", got, failure)
	}
	if _, failure := parsePositiveI32("2147483648"); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("parsePositiveI32 overflow = %#v", failure)
	}
}
