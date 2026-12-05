package semanticruntime

import (
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestHeapOwnedInitializationLiveMovesFieldsAndKeepsPublicCopies(t *testing.T) {
	expected := mixedOwnedInitializationFields(t)
	ownedFields := cloneFields(expected)
	outer := &ownedFields[0]
	cells := &ownedFields[0].Cells[0]
	objects := &ownedFields[1].Objects[0]
	bytes := &ownedFields[2].Bytes[0]
	heap := NewHeap()
	id, err := heap.allocateOwnedLayout(semanticabi.LayoutErrorContext, ownedFields)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := heap.resolveSlotRaw(id)
	if err != nil {
		t.Fatal(err)
	}
	if &slot.object.Fields[0] != outer ||
		&slot.object.Fields[0].Cells[0] != cells ||
		&slot.object.Fields[1].Objects[0] != objects ||
		&slot.object.Fields[2].Bytes[0] != bytes {
		t.Fatal("live owned initialization copied an outer or nested field slice")
	}
	snapshot, err := heap.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Fields[0].Cells[0] = immediateInteger(999)
	resolvedAgain, err := heap.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(resolvedAgain.Fields, expected) {
		t.Fatal("live owned initialization weakened Resolve snapshot isolation")
	}

	publicFields := cloneFields(expected)
	publicID, err := heap.AllocateLayout(semanticabi.LayoutErrorContext, publicFields)
	if err != nil {
		t.Fatal(err)
	}
	publicFields[0].Cells[0] = immediateInteger(777)
	publicFields[1].Objects[0] = 777
	publicFields[2].Bytes[0] = 'X'
	publicObject, err := heap.Resolve(publicID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(publicObject.Fields, expected) {
		t.Fatal("public AllocateLayout stopped copying caller fields")
	}
}

func TestHeapOwnedInitializationLiveMatchesModelAcrossAllLayouts(t *testing.T) {
	for _, layout := range semanticabi.ObjectLayoutManifest {
		t.Run(layout.Name, func(t *testing.T) {
			modelFields, err := NewFields(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			liveFields, err := NewFields(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			modelHeap := NewHeap()
			modelID, err := modelHeap.ReserveLayout(layout.LayoutID)
			if err != nil {
				t.Fatal(err)
			}
			if err := initializeOwnedFeasibility(modelHeap, modelID, modelFields); err != nil {
				t.Fatal(err)
			}
			liveHeap := NewHeap()
			liveID, err := liveHeap.allocateOwnedLayout(layout.LayoutID, liveFields)
			if err != nil {
				t.Fatal(err)
			}
			modelObject, err := modelHeap.Resolve(modelID)
			if err != nil {
				t.Fatal(err)
			}
			liveObject, err := liveHeap.Resolve(liveID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(modelObject, liveObject) {
				t.Fatalf("model=%+v live=%+v", modelObject, liveObject)
			}
		})
	}
}

func TestHeapOwnedInitializationLivePreservesValidationAndLifecycle(t *testing.T) {
	publicHeap := NewHeap()
	publicID, err := publicHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	ownedHeap := NewHeap()
	ownedID, err := ownedHeap.ReserveLayout(semanticabi.LayoutArray)
	if err != nil {
		t.Fatal(err)
	}
	invalid := []FieldValue{{Bytes: []byte("wrong")}}
	publicErr := publicHeap.Initialize(publicID, invalid)
	ownedErr := ownedHeap.initializeOwned(ownedID, invalid)
	if publicErr == nil || ownedErr == nil || publicErr.Error() != ownedErr.Error() {
		t.Fatalf("invalid errors public=%v owned=%v", publicErr, ownedErr)
	}
	if _, err := ownedHeap.Resolve(ownedID); err == nil || !strings.Contains(err.Error(), "uninitialized") {
		t.Fatalf("invalid owned initialization became ready: %v", err)
	}
	publicFields := arrayOwnedInitializationFields(t)
	ownedFields := arrayOwnedInitializationFields(t)
	if err := publicHeap.Initialize(publicID, publicFields); err != nil {
		t.Fatal(err)
	}
	if err := ownedHeap.initializeOwned(ownedID, ownedFields); err != nil {
		t.Fatal(err)
	}
	publicErr = publicHeap.Initialize(publicID, publicFields)
	ownedErr = ownedHeap.initializeOwned(ownedID, ownedFields)
	if publicErr == nil || ownedErr == nil || publicErr.Error() != ownedErr.Error() {
		t.Fatalf("repeat errors public=%v owned=%v", publicErr, ownedErr)
	}
	if _, err := publicHeap.Collect(); err != nil {
		t.Fatal(err)
	}
	if _, err := ownedHeap.Collect(); err != nil {
		t.Fatal(err)
	}
	publicErr = publicHeap.Initialize(publicID, publicFields)
	ownedErr = ownedHeap.initializeOwned(ownedID, ownedFields)
	if publicErr == nil || ownedErr == nil || publicErr.Error() != ownedErr.Error() ||
		!strings.Contains(publicErr.Error(), "released") {
		t.Fatalf("released errors public=%v owned=%v", publicErr, ownedErr)
	}
	if _, err := publicHeap.ReserveLayout(semanticabi.LayoutArray); err != nil {
		t.Fatal(err)
	}
	if _, err := ownedHeap.ReserveLayout(semanticabi.LayoutArray); err != nil {
		t.Fatal(err)
	}
	publicErr = publicHeap.Initialize(publicID, publicFields)
	ownedErr = ownedHeap.initializeOwned(ownedID, ownedFields)
	if publicErr == nil || ownedErr == nil || publicErr.Error() != ownedErr.Error() ||
		!strings.Contains(publicErr.Error(), "stale") {
		t.Fatalf("stale errors public=%v owned=%v", publicErr, ownedErr)
	}
}

func TestHeapOwnedInitializationLivePreservesCyclesRootsAndCollection(t *testing.T) {
	heap := NewHeap()
	left, err := heap.ReserveLayout(semanticabi.LayoutEnvironment)
	if err != nil {
		t.Fatal(err)
	}
	right, err := heap.ReserveLayout(semanticabi.LayoutEnvironment)
	if err != nil {
		t.Fatal(err)
	}
	if err := heap.initializeOwned(
		left, environmentOwnedInitializationFields(t, right, right),
	); err != nil {
		t.Fatal(err)
	}
	if err := heap.initializeOwned(
		right, environmentOwnedInitializationFields(t, left, left),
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
	function, err := heap.allocateOwnedLayout(semanticabi.LayoutFunction, functionFields)
	if err != nil {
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
		t.Fatalf("rooted collection = %+v", collection)
	}
	if err := heap.CloseRootFrame(root); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Collected != 3 {
		t.Fatalf("unrooted collection = %+v", collection)
	}
}

func TestHeapOwnedInitializationLiveAllocationContract(t *testing.T) {
	for _, current := range ownedInitializationFeasibilityCases(t) {
		t.Run(current.name, func(t *testing.T) {
			owned := liveOwnedInitializationAllocs(t, current.layout, current.fields)
			if owned != 0 {
				t.Fatalf("live owned allocations = %.2f, want 0", owned)
			}
		})
	}
}

func liveOwnedInitializationAllocs(
	t testing.TB,
	layout uint16,
	fields []FieldValue,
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
		if err := heap.initializeOwned(id, fields); err != nil {
			panic(err)
		}
		ownedInitializationFeasibilitySink += uint64(len(slot.object.Fields))
	})
}
