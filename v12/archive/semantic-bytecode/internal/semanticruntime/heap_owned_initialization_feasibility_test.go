package semanticruntime

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var ownedInitializationFeasibilitySink uint64

func TestHeapOwnedInitializationFeasibilityMovesPrivateFieldsAndKeepsPublicCopies(t *testing.T) {
	expected := mixedOwnedInitializationFields(t)
	publicFields := cloneFields(expected)
	publicHeap := NewHeap()
	publicID, err := publicHeap.AllocateLayout(semanticabi.LayoutErrorContext, publicFields)
	if err != nil {
		t.Fatal(err)
	}
	publicFields[0].Cells[0] = immediateInteger(999)
	publicFields[1].Objects[0] = semanticabi.ObjectID(999)
	publicFields[2].Bytes[0] = 'X'
	publicObject, err := publicHeap.Resolve(publicID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(publicObject.Fields, expected) {
		t.Fatalf("public AllocateLayout retained caller aliases: %+v", publicObject.Fields)
	}

	ownedFields := cloneFields(expected)
	outer := &ownedFields[0]
	cells := &ownedFields[0].Cells[0]
	objects := &ownedFields[1].Objects[0]
	bytes := &ownedFields[2].Bytes[0]
	ownedHeap := NewHeap()
	ownedID, err := ownedHeap.ReserveLayout(semanticabi.LayoutErrorContext)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields); err != nil {
		t.Fatal(err)
	}
	slot, err := ownedHeap.resolveSlotRaw(ownedID)
	if err != nil {
		t.Fatal(err)
	}
	if &slot.object.Fields[0] != outer ||
		&slot.object.Fields[0].Cells[0] != cells ||
		&slot.object.Fields[1].Objects[0] != objects ||
		&slot.object.Fields[2].Bytes[0] != bytes {
		t.Fatal("owned initialization copied an outer or nested field slice")
	}
	ownedSnapshot, err := ownedHeap.Resolve(ownedID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ownedSnapshot.Fields, expected) {
		t.Fatalf("owned object = %+v, want %+v", ownedSnapshot.Fields, expected)
	}
	ownedSnapshot.Fields[0].Cells[0] = immediateInteger(777)
	resolvedAgain, err := ownedHeap.Resolve(ownedID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(resolvedAgain.Fields, expected) {
		t.Fatal("owned initialization weakened the public Resolve snapshot")
	}
}

func TestHeapOwnedInitializationFeasibilityMatchesEveryManifestLayout(t *testing.T) {
	for _, layout := range semanticabi.ObjectLayoutManifest {
		t.Run(layout.Name, func(t *testing.T) {
			copiedFields, err := NewFields(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			ownedFields, err := NewFields(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			copiedHeap := NewHeap()
			copiedID, err := copiedHeap.AllocateLayout(layout.LayoutID, copiedFields)
			if err != nil {
				t.Fatal(err)
			}
			ownedHeap := NewHeap()
			ownedID, err := ownedHeap.ReserveLayout(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			if err := initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields); err != nil {
				t.Fatal(err)
			}
			copiedObject, err := copiedHeap.Resolve(copiedID)
			if err != nil {
				t.Fatal(err)
			}
			ownedObject, err := ownedHeap.Resolve(ownedID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(copiedObject, ownedObject) {
				t.Fatalf("copied=%+v owned=%+v", copiedObject, ownedObject)
			}
		})
	}
}

func TestHeapOwnedInitializationFeasibilityBuildersOwnNestedInputs(t *testing.T) {
	fields, err := NewFields(semanticabi.LayoutErrorContext)
	if err != nil {
		t.Fatal(err)
	}
	bytes := []byte("source.able:7")
	cells := []semanticabi.Cell{immediateInteger(7)}
	objects := []semanticabi.ObjectID{11}
	if err := SetBytes(semanticabi.LayoutErrorContext, fields, "source", bytes); err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutErrorContext, fields, "values", cells...); err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutErrorContext, fields, "causes", objects...); err != nil {
		t.Fatal(err)
	}
	bytes[0] = 'X'
	cells[0] = immediateInteger(99)
	objects[0] = 99
	if string(fields[2].Bytes) != "source.able:7" ||
		fields[0].Cells[0] != immediateInteger(7) ||
		fields[1].Objects[0] != 11 {
		t.Fatalf("field builder retained external aliases: %+v", fields)
	}
	heap := NewHeap()
	id, err := heap.ReserveLayout(semanticabi.LayoutErrorContext)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(heap, id, fields); err != nil {
		t.Fatal(err)
	}
	object, err := heap.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	if string(object.Fields[2].Bytes) != "source.able:7" ||
		object.Fields[0].Cells[0] != immediateInteger(7) ||
		object.Fields[1].Objects[0] != 11 {
		t.Fatalf("owned field values changed after external mutation: %+v", object.Fields)
	}
}

func TestHeapOwnedInitializationFeasibilityPreservesValidationAndLifecycle(t *testing.T) {
	copiedHeap := NewHeap()
	copiedID, err := copiedHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	ownedHeap := NewHeap()
	ownedID, err := ownedHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	invalid := []FieldValue{{Bytes: []byte("wrong")}}
	copiedErr := copiedHeap.Initialize(copiedID, invalid)
	ownedErr := initializeOwnedFeasibility(ownedHeap, ownedID, invalid)
	if copiedErr == nil || ownedErr == nil || copiedErr.Error() != ownedErr.Error() {
		t.Fatalf("invalid errors copied=%v owned=%v", copiedErr, ownedErr)
	}
	for name, current := range map[string]struct {
		heap *Heap
		id   semanticabi.ObjectID
	}{"copied": {copiedHeap, copiedID}, "owned": {ownedHeap, ownedID}} {
		if _, err := current.heap.Resolve(current.id); err == nil || !strings.Contains(err.Error(), "uninitialized") {
			t.Fatalf("%s invalid initialization became ready: %v", name, err)
		}
	}
	copiedFields := arrayOwnedInitializationFields(t)
	ownedFields := arrayOwnedInitializationFields(t)
	if err := copiedHeap.Initialize(copiedID, copiedFields); err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields); err != nil {
		t.Fatal(err)
	}
	copiedErr = copiedHeap.Initialize(copiedID, copiedFields)
	ownedErr = initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields)
	if copiedErr == nil || ownedErr == nil || copiedErr.Error() != ownedErr.Error() {
		t.Fatalf("repeat errors copied=%v owned=%v", copiedErr, ownedErr)
	}
	if _, err := copiedHeap.Collect(); err != nil {
		t.Fatal(err)
	}
	if _, err := ownedHeap.Collect(); err != nil {
		t.Fatal(err)
	}
	copiedErr = copiedHeap.Initialize(copiedID, copiedFields)
	ownedErr = initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields)
	if copiedErr == nil || ownedErr == nil || copiedErr.Error() != ownedErr.Error() ||
		!strings.Contains(copiedErr.Error(), "released") {
		t.Fatalf("released errors copied=%v owned=%v", copiedErr, ownedErr)
	}
	newCopiedID, err := copiedHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	newOwnedID, err := ownedHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	if newCopiedID != newOwnedID {
		t.Fatalf("reused identities copied=%v owned=%v", newCopiedID, newOwnedID)
	}
	copiedErr = copiedHeap.Initialize(copiedID, copiedFields)
	ownedErr = initializeOwnedFeasibility(ownedHeap, ownedID, ownedFields)
	if copiedErr == nil || ownedErr == nil || copiedErr.Error() != ownedErr.Error() ||
		!strings.Contains(copiedErr.Error(), "stale") {
		t.Fatalf("stale errors copied=%v owned=%v", copiedErr, ownedErr)
	}
}

