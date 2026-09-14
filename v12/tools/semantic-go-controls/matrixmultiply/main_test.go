package main

import (
	"math"
	"testing"
)

func TestArrayCapacityAndBounds(t *testing.T) {
	values, failure := withCapacity[int32](4)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if len(values.elements) != 0 || cap(values.elements) != 4 {
		t.Fatalf("withCapacity length/capacity = %d/%d", len(values.elements), cap(values.elements))
	}
	values.push(7)
	if got, getFailure := arrayGet(values, 0); getFailure != nil || got != 7 {
		t.Fatalf("arrayGet(0) = %d, %#v", got, getFailure)
	}
	if _, getFailure := arrayGet(values, 1); getFailure == nil || getFailure.kind != controlIndex {
		t.Fatalf("arrayGet out of bounds = %#v", getFailure)
	}
}

func TestCheckedI32Overflow(t *testing.T) {
	if _, failure := checkedAddI32(math.MaxInt32, 1); failure == nil || failure.kind != controlOverflow {
		t.Fatalf("checkedAddI32 overflow = %#v", failure)
	}
}

func TestBuildMatrixCapacityAndLength(t *testing.T) {
	matrix, failure := buildMatrix(4)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if len(matrix.elements) != 4 || cap(matrix.elements) != 4 {
		t.Fatalf("matrix length/capacity = %d/%d", len(matrix.elements), cap(matrix.elements))
	}
	for index, row := range matrix.elements {
		if len(row.elements) != 4 || cap(row.elements) != 4 {
			t.Fatalf("row %d length/capacity = %d/%d", index, len(row.elements), cap(row.elements))
		}
	}
}

func TestMatmulRejectsRaggedRows(t *testing.T) {
	a := &array[*array[float64]]{elements: []*array[float64]{
		{elements: []float64{1, 2}},
		{elements: []float64{3, 4}},
	}}
	b := &array[*array[float64]]{elements: []*array[float64]{
		{elements: []float64{1}},
		{elements: []float64{2, 3}},
	}}
	if _, failure := matmul(a, b); failure == nil || failure.kind != controlIndex {
		t.Fatalf("ragged matmul failure = %#v", failure)
	}
}

func TestCalculateSmall(t *testing.T) {
	if value, failure := calculate(4); failure != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		t.Fatalf("calculate(4) = %v, %#v", value, failure)
	}
}
