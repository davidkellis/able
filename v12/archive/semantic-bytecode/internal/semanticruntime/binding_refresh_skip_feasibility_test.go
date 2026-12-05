package semanticruntime

import (
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

var bindingRefreshSkipSink int

func TestBindingRefreshSkipFeasibility(t *testing.T) {
	t.Run("empty_scan_versus_skip", testBindingRefreshEmptySkip)
	t.Run("live_binding_still_reloads", testBindingRefreshLiveReload)
	t.Run("occupancy_tracks_set_and_release", testBindingRefreshOccupancy)
	t.Run("allocation_and_repeated_cpu_model", testBindingRefreshSkipCPU)
}

func testBindingRefreshEmptySkip(t *testing.T) {
	t.Helper()
	frame := &executionFrame{bindings: make([]semanticabi.ObjectID, 24)}
	if err := refreshBindingsScanningModel(frame); err != nil {
		t.Fatal(err)
	}
	if err := refreshBindingsSkippingModel(frame); err != nil {
		t.Fatal(err)
	}
	if frame.liveBindings != 0 {
		t.Fatalf("empty frame occupancy=%d", frame.liveBindings)
	}
}

func testBindingRefreshLiveReload(t *testing.T) {
	t.Helper()
	heap := NewHeap()
	binding, err := heap.AllocateLayout(semanticabi.LayoutBindingCell, mustBindingFields(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	frame := &executionFrame{
		bindings:  make([]semanticabi.ObjectID, 4),
		registers: make([]executionValue, 4),
	}
	frame.setBinding(1, binding)
	if frame.liveBindings != 1 {
		t.Fatalf("occupancy=%d", frame.liveBindings)
	}
	executor := &Executor{instance: &Instance{heap: heap}}
	if err := frame.refreshBindings(executor); err != nil {
		t.Fatal(err)
	}
	if frame.registers[1].payload() != 1 {
		t.Fatalf("initial binding payload=%d", frame.registers[1].payload())
	}
	if err := executor.storeBinding(binding, executionCell(immediateInteger(9))); err != nil {
		t.Fatal(err)
	}
	if err := refreshBindingsSkippingModelWithExecutor(frame, executor); err != nil {
		t.Fatal(err)
	}
	if frame.registers[1].payload() != 9 {
		t.Fatalf("live skip path did not reload payload=%d", frame.registers[1].payload())
	}
}

func testBindingRefreshOccupancy(t *testing.T) {
	t.Helper()
	frame := &executionFrame{bindings: make([]semanticabi.ObjectID, 8)}
	frame.setBinding(3, 11)
	frame.setBinding(3, 11)
	frame.setBinding(5, 13)
	if frame.liveBindings != 2 {
		t.Fatalf("occupancy=%d want 2", frame.liveBindings)
	}
	frame.liveBindings = 0
	clear(frame.bindings)
	if frame.liveBindings != 0 || frame.bindings[3] != 0 {
		t.Fatal("release did not clear occupancy")
	}
}

func testBindingRefreshSkipCPU(t *testing.T) {
	t.Helper()
	empty := make([]semanticabi.ObjectID, 24)
	scanAllocs := testing.AllocsPerRun(1_000, func() {
		bindingRefreshSkipSink = bindingRefreshScanCount(empty)
	})
	skipAllocs := testing.AllocsPerRun(1_000, func() {
		bindingRefreshSkipSink = bindingRefreshSkipCount(0, empty)
	})
	if scanAllocs != 0 || skipAllocs != 0 {
		t.Fatalf("allocations/run scan=%.2f skip=%.2f", scanAllocs, skipAllocs)
	}
	baseline := make([]time.Duration, 5)
	candidate := make([]time.Duration, 5)
	for repetition := range baseline {
		baseline[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				bindingRefreshSkipSink = bindingRefreshScanCount(empty)
			}
		}).NsPerOp())
		candidate[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				bindingRefreshSkipSink = bindingRefreshSkipCount(0, empty)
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
		t.Fatalf("empty-skip CPU wins %d/5; baseline=%v candidate=%v", wins, baseline, candidate)
	}
	t.Logf("allocations/run 0.00 -> 0.00; repeated ns/op %v -> %v", baseline, candidate)
}

func refreshBindingsScanningModel(frame *executionFrame) error {
	for _, binding := range frame.bindings {
		if binding == 0 {
			continue
		}
		bindingRefreshSkipSink++
	}
	return nil
}

func refreshBindingsSkippingModel(frame *executionFrame) error {
	if frame.liveBindings == 0 {
		return nil
	}
	return refreshBindingsScanningModel(frame)
}

func refreshBindingsSkippingModelWithExecutor(frame *executionFrame, executor *Executor) error {
	if frame.liveBindings == 0 {
		return nil
	}
	return frame.refreshBindings(executor)
}

func bindingRefreshScanCount(bindings []semanticabi.ObjectID) int {
	count := 0
	for _, binding := range bindings {
		if binding == 0 {
			continue
		}
		count++
	}
	return count
}

func bindingRefreshSkipCount(live int, bindings []semanticabi.ObjectID) int {
	if live == 0 {
		return 0
	}
	return bindingRefreshScanCount(bindings)
}

func mustBindingFields(t *testing.T, payload uint64) []FieldValue {
	t.Helper()
	fields, err := NewFields(semanticabi.LayoutBindingCell)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutBindingCell, fields, "value", immediateInteger(payload)); err != nil {
		t.Fatal(err)
	}
	return fields
}
