package semanticruntime

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestCharFromCodepointLiveDirectCarriersAndUnicodeBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		aux     uint32
		payload uint64
	}{
		{"default_i32_nul", 0, 0},
		{"i8_ascii", 1, 'A'},
		{"i16_two_byte_max", 2, 0x7ff},
		{"i32_three_byte_min", 3, 0x800},
		{"i64_before_surrogates", 4, 0xd7ff},
		{"u8_ascii_decoder_carrier", 6, 'z'},
		{"u16_after_surrogates", 7, 0xe000},
		{"u32_non_bmp_min", 8, 0x10000},
		{"u64_max_scalar", 9, 0x10ffff},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := stringToBuiltinFeasibilityExecutor()
			argument := integerValue(test.aux, test.payload)
			beforeAllocations := executor.allocations
			result, err := liveCharFromCodepoint(
				executor, []executionValue{argument},
			)
			if err != nil {
				t.Fatal(err)
			}
			if result.tag() != semanticabi.TagKindChar || result.aux() != 0 ||
				result.payload() != test.payload || result.isWide() {
				t.Fatalf("result=%+v, want immediate char U+%04X", result, test.payload)
			}
			if executor.allocations != beforeAllocations ||
				executor.instance.Heap().Stats().LiveObjects != 0 ||
				executor.instance.Heap().Stats().LiveHosts != 0 ||
				executor.stats.OrdinaryCrossings != 0 ||
				executor.stats.HostCrossings != 0 {
				t.Fatalf("allocation/crossing growth allocations=%d stats=%+v heap=%+v",
					executor.allocations-beforeAllocations,
					executor.stats, executor.instance.Heap().Stats())
			}
		})
	}
}

func TestCharFromCodepointLiveDirectConversionAllocatesNothing(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	argument := []executionValue{integerValue(3, 0x1f600)}
	allocations := testing.AllocsPerRun(1_000, func() {
		result, err := executor.charFromCodepoint(argument)
		if err != nil || result.tag() != semanticabi.TagKindChar ||
			result.payload() != 0x1f600 {
			panic("unexpected direct char conversion result")
		}
	})
	if allocations != 0 {
		t.Fatalf("direct conversion Go allocations=%v, want 0", allocations)
	}
}

func TestCharFromCodepointLiveRejectsInvalidCarrierAndScalar(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	valid := integerValue(3, 'A')
	indirect := executionCell(stringToBuiltinFeasibilityIndirectInteger(
		t, executor, 5, 'A',
	))
	wide, err := executor.newWideInteger(5, uint128{low: 'A'})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []executionValue
		want string
	}{
		{"zero_arity", nil, "expects one argument"},
		{"two_arity", []executionValue{valid, valid}, "expects one argument"},
		{"wrong_tag", []executionValue{boolValue(true)}, "must be an integer"},
		{"negative_i32", []executionValue{integerValue(3, ^uint64(0))}, "Unicode range"},
		{"above_max_i32", []executionValue{integerValue(3, 0x110000)}, "Unicode range"},
		{"above_max_u64", []executionValue{integerValue(9, ^uint64(0))}, "Unicode range"},
		{"surrogate_start", []executionValue{integerValue(3, 0xd800)}, "invalid Unicode"},
		{"surrogate_middle", []executionValue{integerValue(3, 0xdbff)}, "invalid Unicode"},
		{"surrogate_end", []executionValue{integerValue(3, 0xdfff)}, "invalid Unicode"},
		{"direct_i128_aux", []executionValue{integerValue(5, 'A')}, "direct integer carrier"},
		{"direct_u128_aux", []executionValue{integerValue(10, 'A')}, "direct integer carrier"},
		{"unknown_integer_aux", []executionValue{integerValue(11, 'A')}, "direct integer carrier"},
		{"indirect_integer", []executionValue{indirect}, "direct integer carrier"},
		{"arena_wide_integer", []executionValue{wide}, "direct integer carrier"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			beforeAllocations := executor.allocations
			_, err := liveCharFromCodepoint(executor, test.args)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want %q", err, test.want)
			}
			if executor.allocations != beforeAllocations {
				t.Fatal("failure allocated an output object")
			}
		})
	}
}

