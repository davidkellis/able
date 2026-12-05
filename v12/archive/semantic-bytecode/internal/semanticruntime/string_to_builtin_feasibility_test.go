package semanticruntime

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestStringBridgeLiveBuiltinRecognitionIsExact(t *testing.T) {
	for _, name := range []string{
		"__able_String_from_builtin",
		"__able_String_to_builtin",
		"__able_char_from_codepoint",
	} {
		if !supportedBuiltin(name) {
			t.Fatalf("live String bridge %q is not admitted", name)
		}
	}
	for _, name := range []string{
		"String_to_builtin",
		"__able_String_to_builtin_extra",
		"String_from_builtin",
		"__able_String_from_builtin_extra",
		"char_from_codepoint",
		"__able_char_from_codepoint_extra",
	} {
		if supportedBuiltin(name) {
			t.Fatalf("unexpected String bridge admission for %q", name)
		}
	}
}

func TestStringToBuiltinFeasibilityPreservesUTF8FreshIdentityAndIsolation(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"empty", ""},
		{"ascii", "Able semantic bytes"},
		{"embedded_nul", "a\x00b"},
		{"multibyte", "λ € 😀"},
		{"large", strings.Repeat("native-λ-", 8192)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := stringToBuiltinFeasibilityExecutor()
			array := stringToBuiltinFeasibilityArray(t, executor, []byte(test.value))
			beforeAllocations := executor.allocations
			first, err := liveStringToBuiltin(executor, []executionValue{array})
			if err != nil {
				t.Fatal(err)
			}
			second, err := liveStringToBuiltin(executor, []executionValue{array})
			if err != nil {
				t.Fatal(err)
			}
			if first.tag() != semanticabi.TagKindString ||
				second.tag() != semanticabi.TagKindString ||
				first.payload() == second.payload() {
				t.Fatalf("fresh outputs first=%+v second=%+v", first, second)
			}
			if executor.allocations != beforeAllocations+2 {
				t.Fatalf(
					"conversion allocations=%d, want 2",
					executor.allocations-beforeAllocations,
				)
			}
			if got := stringToBuiltinFeasibilityString(t, executor, first); got != test.value {
				t.Fatalf("first=%q, want %q", got, test.value)
			}
			if got := stringToBuiltinFeasibilityString(t, executor, second); got != test.value {
				t.Fatalf("second=%q, want %q", got, test.value)
			}
			if len(test.value) != 0 {
				_, err = executor.arrayBuiltin("__able_array_write", []executionValue{
					array, integerValue(3, 0), integerValue(6, 'Z'),
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := stringToBuiltinFeasibilityString(t, executor, first); got != test.value {
					t.Fatalf("output changed after input mutation: %q", got)
				}
			}
			if executor.stats.OrdinaryCrossings != 0 ||
				executor.stats.HostCrossings != 0 ||
				executor.instance.Heap().Stats().LiveHosts != 0 {
				t.Fatalf("crossings/hosts stats=%+v heap=%+v",
					executor.stats, executor.instance.Heap().Stats())
			}
		})
	}
}

