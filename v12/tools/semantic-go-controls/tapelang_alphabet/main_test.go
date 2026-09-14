package main

import (
	"math"
	"testing"
)

func TestCheckedI32Overflow(t *testing.T) {
	if _, failure := checkedAddI32(math.MaxInt32, 1); failure == nil {
		t.Fatal("checkedAddI32 did not report overflow")
	}
}

func TestSlotsPreserveKernelBoundsBehavior(t *testing.T) {
	values, failure := withCapacity[int32](1)
	if failure != nil {
		t.Fatal(failure.message)
	}
	values.push(7)
	if got := values.readSlot(-1); got != 0 {
		t.Fatalf("readSlot(-1) = %d", got)
	}
	values.writeSlot(-1, 9)
	if got := values.readSlot(0); got != 7 {
		t.Fatalf("out-of-bounds write changed slot: %d", got)
	}
}

func TestExecuteSmallProgram(t *testing.T) {
	parsed, failure := parse([]byte("+++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++o"))
	if failure != nil {
		t.Fatal(failure.message)
	}
	output, failure := execute(parsed)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if string(output) != "A" {
		t.Fatalf("output = %q", output)
	}
}
