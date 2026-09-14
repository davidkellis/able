package main

import (
	"math"
	"strings"
	"testing"
)

func TestCheckedArithmeticFailures(t *testing.T) {
	if _, failure := checkedAddI32(math.MaxInt32, 1); failure == nil {
		t.Fatal("checkedAddI32 did not report overflow")
	}
	if _, failure := checkedShiftLeftI32(1, 32); failure == nil {
		t.Fatal("checkedShiftLeftI32 did not report an invalid shift")
	}
}

func TestNestedArrayBoundsFailure(t *testing.T) {
	board := newArray[*array[int32]]()
	board.push(newArray[int32]())
	if _, failure := board.elements[0].get(0); failure == nil || failure.kind != controlIndex {
		t.Fatalf("nested bounds failure = %#v", failure)
	}
}

func TestSolveKnownBoard(t *testing.T) {
	const puzzle = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
	board, failure := parseBoard(puzzle)
	if failure != nil {
		t.Fatal(failure.message)
	}
	solved, failure := solveBoard(board)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if !solved {
		t.Fatal("known board was not solved")
	}
	output, failure := boardString(board)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if len(output) != 81 || strings.Contains(output, "0") {
		t.Fatalf("invalid solved board %q", output)
	}
}

func TestParsePositiveOverflow(t *testing.T) {
	if _, failure := parsePositiveI32("2147483648"); failure == nil {
		t.Fatal("parsePositiveI32 did not report overflow")
	}
}
