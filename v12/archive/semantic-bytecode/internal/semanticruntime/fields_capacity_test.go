package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestCellFieldsPreserveSpareCapacityAndIsolation(t *testing.T) {
	values := make([]semanticabi.Cell, 1, 17)
	values[0] = immediateInteger(7)
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutArray, fields, "elements", values...); err != nil {
		t.Fatal(err)
	}
	if len(fields[0].Cells) != 1 || cap(fields[0].Cells) != 17 ||
		fields[0].Cells[0] != immediateInteger(7) {
		t.Fatalf("stored cells len=%d cap=%d values=%+v",
			len(fields[0].Cells), cap(fields[0].Cells), fields[0].Cells)
	}
	values[0] = immediateInteger(99)
	if fields[0].Cells[0] != immediateInteger(7) {
		t.Fatal("SetCells retained caller-owned storage")
	}
}

func TestOwnedCellFieldsRetainCarrierStorage(t *testing.T) {
	values := make([]semanticabi.Cell, 1, 17)
	values[0] = immediateInteger(7)
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	if err := setCellsOwned(semanticabi.LayoutArray, fields, "elements", values...); err != nil {
		t.Fatal(err)
	}
	if len(fields[0].Cells) != 1 || cap(fields[0].Cells) != 17 ||
		&fields[0].Cells[0] != &values[0] {
		t.Fatalf("owned cells len=%d cap=%d storage_retained=%v",
			len(fields[0].Cells), cap(fields[0].Cells),
			&fields[0].Cells[0] == &values[0])
	}
}

func TestHeapCellFieldCopiesPreserveSpareCapacityAndIsolation(t *testing.T) {
	values := make([]semanticabi.Cell, 1, 17)
	values[0] = immediateInteger(7)
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutArray, fields, "elements", values...); err != nil {
		t.Fatal(err)
	}
	heap := NewHeap()
	id, err := heap.AllocateLayout(semanticabi.LayoutArray, fields)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := heap.resolveSlot(id)
	if err != nil {
		t.Fatal(err)
	}
	if got := cap(slot.object.Fields[0].Cells); got != 17 {
		t.Fatalf("live capacity = %d, want 17", got)
	}
	fields[0].Cells[0] = immediateInteger(99)
	if slot.object.Fields[0].Cells[0] != immediateInteger(7) {
		t.Fatal("AllocateLayout retained caller-owned storage")
	}

	snapshot, err := heap.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	if got := cap(snapshot.Fields[0].Cells); got != 17 {
		t.Fatalf("snapshot capacity = %d, want 17", got)
	}
	snapshot.Fields[0].Cells[0] = immediateInteger(101)
	if slot.object.Fields[0].Cells[0] != immediateInteger(7) {
		t.Fatal("Resolve exposed live cell storage")
	}

	replacement := make([]semanticabi.Cell, 2, 23)
	replacement[0], replacement[1] = immediateInteger(11), immediateInteger(13)
	fields[0].Cells = replacement
	if err := heap.Mutate(id, fields); err != nil {
		t.Fatal(err)
	}
	if got := cap(slot.object.Fields[0].Cells); got != 23 {
		t.Fatalf("mutated capacity = %d, want 23", got)
	}
	replacement[0] = immediateInteger(103)
	if slot.object.Fields[0].Cells[0] != immediateInteger(11) {
		t.Fatal("Mutate retained caller-owned storage")
	}

	allocations := testing.AllocsPerRun(1_000, func() {
		cell, cellErr := heap.Cell(semanticabi.TagKindArray, id)
		if cellErr != nil {
			panic(cellErr)
		}
		cellCapacitySink = cell
	})
	if allocations != 0 {
		t.Fatalf("Array Cell allocations = %.2f, want 0", allocations)
	}
}

var cellCapacitySink semanticabi.Cell
