package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestHostRegistryUpdateReusesOwnedBufferAndKeepsCallerIsolation(t *testing.T) {
	heap := NewHeap()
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
	id, err := heap.Hosts().Register(semanticabi.TagKindFuture, retained...)
	if err != nil {
		t.Fatal(err)
	}

	var updateErr error
	allocations := testing.AllocsPerRun(1_000, func() {
		updateErr = heap.Hosts().Update(id, retained...)
	})
	if updateErr != nil {
		t.Fatal(updateErr)
	}
	if allocations != 0 {
		t.Fatalf("steady host update allocations = %.2f, want 0", allocations)
	}

	wantFirst := retained[0]
	retained[0], _ = semanticabi.ImmediateCell(
		semanticabi.TagKindInteger,
		3,
		999,
	)
	object, err := heap.Hosts().Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	if object.Retained[0] != wantFirst {
		t.Fatal("host-retained cells alias caller-owned input")
	}

	if err := heap.Hosts().Update(id); err != nil {
		t.Fatal(err)
	}
	object, err = heap.Hosts().Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(object.Retained) != 0 {
		t.Fatalf("cleared retained cells = %d, want 0", len(object.Retained))
	}
}