func TestCharFromCodepointLiveInterfacesLifecycleAndCollection(t *testing.T) {
	executor := stringToBuiltinFeasibilityExecutor()
	heap := executor.instance.Heap()
	definition := stringToBuiltinFeasibilityInterfaceDefinition(t, heap)
	inner := stringToBuiltinFeasibilityInterface(
		t, heap, definition, integerValue(6, 'A'),
	)
	outer := stringToBuiltinFeasibilityInterface(t, heap, definition, inner)
	result, err := liveCharFromCodepoint(executor, []executionValue{outer})
	if err != nil {
		t.Fatal(err)
	}
	if result.tag() != semanticabi.TagKindChar || result.payload() != 'A' {
		t.Fatalf("nested result=%+v, want immediate A", result)
	}
	frame := heap.OpenRootFrame(outer.cell, result.cell)
	collection, err := heap.Collect()
	if err != nil || collection.Collected != 0 || collection.Reachable != 3 {
		t.Fatalf("rooted collection=%+v err=%v", collection, err)
	}
	if err := heap.CloseRootFrame(frame); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil || collection.Collected != 3 || heap.Stats().LiveObjects != 0 {
		t.Fatalf("released collection=%+v stats=%+v err=%v", collection, heap.Stats(), err)
	}
	if _, err := liveCharFromCodepoint(executor, []executionValue{outer}); err == nil || !strings.Contains(err.Error(), "released") {
		t.Fatalf("released interface error=%v", err)
	}

	malformedExecutor := stringToBuiltinFeasibilityExecutor()
	malformedHeap := malformedExecutor.instance.Heap()
	malformedDefinition := stringToBuiltinFeasibilityInterfaceDefinition(
		t, malformedHeap,
	)
	malformed := stringToBuiltinFeasibilityInterface(
		t, malformedHeap, malformedDefinition, integerValue(3, 'A'),
	)
	malformedSlot, err := malformedHeap.resolveSlot(
		semanticabi.ObjectID(malformed.payload()),
	)
	if err != nil {
		t.Fatal(err)
	}
	malformedSlot.object.Fields[1].Cells = nil
	if _, err := liveCharFromCodepoint(
		malformedExecutor, []executionValue{malformed},
	); err == nil || !strings.Contains(err.Error(), "malformed InterfaceValue") {
		t.Fatalf("malformed interface error=%v", err)
	}

	cycleExecutor := stringToBuiltinFeasibilityExecutor()
	cycleHeap := cycleExecutor.instance.Heap()
	cycleDefinition := stringToBuiltinFeasibilityInterfaceDefinition(t, cycleHeap)
	cycleID, err := cycleHeap.ReserveLayout(semanticabi.LayoutInterfaceValue)
	if err != nil {
		t.Fatal(err)
	}
	cycleCell, err := semanticabi.ReferenceCell(
		semanticabi.TagKindInterfaceValue, 1, cycleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := NewFields(semanticabi.LayoutInterfaceValue)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(
		semanticabi.LayoutInterfaceValue, fields, "interface", cycleDefinition,
	); err != nil {
		t.Fatal(err)
	}
	if err := SetCells(
		semanticabi.LayoutInterfaceValue, fields, "underlying", cycleCell,
	); err != nil {
		t.Fatal(err)
	}
	if err := SetScalar(
		semanticabi.LayoutInterfaceValue, fields, "type_arguments", 1,
	); err != nil {
		t.Fatal(err)
	}
	if err := cycleHeap.Initialize(cycleID, fields); err != nil {
		t.Fatal(err)
	}
	if _, err := liveCharFromCodepoint(
		cycleExecutor, []executionValue{executionCell(cycleCell)},
	); err == nil || !strings.Contains(err.Error(), "cyclic InterfaceValue") {
		t.Fatalf("cyclic interface error=%v", err)
	}
}

func liveCharFromCodepoint(
	executor *Executor,
	arguments []executionValue,
) (executionValue, error) {
	return executor.builtin("__able_char_from_codepoint", arguments, "char")
}