func TestHeapOwnedInitializationFeasibilityPreservesCyclesRootsAndMutationCopies(t *testing.T) {
	heap := NewHeap()
	left, err := heap.ReserveLayout(semanticabi.LayoutEnvironment)
	if err != nil {
		t.Fatal(err)
	}
	right, err := heap.ReserveLayout(semanticabi.LayoutEnvironment)
	if err != nil {
		t.Fatal(err)
	}
	function, err := heap.ReserveLayout(semanticabi.LayoutFunction)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(
		heap, left, environmentOwnedInitializationFields(t, right, right),
	); err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(
		heap, right, environmentOwnedInitializationFields(t, left, left),
	); err != nil {
		t.Fatal(err)
	}
	functionFields, err := NewFields(semanticabi.LayoutFunction)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetScalar(semanticabi.LayoutFunction, functionFields, "declaration", 17); err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutFunction, functionFields, "environment", left); err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutFunction, functionFields, "method_set", right); err != nil {
		t.Fatal(err)
	}
	if err := initializeOwnedFeasibility(heap, function, functionFields); err != nil {
		t.Fatal(err)
	}
	cell, err := heap.Cell(semanticabi.TagKindFunction, function)
	if err != nil {
		t.Fatal(err)
	}
	root := heap.OpenRootFrame(cell)
	collection, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable != 3 || collection.Collected != 0 {
		t.Fatalf("rooted cycle collection = %+v", collection)
	}
	mutation := environmentOwnedInitializationFields(t, right, right)
	if err := heap.Mutate(left, mutation); err != nil {
		t.Fatal(err)
	}
	mutation[0].Objects[0] = left
	mutation[1].Objects[0] = left
	leftSnapshot, err := heap.Resolve(left)
	if err != nil {
		t.Fatal(err)
	}
	if leftSnapshot.Fields[0].Objects[0] != right || leftSnapshot.Fields[1].Objects[0] != right {
		t.Fatal("Mutate stopped copying caller-owned fields")
	}
	if err := heap.CloseRootFrame(root); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Collected != 3 {
		t.Fatalf("unrooted cycle collection = %+v", collection)
	}
}

