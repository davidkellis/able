package semanticruntime

import (
	"testing"
	"time"
	"unsafe"
)

var callDispatchFetchSink uint64

func TestCallDispatchFetchFeasibility(t *testing.T) {
	t.Run("dispatch_record_width", testCallDispatchWidth)
	t.Run("copy_versus_pointer_isolation", testCallDispatchIsolation)
	t.Run("frozen_image_and_nil_failure", testCallDispatchFrozenAndNil)
	t.Run("allocation_and_repeated_cpu_model", testCallDispatchFetchCPU)
}

func testCallDispatchWidth(t *testing.T) {
	t.Helper()
	if got := unsafe.Sizeof(callDispatch{}); got != 72 {
		t.Fatalf("callDispatch size=%d, want 72", got)
	}
}

func testCallDispatchIsolation(t *testing.T) {
	t.Helper()
	instruction := executableInstruction{
		dispatch: callDispatch{
			builtin:      "__able_array_size",
			function:     7,
			member:       "get",
			dropReceiver: true,
		},
	}
	copied := callDispatchCopyingModel(&instruction)
	pointed := callDispatchPointerModel(&instruction)
	if copied.builtin != "__able_array_size" || pointed.builtin != "__able_array_size" {
		t.Fatalf("builtin copy=%q pointer=%q", copied.builtin, pointed.builtin)
	}
	if pointed != &instruction.dispatch {
		t.Fatal("pointer fetch did not return the frozen dispatch")
	}
	instruction.dispatch.builtin = "mutated"
	if copied.builtin != "__able_array_size" {
		t.Fatal("value copy observed later image mutation")
	}
	if pointed.builtin != "mutated" {
		t.Fatal("pointer fetch did not see the frozen record")
	}
}

func testCallDispatchFrozenAndNil(t *testing.T) {
	t.Helper()
	first := executableInstruction{dispatch: callDispatch{function: 3, member: "len"}}
	second := executableInstruction{dispatch: callDispatch{function: 3, member: "len"}}
	a := callDispatchPointerModel(&first)
	b := callDispatchPointerModel(&second)
	if a == b {
		t.Fatal("independent images aliased dispatch storage")
	}
	first.dispatch.member = "other"
	if b.member != "len" {
		t.Fatal("reload aliasing mutated the second image")
	}
	if callDispatchConsume(nil) != 0 {
		t.Fatal("nil dispatch consume should be zero")
	}
	executor := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_410)
	defer closeNewStructOwnedCarrierExecutor(t, executor)
	before := snapshotDispatchBuiltins(executor)
	reading := mustNewSensorReading(t, executor, "sensor-a")
	if reading.tag() == 0 {
		t.Fatal("sensor construction failed")
	}
	after := snapshotDispatchBuiltins(executor)
	if len(after) != len(before) {
		t.Fatalf("execution grew dispatch records %d -> %d", len(before), len(after))
	}
	for index := range before {
		if after[index] != before[index] {
			t.Fatalf("execution mutated dispatch builtin at %d", index)
		}
	}
}

func testCallDispatchFetchCPU(t *testing.T) {
	t.Helper()
	stream := newCallDispatchFetchStream(1 << 10)
	copyAllocs := testing.AllocsPerRun(1_000, func() {
		callDispatchCopyingConsume(stream)
	})
	pointerAllocs := testing.AllocsPerRun(1_000, func() {
		callDispatchPointerConsume(stream)
	})
	if copyAllocs != 0 || pointerAllocs != 0 {
		t.Fatalf("allocations/run copy=%.2f pointer=%.2f", copyAllocs, pointerAllocs)
	}
	baseline := make([]time.Duration, 5)
	candidate := make([]time.Duration, 5)
	for repetition := range baseline {
		baseline[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				callDispatchCopyingConsume(stream)
			}
		}).NsPerOp())
		candidate[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				callDispatchPointerConsume(stream)
			}
		}).NsPerOp())
	}
	wins := 0
	for index := range baseline {
		if candidate[index] < baseline[index] {
			wins++
		}
	}
	if wins < 4 {
		t.Fatalf("pointer fetch CPU wins %d/5; baseline=%v candidate=%v", wins, baseline, candidate)
	}
	t.Logf("allocations/run 0.00 -> 0.00; repeated ns/op %v -> %v", baseline, candidate)
}

func callDispatchCopyingModel(instruction *executableInstruction) callDispatch {
	return instruction.dispatch
}

func callDispatchPointerModel(instruction *executableInstruction) *callDispatch {
	return &instruction.dispatch
}

func callDispatchConsume(dispatch *callDispatch) uint64 {
	if dispatch == nil {
		return 0
	}
	total := uint64(dispatch.function) + uint64(len(dispatch.builtin)) + uint64(len(dispatch.member))
	if dispatch.dropReceiver {
		total++
	}
	if dispatch.interfaceDispatch {
		total += uint64(len(dispatch.interfaceUpcasts))
	}
	return total
}

func callDispatchCopyingConsume(code []executableInstruction) {
	var total uint64
	for index := range code {
		dispatch := code[index].dispatch
		total += callDispatchConsume(&dispatch)
	}
	callDispatchFetchSink = total
}

func callDispatchPointerConsume(code []executableInstruction) {
	var total uint64
	for index := range code {
		total += callDispatchConsume(&code[index].dispatch)
	}
	callDispatchFetchSink = total
}

func newCallDispatchFetchStream(length int) []executableInstruction {
	stream := make([]executableInstruction, length)
	for index := range stream {
		switch index % 3 {
		case 0:
			stream[index].dispatch = callDispatch{builtin: "__able_array_size"}
		case 1:
			stream[index].dispatch = callDispatch{function: uint32(index + 1)}
		default:
			stream[index].dispatch = callDispatch{member: "get", dropReceiver: index%2 == 0}
		}
	}
	return stream
}

func snapshotDispatchBuiltins(executor *Executor) []string {
	names := make([]string, 0)
	for _, code := range executor.functions {
		if code == nil {
			continue
		}
		for index := range code.instructions {
			names = append(names, code.instructions[index].dispatch.builtin)
		}
	}
	return names
}
