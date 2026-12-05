package semanticruntime

import (
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var immutableHeapBorrowFeasibilitySink uint64

func TestImmutableHeapBorrowFeasibilityPreservesSnapshotBoundary(t *testing.T) {
	heap, interfaceID, functionID := immutableHeapBorrowFixture(t)

	interfaceCopy, err := heap.Resolve(interfaceID)
	if err != nil {
		t.Fatal(err)
	}
	functionCopy, err := heap.Resolve(functionID)
	if err != nil {
		t.Fatal(err)
	}
	interfaceObject := immutableHeapBorrowObject(t, heap, interfaceID, semanticabi.LayoutInterfaceValue)
	functionObject := immutableHeapBorrowObject(t, heap, functionID, semanticabi.LayoutFunction)
	if !reflect.DeepEqual(interfaceCopy, *interfaceObject) ||
		!reflect.DeepEqual(functionCopy, *functionObject) {
		t.Fatal("immutable heap borrow disagrees with copied resolution")
	}

	interfaceCopy.Fields[2].Cells[0] = immediateInteger(999)
	resolvedAgain, err := heap.Resolve(interfaceID)
	if err != nil {
		t.Fatal(err)
	}
	if resolvedAgain.Fields[2].Cells[0] == interfaceCopy.Fields[2].Cells[0] {
		t.Fatal("Heap.Resolve stopped isolating its returned snapshot")
	}
	if got, want := immutableHeapBorrowChecksum(interfaceObject),
		immutableHeapBorrowChecksum(&resolvedAgain); got != want {
		t.Fatalf("borrow checksum = %d, copied checksum = %d", got, want)
	}
}

func TestImmutableHeapBorrowFeasibilityEliminatesInterfaceReadAllocations(t *testing.T) {
	heap, interfaceID, functionID := immutableHeapBorrowFixture(t)

	baselineAllocs := testing.AllocsPerRun(10_000, func() {
		interfaceObject, err := heap.Resolve(interfaceID)
		if err != nil {
			t.Fatal(err)
		}
		functionObject, err := heap.Resolve(functionID)
		if err != nil {
			t.Fatal(err)
		}
		immutableHeapBorrowFeasibilitySink =
			immutableHeapBorrowChecksum(&interfaceObject) +
				immutableHeapBorrowChecksum(&functionObject)
	})
	borrowAllocs := testing.AllocsPerRun(10_000, func() {
		interfaceObject, _, err := heap.resolveImmutableLayout(interfaceID, semanticabi.LayoutInterfaceValue)
		if err != nil {
			t.Fatal(err)
		}
		functionObject, _, err := heap.resolveImmutableLayout(functionID, semanticabi.LayoutFunction)
		if err != nil {
			t.Fatal(err)
		}
		immutableHeapBorrowFeasibilitySink =
			immutableHeapBorrowChecksum(interfaceObject) +
				immutableHeapBorrowChecksum(functionObject)
	})

	if baselineAllocs < 7 {
		t.Fatalf("copied interface/function reads allocated %.2f times, want at least 7", baselineAllocs)
	}
	if borrowAllocs != 0 {
		t.Fatalf("borrowed immutable reads allocated %.2f times, want 0", borrowAllocs)
	}
	t.Logf("copied allocations/read pair=%.2f borrowed=%.2f", baselineAllocs, borrowAllocs)
}

func TestImmutableHeapBorrowFeasibilityKeepsMutableLayoutsOnSnapshots(t *testing.T) {
	for _, layoutID := range []uint16{
		semanticabi.LayoutString,
		semanticabi.LayoutFunction,
		semanticabi.LayoutInterfaceValue,
		semanticabi.LayoutError,
	} {
		layout, ok := semanticabi.ObjectLayoutByID(layoutID)
		if !ok || layout.Mutability != semanticabi.LayoutImmutable {
			t.Fatalf("candidate layout %d is not immutable", layoutID)
		}
	}
	for _, layoutID := range []uint16{
		semanticabi.LayoutBindingCell,
		semanticabi.LayoutEnvironment,
		semanticabi.LayoutIterator,
		semanticabi.LayoutIteratorState,
	} {
		layout, ok := semanticabi.ObjectLayoutByID(layoutID)
		if !ok || layout.Mutability != semanticabi.LayoutMutable {
			t.Fatalf("snapshot-only layout %d is not mutable", layoutID)
		}
	}
	heap := NewHeap()
	arrayID, err := allocate(heap, semanticabi.LayoutArray, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := heap.resolveImmutableLayout(arrayID, semanticabi.LayoutArray); err == nil || !strings.Contains(err.Error(), "is mutable") {
		t.Fatalf("mutable borrow error = %v", err)
	}
	if object, actual, err := heap.resolveImmutableLayout(arrayID, semanticabi.LayoutString); err != nil || object != nil || actual != semanticabi.LayoutArray {
		t.Fatalf("wrong-layout borrow = object:%v actual:%d error:%v", object, actual, err)
	}
}

func TestImmutableHeapBorrowFeasibilityPreservesLifecycleChecks(t *testing.T) {
	heap := NewHeap()
	reserved, err := heap.ReserveLayout(semanticabi.LayoutString)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := heap.resolveImmutableLayout(reserved, semanticabi.LayoutString); err == nil || !strings.Contains(err.Error(), "uninitialized") {
		t.Fatalf("uninitialized borrow error = %v", err)
	}
	fields, err := NewFields(semanticabi.LayoutString)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetBytes(semanticabi.LayoutString, fields, "utf8", []byte("borrowed")); err != nil {
		t.Fatal(err)
	}
	if err := heap.Initialize(reserved, fields); err != nil {
		t.Fatal(err)
	}
	if _, _, err := heap.resolveImmutableLayout(reserved, semanticabi.LayoutString); err != nil {
		t.Fatal(err)
	}
	if _, err := heap.Collect(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := heap.resolveImmutableLayout(reserved, semanticabi.LayoutString); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released borrow error = %v", err)
	}
}

func TestImmutableHeapBorrowFeasibilitySurvivesRootedCollection(t *testing.T) {
	heap, interfaceID, functionID := immutableHeapBorrowFixture(t)
	cell, err := heap.Cell(semanticabi.TagKindInterfaceValue, interfaceID)
	if err != nil {
		t.Fatal(err)
	}
	frame := heap.OpenRootFrame(cell)
	defer func() { _ = heap.CloseRootFrame(frame) }()
	borrowed := immutableHeapBorrowObject(t, heap, interfaceID, semanticabi.LayoutInterfaceValue)
	before := immutableHeapBorrowChecksum(borrowed)
	collection, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable != 3 || collection.Collected != 0 {
		t.Fatalf("rooted borrow collection = %+v", collection)
	}
	if after := immutableHeapBorrowChecksum(borrowed); after != before {
		t.Fatalf("borrow checksum changed across rooted collection: %d -> %d", before, after)
	}
	if _, _, err := heap.resolveImmutableLayout(functionID, semanticabi.LayoutFunction); err != nil {
		t.Fatalf("rooted function borrow after collection: %v", err)
	}
}

func BenchmarkImmutableHeapBorrowFeasibility(b *testing.B) {
	heap, interfaceID, functionID := immutableHeapBorrowFixture(b)
	b.Run("copied", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			interfaceObject, err := heap.Resolve(interfaceID)
			if err != nil {
				b.Fatal(err)
			}
			functionObject, err := heap.Resolve(functionID)
			if err != nil {
				b.Fatal(err)
			}
			immutableHeapBorrowFeasibilitySink =
				immutableHeapBorrowChecksum(&interfaceObject) +
					immutableHeapBorrowChecksum(&functionObject)
		}
	})
	b.Run("borrowed", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			interfaceObject, _, err := heap.resolveImmutableLayout(interfaceID, semanticabi.LayoutInterfaceValue)
			if err != nil {
				b.Fatal(err)
			}
			functionObject, _, err := heap.resolveImmutableLayout(functionID, semanticabi.LayoutFunction)
			if err != nil {
				b.Fatal(err)
			}
			immutableHeapBorrowFeasibilitySink =
				immutableHeapBorrowChecksum(interfaceObject) +
					immutableHeapBorrowChecksum(functionObject)
		}
	})
}