func TestHeapOwnedInitializationFeasibilityAllocationCeiling(t *testing.T) {
	for _, current := range ownedInitializationFeasibilityCases(t) {
		t.Run(current.name, func(t *testing.T) {
			copied := ownedInitializationAllocs(t, current.layout, current.fields, false)
			owned := ownedInitializationAllocs(t, current.layout, current.fields, true)
			if copied < current.minimumCopiedAllocs {
				t.Fatalf("copied allocations = %.2f, want at least %.2f", copied, current.minimumCopiedAllocs)
			}
			if owned != 0 {
				t.Fatalf("owned allocations = %.2f, want 0", owned)
			}
			t.Logf("copied_allocations=%.2f owned_allocations=%.2f", copied, owned)
		})
	}
}

func BenchmarkHeapOwnedInitializationFeasibility(b *testing.B) {
	for _, current := range ownedInitializationFeasibilityCases(b) {
		b.Run(current.name+"/copied", func(b *testing.B) {
			benchmarkOwnedInitialization(b, current.layout, current.fields, false)
		})
		b.Run(current.name+"/owned", func(b *testing.B) {
			benchmarkOwnedInitialization(b, current.layout, current.fields, true)
		})
	}
}

func initializeOwnedFeasibility(
	heap *Heap,
	id semanticabi.ObjectID,
	fields []FieldValue,
) error {
	slot, err := heap.resolveSlotRaw(id)
	if err != nil {
		return err
	}
	if slot.object.Ready {
		return fmt.Errorf(
			"semanticruntime: object id %d:%d is already initialized",
			id.Index(), id.Generation(),
		)
	}
	layout, _ := semanticabi.ObjectLayoutByID(slot.object.LayoutID)
	if err := validateFields(layout, fields); err != nil {
		return err
	}
	slot.object.Fields = fields
	slot.object.Ready = true
	return nil
}

