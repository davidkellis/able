package semanticruntime

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestStringFromBuiltinLivePreservesBytesFreshIdentityAndIsolation(t *testing.T) {
	allBytes := make([]byte, 256)
	for index := range allBytes {
		allBytes[index] = byte(index)
	}
	tests := []struct {
		name  string
		value []byte
	}{
		{"empty", nil},
		{"ascii", []byte("Able semantic String")},
		{"embedded_nul", []byte{'a', 0, 'b'}},
		{"multibyte", []byte("λ € 😀")},
		{"invalid_utf8", []byte{0xff, 0xc0, 0x80, 0xed, 0xa0, 0x80}},
		{"all_bytes", allBytes},
		{"large", bytes.Repeat([]byte{0, 1, 0x7f, 0x80, 0xff}, 20_000)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := stringToBuiltinFeasibilityExecutor()
			input := append([]byte(nil), test.value...)
			source := stringFromBuiltinTestString(t, executor, input)
			expected := append([]byte(nil), input...)
			if len(input) != 0 {
				input[0] ^= 0xff
			}
			beforeAllocations := executor.allocations
			first, err := liveStringFromBuiltin(executor, []executionValue{source})
			if err != nil {
				t.Fatal(err)
			}
			second, err := liveStringFromBuiltin(executor, []executionValue{source})
			if err != nil {
				t.Fatal(err)
			}
			if first.tag() != semanticabi.TagKindArray ||
				second.tag() != semanticabi.TagKindArray ||
				first.payload() == second.payload() {
				t.Fatalf("fresh outputs first=%+v second=%+v", first, second)
			}
			if executor.allocations != beforeAllocations+2 {
				t.Fatalf(
					"conversion allocations=%d, want 2",
					executor.allocations-beforeAllocations,
				)
			}
			if got := stringFromBuiltinTestArrayBytes(t, executor, first); !bytes.Equal(got, expected) {
				t.Fatalf("first=%v, want %v", got, expected)
			}
			if got := stringFromBuiltinTestArrayBytes(t, executor, second); !bytes.Equal(got, expected) {
				t.Fatalf("second=%v, want %v", got, expected)
			}
			if len(expected) != 0 {
				_, err = executor.arrayBuiltin("__able_array_write", []executionValue{
					first, integerValue(3, 0), integerValue(6, uint64(expected[0]^0xff)),
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := stringFromBuiltinTestArrayBytes(t, executor, second); !bytes.Equal(got, expected) {
					t.Fatalf("sibling changed after mutation: %v", got)
				}
				if got := []byte(stringToBuiltinFeasibilityString(t, executor, source)); !bytes.Equal(got, expected) {
					t.Fatalf("source changed after mutation: %v", got)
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

func TestStringFromBuiltinLiveRejectsInvalidCarrierWithoutOutput(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	valid := stringFromBuiltinTestString(t, executor, []byte("valid"))
	wrongTag := integerValue(6, 1)
	array := stringToBuiltinFeasibilityArray(t, executor, []byte("layout"))
	wrongLayout, err := semanticabi.ReferenceCell(
		semanticabi.TagKindString, 0, semanticabi.ObjectID(array.payload()),
	)
	if err != nil {
		t.Fatal(err)
	}
	malformed := stringFromBuiltinTestString(t, executor, []byte("malformed"))
	malformedSlot, err := executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(malformed.payload()),
	)
	if err != nil {
		t.Fatal(err)
	}
	malformedSlot.object.Fields = nil
	tests := []struct {
		name string
		args []executionValue
		want string
	}{
		{"zero_arity", nil, "expects one argument"},
		{"two_arity", []executionValue{valid, valid}, "expects one argument"},
		{"wrong_tag", []executionValue{wrongTag}, "argument must be a string"},
		{"wrong_layout", []executionValue{executionCell(wrongLayout)}, "layout"},
		{"malformed_string", []executionValue{malformed}, "malformed String"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			beforeAllocations := executor.allocations
			_, err := liveStringFromBuiltin(executor, test.args)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want %q", err, test.want)
			}
			if executor.allocations != beforeAllocations {
				t.Fatal("failure allocated an output object")
			}
		})
	}

	releasedExecutor := stringToBuiltinFeasibilityExecutor()
	released := stringFromBuiltinTestString(t, releasedExecutor, []byte("released"))
	collection, err := releasedExecutor.instance.Heap().Collect()
	if err != nil || collection.Collected != 1 {
		t.Fatalf("released String collection=%+v err=%v", collection, err)
	}
	if _, err := liveStringFromBuiltin(releasedExecutor, []executionValue{released}); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released String error=%v", err)
	}
}

func TestStringFromBuiltinLiveInterfacesLifecycleAndCollection(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	heap := executor.instance.Heap()
	source := stringFromBuiltinTestString(t, executor, []byte{0xff, 'A', 0})
	definition := stringToBuiltinFeasibilityInterfaceDefinition(t, heap)
	inner := stringToBuiltinFeasibilityInterface(t, heap, definition, source)
	outer := stringToBuiltinFeasibilityInterface(t, heap, definition, inner)
	result, err := liveStringFromBuiltin(executor, []executionValue{outer})
	if err != nil {
		t.Fatal(err)
	}
	if got := stringFromBuiltinTestArrayBytes(t, executor, result); !bytes.Equal(got, []byte{0xff, 'A', 0}) {
		t.Fatalf("nested result=%v", got)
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
	if _, err := liveStringFromBuiltin(executor, []executionValue{outer}); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released interface error=%v", err)
	}

	malformedExecutor := stringToBuiltinFeasibilityExecutor()
	malformedHeap := malformedExecutor.instance.Heap()
	malformedDefinition := stringToBuiltinFeasibilityInterfaceDefinition(t, malformedHeap)
	malformedSource := stringFromBuiltinTestString(t, malformedExecutor, []byte("bad"))
	malformed := stringToBuiltinFeasibilityInterface(
		t, malformedHeap, malformedDefinition, malformedSource,
	)
	malformedSlot, err := malformedHeap.resolveSlot(semanticabi.ObjectID(malformed.payload()))
	if err != nil {
		t.Fatal(err)
	}
	malformedSlot.object.Fields[1].Cells = nil
	if _, err := liveStringFromBuiltin(malformedExecutor, []executionValue{malformed}); err == nil || !strings.Contains(err.Error(), "malformed InterfaceValue") {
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
	if _, err := liveStringFromBuiltin(cycleExecutor, []executionValue{executionCell(cycleCell)}); err == nil || !strings.Contains(err.Error(), "cyclic InterfaceValue") {
		t.Fatalf("cyclic interface error=%v", err)
	}
}

func liveStringFromBuiltin(
	executor *Executor,
	arguments []executionValue,
) (executionValue, error) {
	return executor.builtin("__able_String_from_builtin", arguments, "Array<u8>")
}

func stringFromBuiltinTestString(
	t testing.TB,
	executor *Executor,
	value []byte,
) executionValue {
	t.Helper()
	cell, err := executor.newString(string(value))
	if err != nil {
		t.Fatal(err)
	}
	return executionCell(cell)
}

func stringFromBuiltinTestArrayBytes(
	t testing.TB,
	executor *Executor,
	value executionValue,
) []byte {
	t.Helper()
	array, err := executor.arrayObject([]executionValue{value}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if array.object == nil || len(array.object.Fields) != 3 {
		t.Fatal("malformed result Array")
	}
	cells := array.object.Fields[0].Cells
	result := make([]byte, len(cells))
	for index, cell := range cells {
		if cell.Tag != semanticabi.TagKindInteger || cell.IsIndirectImmediate() ||
			integerKind(cell.Aux).aux != 6 || cell.Payload > 0xff {
			t.Fatalf("result element %d=%+v, want immediate u8", index, cell)
		}
		result[index] = byte(cell.Payload)
	}
	return result
}