func immutableHeapBorrowFixture(t testing.TB) (*Heap, semanticabi.ObjectID, semanticabi.ObjectID) {
	t.Helper()
	heap := NewHeap()
	definitionID, err := allocate(heap, semanticabi.LayoutInterfaceDefinition, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutInterfaceDefinition, fields, "definition", 1); err != nil {
			return err
		}
		return SetBytes(semanticabi.LayoutInterfaceDefinition, fields, "qualified_name", []byte("fixture.Interface"))
	})
	if err != nil {
		t.Fatal(err)
	}
	functionID, err := allocate(heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
		return SetScalar(semanticabi.LayoutFunction, fields, "declaration", 17)
	})
	if err != nil {
		t.Fatal(err)
	}
	functionCell, err := heap.Cell(semanticabi.TagKindFunction, functionID)
	if err != nil {
		t.Fatal(err)
	}
	interfaceID, err := allocate(heap, semanticabi.LayoutInterfaceValue, func(fields []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutInterfaceValue, fields, "interface", definitionID); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "underlying", immediateInteger(42)); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "methods", functionCell, functionCell, functionCell, functionCell); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutInterfaceValue, fields, "type_arguments", 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	return heap, interfaceID, functionID
}

func immutableHeapBorrowObject(
	t *testing.T,
	heap *Heap,
	id semanticabi.ObjectID,
	layout uint16,
) *Object {
	t.Helper()
	resolved, _, err := heap.resolveImmutableLayout(id, layout)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func immutableHeapBorrowChecksum(object *Object) uint64 {
	checksum := uint64(object.LayoutID) + object.Revision
	if object.Ready {
		checksum++
	}
	for _, field := range object.Fields {
		checksum += field.Scalar + uint64(len(field.Bytes)+len(field.Cells)+len(field.Objects))
		for _, value := range field.Bytes {
			checksum += uint64(value)
		}
		for _, cell := range field.Cells {
			checksum += uint64(cell.Tag) + uint64(cell.Aux) + cell.Payload
		}
		for _, id := range field.Objects {
			checksum += uint64(id)
		}
	}
	return checksum
}
