package semanticruntime

import (
	"crypto/sha256"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestWideRegisterArenaRejectsStaleGeneration(t *testing.T) {
	executor := &Executor{}
	value, err := executor.newWideInteger(5, uint128{high: 7, low: 11})
	if err != nil {
		t.Fatal(err)
	}
	if err := executor.rotateWideChunk(); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.wideInteger(value); err == nil ||
		!strings.Contains(err.Error(), "stale wide arena handle") {
		t.Fatalf("stale handle lookup = %v", err)
	}
}

func TestWideRegisterEscapeMaterializesAndRemainsRooted(t *testing.T) {
	heap := NewHeap()
	executor := &Executor{instance: &Instance{heap: heap}}
	want := uint128{high: 0x123456789abcdef0, low: 0xfedcba9876543210}
	value, err := executor.newWideInteger(10, want)
	if err != nil {
		t.Fatal(err)
	}
	cell, err := executor.materializeValue(value)
	if err != nil {
		t.Fatal(err)
	}
	if cell.Tag != semanticabi.TagKindInteger || !cell.IsIndirectImmediate() {
		t.Fatalf("escaped cell = %#v, want canonical indirect integer", cell)
	}
	root := heap.OpenRootFrame(cell)
	if _, err := heap.Collect(); err != nil {
		t.Fatal(err)
	}
	got, err := executor.wideInteger(executionCell(cell))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("wide value = %#v, want %#v", got, want)
	}
	if err := heap.CloseRootFrame(root); err != nil {
		t.Fatal(err)
	}
}

func TestExecutorRefreshesOneConsolidatedFrameRoot(t *testing.T) {
	heap := NewHeap()
	executor := &Executor{instance: &Instance{heap: heap}}
	cell, err := executor.newString("rooted")
	if err != nil {
		t.Fatal(err)
	}
	wide, err := executor.newWideInteger(5, uint128{high: 1, low: 2})
	if err != nil {
		t.Fatal(err)
	}
	executor.frames = []*executionFrame{{
		registers: []executionValue{executionCell(cell), wide},
	}}
	executor.frameRoot = heap.OpenRootFrame()
	executor.allocations = semanticCollectionPeriod
	if err := executor.maybeCollect(); err != nil {
		t.Fatal(err)
	}
	roots := heap.Roots().Snapshot()
	if len(roots) != 1 || roots[0].Category != RootFrames ||
		len(roots[0].Cells) != 1 || roots[0].Cells[0] != cell {
		t.Fatalf("consolidated roots = %#v", roots)
	}
	if err := heap.CloseRootFrame(executor.frameRoot); err != nil {
		t.Fatal(err)
	}
}

func TestExecutorPreflightFailureDoesNotOpenRootsOrAllocate(t *testing.T) {
	program := instanceTestProgram(t)
	image, err := semanticabi.Decode(program.Functions[0].Code)
	if err != nil {
		t.Fatal(err)
	}
	image.Strings = append(image.Strings, "unsupported_builtin")
	image.CallTargets = []semanticabi.CallTarget{{
		Kind: semanticabi.CallTargetBuiltin,
		Name: uint32(len(image.Strings) - 1),
	}}
	image.Functions[0].InstructionCount = 3
	image.Instructions = []semanticabi.Instruction{
		{Opcode: semanticabi.OpLoadConst, Source: 0, Block: 0, Operands: []uint32{0, 0}},
		{Opcode: semanticabi.OpInvoke, Source: 0, Block: 0, Operands: []uint32{0, 0, 0}},
		{Opcode: semanticabi.OpReturnValue, Source: 0, Block: 0, Operands: []uint32{0}},
	}
	code, err := semanticabi.Encode(image)
	if err != nil {
		t.Fatal(err)
	}
	program.Functions[0].Code = code
	program.Functions[0].CodeIdentity = sha256.Sum256(code)
	instance, err := NewInstanceForProgram(program, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewExecutor(instance, HostServices{}); err == nil ||
		!strings.Contains(err.Error(), "unresolved call target") {
		t.Fatalf("executor preflight = %v", err)
	}
	if roots := instance.Roots().Snapshot(); len(roots) != 0 {
		t.Fatalf("roots after failed preflight = %#v", roots)
	}
	if stats := instance.Heap().Stats(); stats.LiveObjects != 0 {
		t.Fatalf("live objects after failed preflight = %d", stats.LiveObjects)
	}
}