func TestStringToBuiltinFeasibilityRejectsInvalidCarrierAndUTF8(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	valid := stringToBuiltinFeasibilityArray(t, executor, []byte("ok"))
	wrongTag := integerValue(6, 1)
	wrongLayoutCell, err := executor.newString("layout")
	if err != nil {
		t.Fatal(err)
	}
	wrongLayout, err := semanticabi.ReferenceCell(
		semanticabi.TagKindArray, 0, semanticabi.ObjectID(wrongLayoutCell.Payload),
	)
	if err != nil {
		t.Fatal(err)
	}
	wrongElement := stringToBuiltinFeasibilityArrayCells(
		t, executor, []semanticabi.Cell{immediateStringToBuiltinCell(t, semanticabi.TagKindInteger, 3, 65)},
	)
	indirectElement := stringToBuiltinFeasibilityIndirectInteger(t, executor, 6, 65)
	indirectArray := stringToBuiltinFeasibilityArrayCells(
		t, executor, []semanticabi.Cell{indirectElement},
	)
	nonInteger := stringToBuiltinFeasibilityArrayCells(
		t, executor, []semanticabi.Cell{
			immediateStringToBuiltinCell(t, semanticabi.TagKindChar, 0, 'A'),
		},
	)
	outOfRange := stringToBuiltinFeasibilityArrayCells(
		t, executor, []semanticabi.Cell{
			immediateStringToBuiltinCell(t, semanticabi.TagKindInteger, 6, 256),
		},
	)
	malformedArray := stringToBuiltinFeasibilityArray(t, executor, []byte("bad"))
	malformedSlot, err := executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(malformedArray.payload()),
	)
	if err != nil {
		t.Fatal(err)
	}
	malformedSlot.object.Fields = malformedSlot.object.Fields[:2]
	tests := []struct {
		name string
		args []executionValue
		want string
	}{
		{"zero_arity", nil, "expects one argument"},
		{"two_arity", []executionValue{valid, valid}, "expects one argument"},
		{"wrong_tag", []executionValue{wrongTag}, "argument must be an array"},
		{"wrong_layout", []executionValue{executionCell(wrongLayout)}, "layout"},
		{"wrong_integer_width", []executionValue{wrongElement}, "immediate u8"},
		{"indirect_u8", []executionValue{indirectArray}, "immediate u8"},
		{"non_integer", []executionValue{nonInteger}, "immediate u8"},
		{"u8_payload_out_of_range", []executionValue{outOfRange}, "immediate u8"},
		{"malformed_array", []executionValue{malformedArray}, "malformed Array"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			beforeAllocations := executor.allocations
			_, err := liveStringToBuiltin(executor, test.args)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want %q", err, test.want)
			}
			if executor.allocations != beforeAllocations {
				t.Fatalf("failure allocated an output object")
			}
		})
	}
	for index, bytes := range [][]byte{
		{0x80},
		{0xc0, 0x80},
		{0xe2, 0x82},
		{0xed, 0xa0, 0x80},
		{0xf4, 0x90, 0x80, 0x80},
		{0xff},
	} {
		array := stringToBuiltinFeasibilityArray(t, executor, bytes)
		beforeAllocations := executor.allocations
		if _, err := liveStringToBuiltin(executor, []executionValue{array}); err == nil || !strings.Contains(err.Error(), "invalid UTF-8") {
			t.Fatalf("invalid UTF-8 case %d error=%v", index, err)
		}
		if executor.allocations != beforeAllocations {
			t.Fatalf("invalid UTF-8 case %d allocated an output object", index)
		}
	}

	releasedExecutor := stringToBuiltinFeasibilityExecutor()
	releasedArray := stringToBuiltinFeasibilityArray(t, releasedExecutor, []byte("released"))
	collection, err := releasedExecutor.instance.Heap().Collect()
	if err != nil || collection.Collected != 1 {
		t.Fatalf("released array collection=%+v err=%v", collection, err)
	}
	if _, err := liveStringToBuiltin(releasedExecutor, []executionValue{releasedArray}); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released array error=%v", err)
	}
}

func TestStringToBuiltinFeasibilityInterfacesLifecycleAndCollection(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	heap := executor.instance.Heap()
	array := stringToBuiltinFeasibilityArray(t, executor, []byte("nested λ"))
	definition := stringToBuiltinFeasibilityInterfaceDefinition(t, heap)
	inner := stringToBuiltinFeasibilityInterface(t, heap, definition, array)
	outer := stringToBuiltinFeasibilityInterface(t, heap, definition, inner)
	result, err := liveStringToBuiltin(executor, []executionValue{outer})
	if err != nil {
		t.Fatal(err)
	}
	if got := stringToBuiltinFeasibilityString(t, executor, result); got != "nested λ" {
		t.Fatalf("nested result=%q", got)
	}
	frame := heap.OpenRootFrame(outer.cell, result.cell)
	collection, err := heap.Collect()
	if err != nil || collection.Collected != 0 || collection.Reachable != 5 {
		t.Fatalf("rooted collection=%+v err=%v", collection, err)
	}
	if err := heap.CloseRootFrame(frame); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil || collection.Collected != 5 || heap.Stats().LiveObjects != 0 {
		t.Fatalf("released collection=%+v stats=%+v err=%v", collection, heap.Stats(), err)
	}
	if _, err := liveStringToBuiltin(executor, []executionValue{outer}); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released interface error=%v", err)
	}

	malformedExecutor := stringToBuiltinFeasibilityExecutor()
	malformedHeap := malformedExecutor.instance.Heap()
	malformedDefinition := stringToBuiltinFeasibilityInterfaceDefinition(t, malformedHeap)
	malformedArray := stringToBuiltinFeasibilityArray(t, malformedExecutor, []byte("bad"))
	malformed := stringToBuiltinFeasibilityInterface(
		t, malformedHeap, malformedDefinition, malformedArray,
	)
	malformedSlot, err := malformedHeap.resolveSlot(semanticabi.ObjectID(malformed.payload()))
	if err != nil {
		t.Fatal(err)
	}
	malformedSlot.object.Fields[1].Cells = nil
	if _, err := liveStringToBuiltin(malformedExecutor, []executionValue{malformed}); err == nil || !strings.Contains(err.Error(), "malformed InterfaceValue") {
		t.Fatalf("malformed interface error=%v", err)
	}

	cycleExecutor := stringToBuiltinFeasibilityExecutor()
	cycleHeap := cycleExecutor.instance.Heap()
	cycleDefinition := stringToBuiltinFeasibilityInterfaceDefinition(t, cycleHeap)
	cycleID, err := cycleHeap.ReserveLayout(semanticabi.LayoutInterfaceValue)
	if err != nil {
		t.Fatal(err)
	}
	cycleCell, err := semanticabi.ReferenceCell(semanticabi.TagKindInterfaceValue, 1, cycleID)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := NewFields(semanticabi.LayoutInterfaceValue)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutInterfaceValue, fields, "interface", cycleDefinition); err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "underlying", cycleCell); err != nil {
		t.Fatal(err)
	}
	if err := SetScalar(semanticabi.LayoutInterfaceValue, fields, "type_arguments", 1); err != nil {
		t.Fatal(err)
	}
	if err := cycleHeap.Initialize(cycleID, fields); err != nil {
		t.Fatal(err)
	}
	if _, err := liveStringToBuiltin(cycleExecutor, []executionValue{executionCell(cycleCell)}); err == nil || !strings.Contains(err.Error(), "cyclic InterfaceValue") {
		t.Fatalf("cyclic interface error=%v", err)
	}
}

