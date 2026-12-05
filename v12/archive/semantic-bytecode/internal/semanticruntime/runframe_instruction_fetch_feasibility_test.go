package semanticruntime

import (
	"testing"
	"time"
	"unsafe"

	"able/interpreter-go/internal/semanticabi"
)

var runFrameFetchSink uint64

func TestRunFrameInstructionFetchFeasibility(t *testing.T) {
	t.Run("instruction_record_width", testRunFrameInstructionWidth)
	t.Run("copy_versus_pointer_isolation", testRunFrameInstructionIsolation)
	t.Run("frozen_image_and_cache_reload", testRunFrameInstructionFrozenImage)
	t.Run("allocation_and_repeated_cpu_model", testRunFrameInstructionFetchCPU)
}

func testRunFrameInstructionWidth(t *testing.T) {
	t.Helper()
	if got := unsafe.Sizeof(executableInstruction{}); got != 256 {
		t.Fatalf("executableInstruction size=%d, want 256", got)
	}
	if got := unsafe.Sizeof(callDispatch{}); got != 72 {
		t.Fatalf("callDispatch size=%d, want 72", got)
	}
}

func testRunFrameInstructionIsolation(t *testing.T) {
	t.Helper()
	code := []executableInstruction{
		{opcode: semanticabi.OpMoveValue, operands: []uint32{0, 1}, source: 11},
		{opcode: semanticabi.OpInvoke, operands: []uint32{0, 1, 2}, name: "call"},
	}
	copied := runFrameFetchCopyingModel(code, 1)
	pointed := runFrameFetchPointerModel(code, 1)
	if copied.opcode != semanticabi.OpInvoke || pointed.opcode != semanticabi.OpInvoke {
		t.Fatalf("fetched opcode copy=%d pointer=%d", copied.opcode, pointed.opcode)
	}
	if &copied.operands[0] != &code[1].operands[0] {
		t.Fatal("operand slice should alias the frozen image")
	}
	if pointed != &code[1] {
		t.Fatal("pointer fetch did not return the frozen instruction")
	}
	code[1].name = "mutated"
	if copied.name != "call" {
		t.Fatal("value copy observed later image mutation")
	}
	if pointed.name != "mutated" {
		t.Fatal("pointer fetch did not see the frozen record")
	}
}

func testRunFrameInstructionFrozenImage(t *testing.T) {
	t.Helper()
	first := []executableInstruction{{opcode: semanticabi.OpJump, operands: []uint32{2}}}
	second := []executableInstruction{{opcode: semanticabi.OpJump, operands: []uint32{2}}}
	a := runFrameFetchPointerModel(first, 0)
	b := runFrameFetchPointerModel(second, 0)
	if a == b {
		t.Fatal("independent cache reloads aliased instruction storage")
	}
	first[0].operands[0] = 99
	if b.operands[0] != 2 {
		t.Fatal("reload aliasing mutated the second image")
	}
	executor := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_400)
	defer closeNewStructOwnedCarrierExecutor(t, executor)
	before := snapshotInstructionOpcodes(executor)
	if len(before) == 0 {
		t.Fatal("compiled image has no instructions")
	}
	reading := mustNewSensorReading(t, executor, "sensor-a")
	if reading.tag() == 0 {
		t.Fatal("sensor construction failed")
	}
	after := snapshotInstructionOpcodes(executor)
	if len(after) != len(before) {
		t.Fatalf("execution grew the instruction image %d -> %d", len(before), len(after))
	}
	for index := range before {
		if after[index] != before[index] {
			t.Fatalf("execution mutated opcode at %d: %d -> %d", index, before[index], after[index])
		}
	}
}

func testRunFrameInstructionFetchCPU(t *testing.T) {
	t.Helper()
	stream := newRunFrameFetchStream(1 << 10)
	copyAllocs := testing.AllocsPerRun(1_000, func() {
		runFrameFetchCopyingConsume(stream)
	})
	pointerAllocs := testing.AllocsPerRun(1_000, func() {
		runFrameFetchPointerConsume(stream)
	})
	if copyAllocs != 0 || pointerAllocs != 0 {
		t.Fatalf("allocations/run copy=%.2f pointer=%.2f", copyAllocs, pointerAllocs)
	}
	baseline := make([]time.Duration, 5)
	candidate := make([]time.Duration, 5)
	for repetition := range baseline {
		baseline[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				runFrameFetchCopyingConsume(stream)
			}
		}).NsPerOp())
		candidate[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				runFrameFetchPointerConsume(stream)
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

func runFrameFetchCopyingModel(code []executableInstruction, pc int) executableInstruction {
	return code[pc]
}

func runFrameFetchPointerModel(code []executableInstruction, pc int) *executableInstruction {
	return &code[pc]
}

func runFrameFetchCopyingConsume(code []executableInstruction) {
	var total uint64
	for pc := 0; pc < len(code); pc++ {
		instruction := code[pc]
		total += uint64(instruction.opcode) + uint64(len(instruction.operands))
		total += uint64(instruction.source) + uint64(instruction.resultAux)
		if instruction.dispatch.function != 0 {
			total += uint64(len(instruction.dispatch.builtin))
		}
	}
	runFrameFetchSink = total
}

func runFrameFetchPointerConsume(code []executableInstruction) {
	var total uint64
	for pc := 0; pc < len(code); pc++ {
		instruction := &code[pc]
		total += uint64(instruction.opcode) + uint64(len(instruction.operands))
		total += uint64(instruction.source) + uint64(instruction.resultAux)
		if instruction.dispatch.function != 0 {
			total += uint64(len(instruction.dispatch.builtin))
		}
	}
	runFrameFetchSink = total
}

func newRunFrameFetchStream(length int) []executableInstruction {
	opcodes := []uint16{
		semanticabi.OpMoveValue,
		semanticabi.OpInvoke,
		semanticabi.OpLoadConst,
		semanticabi.OpBranch,
		semanticabi.OpBinaryValue,
		semanticabi.OpJump,
		semanticabi.OpGetMemberValue,
		semanticabi.OpReturnValue,
	}
	stream := make([]executableInstruction, length)
	for index := range stream {
		opcode := opcodes[index%len(opcodes)]
		stream[index] = executableInstruction{
			opcode:   opcode,
			operands: []uint32{uint32(index), uint32(index + 1), uint32(index + 2)},
			source:   uint32(index),
			dispatch: callDispatch{function: uint32(index % 3)},
		}
		if opcode == semanticabi.OpInvoke {
			stream[index].dispatch.builtin = "__able_array_size"
		}
	}
	return stream
}

func snapshotInstructionOpcodes(executor *Executor) []uint16 {
	opcodes := make([]uint16, 0)
	for _, code := range executor.functions {
		if code == nil {
			continue
		}
		for _, instruction := range code.instructions {
			opcodes = append(opcodes, instruction.opcode)
		}
	}
	return opcodes
}