type ownedInitializationFeasibilityCase struct {
	name                string
	layout              uint16
	fields              []FieldValue
	minimumCopiedAllocs float64
}

func ownedInitializationFeasibilityCases(t testing.TB) []ownedInitializationFeasibilityCase {
	t.Helper()
	cell := immediateInteger(7)
	return []ownedInitializationFeasibilityCase{
		{name: "scalar", layout: semanticabi.LayoutHasher,
			fields: []FieldValue{{Scalar: 17}}, minimumCopiedAllocs: 1},
		{name: "bytes", layout: semanticabi.LayoutString,
			fields: []FieldValue{{Bytes: []byte("0123456789abcdef")}}, minimumCopiedAllocs: 2},
		{name: "cells", layout: semanticabi.LayoutSequenceStorage,
			fields:              []FieldValue{{Cells: []semanticabi.Cell{cell, cell, cell, cell}}, {Scalar: 1}},
			minimumCopiedAllocs: 2},
		{name: "objects", layout: semanticabi.LayoutEnvironment,
			fields: []FieldValue{{Objects: []semanticabi.ObjectID{1}},
				{Objects: []semanticabi.ObjectID{2, 3, 4, 5}}}, minimumCopiedAllocs: 3},
	}
}

func ownedInitializationAllocs(
	t testing.TB,
	layout uint16,
	fields []FieldValue,
	owned bool,
) float64 {
	t.Helper()
	heap := NewHeap()
	id, err := heap.ReserveLayout(layout)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := heap.resolveSlotRaw(id)
	if err != nil {
		t.Fatal(err)
	}
	return testing.AllocsPerRun(10_000, func() {
		slot.object.Fields = nil
		slot.object.Ready = false
		if owned {
			err = initializeOwnedFeasibility(heap, id, fields)
		} else {
			err = heap.Initialize(id, fields)
		}
		if err != nil {
			panic(err)
		}
		ownedInitializationFeasibilitySink += uint64(len(slot.object.Fields))
	})
}

func benchmarkOwnedInitialization(
	b *testing.B,
	layout uint16,
	fields []FieldValue,
	owned bool,
) {
	heap := NewHeap()
	id, err := heap.ReserveLayout(layout)
	if err != nil {
		b.Fatal(err)
	}
	slot, err := heap.resolveSlotRaw(id)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		slot.object.Fields = nil
		slot.object.Ready = false
		if owned {
			err = initializeOwnedFeasibility(heap, id, fields)
		} else {
			err = heap.Initialize(id, fields)
		}
		if err != nil {
			b.Fatal(err)
		}
		ownedInitializationFeasibilitySink += uint64(len(slot.object.Fields))
	}
}

func mixedOwnedInitializationFields(t testing.TB) []FieldValue {
	t.Helper()
	fields, err := NewFields(semanticabi.LayoutErrorContext)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutErrorContext, fields, "values", immediateInteger(7)); err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutErrorContext, fields, "causes", semanticabi.ObjectID(11)); err != nil {
		t.Fatal(err)
	}
	if err := SetBytes(semanticabi.LayoutErrorContext, fields, "source", []byte("fixture.able:1")); err != nil {
		t.Fatal(err)
	}
	return fields
}

func arrayOwnedInitializationFields(t testing.TB) []FieldValue {
	t.Helper()
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutArray, fields, "elements", immediateInteger(1)); err != nil {
		t.Fatal(err)
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "element_type", 2); err != nil {
		t.Fatal(err)
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "revision", 3); err != nil {
		t.Fatal(err)
	}
	return fields
}

func environmentOwnedInitializationFields(
	t testing.TB,
	parent semanticabi.ObjectID,
	binding semanticabi.ObjectID,
) []FieldValue {
	t.Helper()
	fields, err := NewFields(semanticabi.LayoutEnvironment)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutEnvironment, fields, "parent", parent); err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutEnvironment, fields, "bindings", binding); err != nil {
		t.Fatal(err)
	}
	return fields
}
