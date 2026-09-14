package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var hostRetainedBufferFeasibilitySink []semanticabi.Cell

func copyHostRetainedCells(_ []semanticabi.Cell, retained []semanticabi.Cell) []semanticabi.Cell {
	return append([]semanticabi.Cell(nil), retained...)
}

func reuseHostRetainedCells(owned []semanticabi.Cell, retained []semanticabi.Cell) []semanticabi.Cell {
	return append(owned[:0], retained...)
}

func TestHostRetainedBufferReuseFeasibilityPreservesOwnershipWithoutSteadyAllocation(t *testing.T) {
	retained := make([]semanticabi.Cell, 32)
	for index := range retained {
		cell, err := semanticabi.ImmediateCell(
			semanticabi.TagKindInteger,
			3,
			uint64(index+1),
		)
		if err != nil {
			t.Fatal(err)
		}
		retained[index] = cell
	}

	owned := reuseHostRetainedCells(nil, retained)
	retained[0], _ = semanticabi.ImmediateCell(
		semanticabi.TagKindInteger,
		3,
		999,
	)
	if owned[0] == retained[0] {
		t.Fatal("reused host buffer aliases caller-owned cells")
	}

	copyAllocs := testing.AllocsPerRun(1_000, func() {
		hostRetainedBufferFeasibilitySink = copyHostRetainedCells(
			hostRetainedBufferFeasibilitySink,
			retained,
		)
	})
	hostRetainedBufferFeasibilitySink = make(
		[]semanticabi.Cell,
		0,
		len(retained),
	)
	reuseAllocs := testing.AllocsPerRun(1_000, func() {
		hostRetainedBufferFeasibilitySink = reuseHostRetainedCells(
			hostRetainedBufferFeasibilitySink,
			retained,
		)
	})
	if copyAllocs < 1 {
		t.Fatalf("fresh-copy allocations = %.2f, want at least 1", copyAllocs)
	}
	if reuseAllocs != 0 {
		t.Fatalf("reused-buffer allocations = %.2f, want 0", reuseAllocs)
	}
}
