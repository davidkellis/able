package main

import (
	"math"
	"testing"
)

func TestCheckedI64Arithmetic(t *testing.T) {
	if _, failure := checkedAddI64(math.MaxInt64, 1); failure == nil {
		t.Fatal("checkedAddI64 did not report addition overflow")
	}
	if _, failure := checkedMulI64(math.MaxInt64, 2); failure == nil {
		t.Fatal("checkedMulI64 did not report multiplication overflow")
	}
}

func TestWindowCapacityBoundsAndUpdates(t *testing.T) {
	window, failure := newTelemetryWindow[*sample](2)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if window.Len() != 0 || cap(window.slots.elements) != 2 {
		t.Fatalf("window length/capacity = %d/%d", window.Len(), cap(window.slots.elements))
	}
	value := &sample{sensor: 1}
	window.Push(value)
	if got, ok := window.Read(0); !ok || got != value {
		t.Fatalf("window.Read(0) = %#v, %v", got, ok)
	}
	if _, ok := window.Read(1); ok {
		t.Fatal("out-of-bounds read succeeded")
	}
	replacement := &sample{sensor: 2}
	if ok, writeFailure := window.Write(0, replacement); !ok || writeFailure != nil {
		t.Fatalf("window.Write(0) = %v, %#v", ok, writeFailure)
	}
	if window.updates != 1 {
		t.Fatalf("updates = %d", window.updates)
	}
}

func TestShortContractOutput(t *testing.T) {
	output, failure := calculate(shortRounds)
	if failure != nil {
		t.Fatal(failure.message)
	}
	const expected = "160000:128104:31896:128104:32024,32028,32025,32027:939045114:549240532:733988122"
	if output != expected {
		t.Fatalf("short output = %q", output)
	}
}