func liveStringToBuiltin(
	executor *Executor,
	arguments []executionValue,
) (executionValue, error) {
	return executor.builtin("__able_String_to_builtin", arguments, "String")
}

func stringToBuiltinFeasibilityExecutor() *Executor {
	return &Executor{instance: &Instance{heap: NewHeap()}}
}

func stringToBuiltinFeasibilityArray(
	t testing.TB,
	executor *Executor,
	value []byte,
) executionValue {
	t.Helper()
	cells := make([]semanticabi.Cell, len(value))
	for index, current := range value {
		cells[index] = immediateStringToBuiltinCell(
			t, semanticabi.TagKindInteger, 6, uint64(current),
		)
	}
	return stringToBuiltinFeasibilityArrayCells(t, executor, cells)
}

func stringToBuiltinFeasibilityArrayCells(
	t testing.TB,
	executor *Executor,
	cells []semanticabi.Cell,
) executionValue {
	t.Helper()
	values := make([]executionValue, len(cells))
	for index, cell := range cells {
		values[index] = executionCell(cell)
	}
	array, err := executor.newArrayFrom(values, len(values))
	if err != nil {
		t.Fatal(err)
	}
	return array
}

func stringToBuiltinFeasibilityString(
	t testing.TB,
	executor *Executor,
	value executionValue,
) string {
	t.Helper()
	result, err := executor.stringValue(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func immediateStringToBuiltinCell(
	t testing.TB,
	tag, aux uint32,
	payload uint64,
) semanticabi.Cell {
	t.Helper()
	cell, err := semanticabi.ImmediateCell(tag, aux, payload)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func stringToBuiltinFeasibilityIndirectInteger(
	t testing.TB,
	executor *Executor,
	aux uint32,
	value uint64,
) semanticabi.Cell {
	t.Helper()
	cell, err := executor.newHeapWideInteger(aux, uint128{low: value})
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func stringToBuiltinFeasibilityInterfaceDefinition(
	t testing.TB,
	heap *Heap,
) semanticabi.ObjectID {
	t.Helper()
	definition, err := allocate(heap, semanticabi.LayoutInterfaceDefinition, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutInterfaceDefinition, fields, "definition", 1); err != nil {
			return err
		}
		return SetBytes(semanticabi.LayoutInterfaceDefinition, fields, "qualified_name", []byte("fixture.Bytes"))
	})
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func stringToBuiltinFeasibilityInterface(
	t testing.TB,
	heap *Heap,
	definition semanticabi.ObjectID,
	underlying executionValue,
) executionValue {
	t.Helper()
	if underlying.isWide() {
		t.Fatal("interface fixture cannot store an arena-wide value")
	}
	cell := underlying.cell
	id, err := allocate(heap, semanticabi.LayoutInterfaceValue, func(fields []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutInterfaceValue, fields, "interface", definition); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "underlying", cell); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutInterfaceValue, fields, "type_arguments", 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := semanticabi.ReferenceCell(semanticabi.TagKindInterfaceValue, 1, id)
	if err != nil {
		t.Fatal(err)
	}
	return executionCell(result)
}
