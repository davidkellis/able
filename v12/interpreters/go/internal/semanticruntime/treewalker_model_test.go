package semanticruntime

import (
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// treewalkerContinuationModel is deliberately test-only. It proves the state
// shape needed by a future tree-walker without creating a production adapter
// or allowing AST/runtime.Value identity into a semantic instance.
type treewalkerContinuationModel struct {
	ProgramID  uint64
	FunctionID uint32
	SourceID   uint32
	ControlID  uint32
	Cells      []semanticabi.Cell
}

func TestTreewalkerModelUsesOnlyImageIDsCellsAndEnumeratedRoots(t *testing.T) {
	integer, err := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 0, 41)
	if err != nil {
		t.Fatal(err)
	}
	heap := NewHeap()
	array, err := allocate(heap, semanticabi.LayoutArray, func(fields []FieldValue) error {
		return SetCells(semanticabi.LayoutArray, fields, "elements", integer)
	})
	if err != nil {
		t.Fatal(err)
	}
	arrayCell, err := heap.Cell(semanticabi.TagKindArray, array)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := allocate(heap, semanticabi.LayoutBindingCell, func(fields []FieldValue) error {
		if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", []byte("items")); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutBindingCell, fields, "value", arrayCell)
	})
	if err != nil {
		t.Fatal(err)
	}
	environment, err := allocate(heap, semanticabi.LayoutEnvironment, func(fields []FieldValue) error {
		return SetObjects(semanticabi.LayoutEnvironment, fields, "bindings", binding)
	})
	if err != nil {
		t.Fatal(err)
	}
	function, err := allocate(heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutFunction, fields, "declaration", 17); err != nil {
			return err
		}
		return SetObjects(semanticabi.LayoutFunction, fields, "environment", environment)
	})
	if err != nil {
		t.Fatal(err)
	}
	functionCell, err := heap.Cell(semanticabi.TagKindFunction, function)
	if err != nil {
		t.Fatal(err)
	}

	frameRoot, err := heap.Roots().Open(RootFrames, functionCell)
	if err != nil {
		t.Fatal(err)
	}
	continuation := treewalkerContinuationModel{
		ProgramID: 1, FunctionID: 17, SourceID: 23, ControlID: 5,
		Cells: []semanticabi.Cell{arrayCell},
	}
	continuationRoot, err := heap.Roots().Open(RootContinuations, continuation.Cells...)
	if err != nil {
		t.Fatal(err)
	}
	assertTreewalkerModelFieldKinds(t)

	first, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if first.Reachable != 4 || first.Collected != 0 {
		t.Fatalf("rooted model collection = %+v, want four reachable objects", first)
	}
	if err := heap.Roots().Close(frameRoot); err != nil {
		t.Fatal(err)
	}
	second, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if second.Reachable != 1 || second.Collected != 3 {
		t.Fatalf("continuation-only collection = %+v, want array retained and closure graph collected", second)
	}
	if err := heap.Roots().Close(continuationRoot); err != nil {
		t.Fatal(err)
	}
	third, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if third.Reachable != 0 || third.Collected != 1 || heap.Stats().LiveObjects != 0 {
		t.Fatalf("closed model collection = %+v, stats=%+v", third, heap.Stats())
	}
}

func assertTreewalkerModelFieldKinds(t *testing.T) {
	t.Helper()
	model := reflect.TypeOf(treewalkerContinuationModel{})
	for index := 0; index < model.NumField(); index++ {
		field := model.Field(index)
		switch field.Type.Kind() {
		case reflect.Uint32, reflect.Uint64:
			continue
		case reflect.Slice:
			if field.Type.Elem() == reflect.TypeOf(semanticabi.Cell{}) {
				continue
			}
		}
		t.Fatalf("field %s admits a non-image/non-cell carrier: %s", field.Name, field.Type)
	}
}
