package semanticruntime

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

var newStructOwnedCarrierSink []semanticabi.Cell

func TestNewStructOwnedCarrierFeasibility(t *testing.T) {
	t.Run("public_setcells_keeps_isolation", testNewStructOwnedCarrierPublicIsolation)
	t.Run("zero_one_many_fields_and_spare_capacity", testNewStructOwnedCarrierWidths)
	t.Run("materialization_and_validation_failure", testNewStructOwnedCarrierFailures)
	t.Run("roots_collection_and_cache_reload", testNewStructOwnedCarrierRoots)
	t.Run("allocation_and_repeated_cpu_model", testNewStructOwnedCarrierAllocationAndCPU)
	t.Run("production_newstruct_relinquishes_private_carrier", testNewStructOwnedCarrierProduction)
}

func testNewStructOwnedCarrierPublicIsolation(t *testing.T) {
	t.Helper()
	values := make([]semanticabi.Cell, 2, 5)
	values[0] = immediateInteger(7)
	values[1] = immediateInteger(11)
	fields, err := NewFields(semanticabi.LayoutStructInstance)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutStructInstance, fields, "fields", values...); err != nil {
		t.Fatal(err)
	}
	if len(fields[1].Cells) != 2 || cap(fields[1].Cells) != 5 {
		t.Fatalf("copied cells len=%d cap=%d", len(fields[1].Cells), cap(fields[1].Cells))
	}
	if &fields[1].Cells[0] == &values[0] {
		t.Fatal("public SetCells retained caller-owned storage")
	}
	values[0] = immediateInteger(99)
	if fields[1].Cells[0] != immediateInteger(7) {
		t.Fatal("public SetCells observed later caller mutation")
	}
}

func testNewStructOwnedCarrierWidths(t *testing.T) {
	t.Helper()
	for _, model := range []struct {
		name     string
		length   int
		capacity int
	}{
		{name: "zero", length: 0, capacity: 0},
		{name: "one", length: 1, capacity: 1},
		{name: "many", length: 6, capacity: 6},
		{name: "spare_capacity", length: 3, capacity: 17},
	} {
		t.Run(model.name, func(t *testing.T) {
			values := newStructCarrierCells(model.length, model.capacity)
			copiedSource := append([]semanticabi.Cell(nil), values...)
			copied, err := publishStructCarrier(true, copiedSource)
			if err != nil {
				t.Fatal(err)
			}
			owned, err := publishStructCarrier(false, values)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := len(owned[1].Cells), model.length; got != want {
				t.Fatalf("owned len=%d, want %d", got, want)
			}
			if model.capacity == 0 {
				if cap(owned[1].Cells) != 0 {
					t.Fatalf("zero carrier cap=%d", cap(owned[1].Cells))
				}
			} else if cap(owned[1].Cells) != model.capacity {
				t.Fatalf("owned cap=%d, want %d", cap(owned[1].Cells), model.capacity)
			}
			if model.length != 0 && &owned[1].Cells[0] != &values[0] {
				t.Fatal("owned setter copied the private carrier")
			}
			if model.length != 0 && &copied[1].Cells[0] == &copiedSource[0] {
				t.Fatal("copy setter reused the private carrier")
			}
			for index := 0; index < model.length; index++ {
				want := immediateInteger(uint64(index + 1))
				if owned[1].Cells[index] != want || copied[1].Cells[index] != want {
					t.Fatalf("field %d owned=%v copied=%v want=%v",
						index, owned[1].Cells[index], copied[1].Cells[index], want)
				}
			}
			if model.length != 0 {
				values[0] = immediateInteger(99)
				if owned[1].Cells[0] != immediateInteger(99) {
					t.Fatal("owned setter did not consume the private carrier")
				}
				if copied[1].Cells[0] != immediateInteger(1) {
					t.Fatal("copy setter lost isolation after later mutation")
				}
			}
		})
	}
}

func testNewStructOwnedCarrierFailures(t *testing.T) {
	t.Helper()
	t.Run("validation", func(t *testing.T) {
		fields, err := NewFields(semanticabi.LayoutStructInstance)
		if err != nil {
			t.Fatal(err)
		}
		if len(fields[1].Cells) != 0 {
			t.Fatalf("fresh struct fields were not empty: %+v", fields[1].Cells)
		}
		err = setCellsOwned(semanticabi.LayoutStructInstance, fields, "missing", immediateInteger(1))
		if err == nil || !strings.Contains(err.Error(), "no compatible cell field missing") {
			t.Fatalf("validation error = %v", err)
		}
		if len(fields[1].Cells) != 0 {
			t.Fatalf("validation failure published cells: %+v", fields[1].Cells)
		}
		err = SetCells(semanticabi.LayoutStructInstance, fields, "missing", immediateInteger(1))
		if err == nil || !strings.Contains(err.Error(), "no compatible cell field missing") {
			t.Fatalf("public validation error = %v", err)
		}
	})
	t.Run("materialization", func(t *testing.T) {
		values := []executionValue{
			executionCell(immediateInteger(1)),
			executionWide(1, 3),
			executionCell(immediateInteger(3)),
		}
		cells, err := collectPrivateStructCells(values, func(value executionValue) (semanticabi.Cell, error) {
			if value.isWide() {
				return semanticabi.Cell{}, fmt.Errorf("semanticruntime: stale wide arena handle")
			}
			return value.cell, nil
		})
		if err == nil || !strings.Contains(err.Error(), "stale wide arena handle") {
			t.Fatalf("materialization error = %v", err)
		}
		if cells != nil {
			t.Fatalf("failed materialization returned cells %#v", cells)
		}
		executor := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_300)
		defer closeNewStructOwnedCarrierExecutor(t, executor)
		definition := mustFindStructDefinition(t, executor, "SensorReading")
		if _, err := executor.definitionObject(definition); err != nil {
			t.Fatal(err)
		}
		before := executor.instance.Heap().Stats().LiveObjects
		_, err = executor.newStruct(definition, map[string]executionValue{
			"sensor": executionWide(1, 3),
		})
		if err == nil || !strings.Contains(err.Error(), "invalid wide arena handle") {
			t.Fatalf("production materialization error = %v", err)
		}
		if got := executor.instance.Heap().Stats().LiveObjects; got != before {
			t.Fatalf("failed materialization published heap objects %d -> %d", before, got)
		}
	})
}

func testNewStructOwnedCarrierRoots(t *testing.T) {
	t.Helper()
	child := immediateInteger(13)
	values := []semanticabi.Cell{child, immediateInteger(17)}
	fields, err := publishStructCarrier(false, values)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetObjects(semanticabi.LayoutStructInstance, fields, "definition", semanticabi.ObjectID(0)); err != nil {
		t.Fatal(err)
	}
	heap := NewHeap()
	id, err := heap.allocateOwnedLayout(semanticabi.LayoutStructInstance, fields)
	if err != nil {
		t.Fatal(err)
	}
	cell, err := heap.Cell(semanticabi.TagKindStructInstance, id)
	if err != nil {
		t.Fatal(err)
	}
	frame := heap.OpenRootFrame(cell)
	collection, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Collected != 0 {
		t.Fatalf("rooted owned struct was collected: %+v", collection)
	}
	slot, err := heap.resolveSlot(id)
	if err != nil {
		t.Fatal(err)
	}
	if &slot.object.Fields[1].Cells[0] != &values[0] {
		t.Fatal("owned heap initialization copied struct field cells")
	}
	if err := heap.CloseRootFrame(frame); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Collected == 0 {
		t.Fatal("unrooted owned struct remained live")
	}
	if _, err := heap.resolveSlot(id); err == nil {
		t.Fatal("collected owned struct still resolved")
	}

	first := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_301)
	second := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_302)
	defer closeNewStructOwnedCarrierExecutor(t, first)
	defer closeNewStructOwnedCarrierExecutor(t, second)
	firstValue := mustNewSensorReading(t, first, "sensor-a")
	secondValue := mustNewSensorReading(t, second, "sensor-b")
	firstCells := structInstanceCells(t, first, firstValue)
	secondCells := structInstanceCells(t, second, secondValue)
	if len(firstCells) == 0 || &firstCells[0] == &secondCells[0] {
		t.Fatal("independent cache reload aliased struct field storage")
	}
	if got, err := first.stringValue(executionCell(firstCells[0])); err != nil || got != "sensor-a" {
		t.Fatalf("first reload sensor = %q err=%v", got, err)
	}
	if got, err := second.stringValue(executionCell(secondCells[0])); err != nil || got != "sensor-b" {
		t.Fatalf("second reload sensor = %q err=%v", got, err)
	}
}

func testNewStructOwnedCarrierAllocationAndCPU(t *testing.T) {
	t.Helper()
	values := newStructCarrierCells(6, 8)
	baselineFields, err := NewFields(semanticabi.LayoutStructInstance)
	if err != nil {
		t.Fatal(err)
	}
	candidateFields, err := NewFields(semanticabi.LayoutStructInstance)
	if err != nil {
		t.Fatal(err)
	}
	baselineAllocs := testing.AllocsPerRun(1_000, func() {
		if setErr := SetCells(semanticabi.LayoutStructInstance, baselineFields, "fields", values...); setErr != nil {
			panic(setErr)
		}
		newStructOwnedCarrierSink = baselineFields[1].Cells
	})
	candidateAllocs := testing.AllocsPerRun(1_000, func() {
		if setErr := setCellsOwned(semanticabi.LayoutStructInstance, candidateFields, "fields", values...); setErr != nil {
			panic(setErr)
		}
		newStructOwnedCarrierSink = candidateFields[1].Cells
	})
	if baselineAllocs < 1 || candidateAllocs != 0 {
		t.Fatalf("allocations/run baseline=%.2f candidate=%.2f", baselineAllocs, candidateAllocs)
	}

	baseline := make([]time.Duration, 5)
	candidate := make([]time.Duration, 5)
	for repetition := range baseline {
		baseline[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			fields, fieldErr := NewFields(semanticabi.LayoutStructInstance)
			if fieldErr != nil {
				benchmark.Fatal(fieldErr)
			}
			benchmark.ResetTimer()
			for iteration := 0; iteration < benchmark.N; iteration++ {
				if setErr := SetCells(semanticabi.LayoutStructInstance, fields, "fields", values...); setErr != nil {
					benchmark.Fatal(setErr)
				}
				newStructOwnedCarrierSink = fields[1].Cells
			}
		}).NsPerOp())
		candidate[repetition] = time.Duration(testing.Benchmark(func(benchmark *testing.B) {
			fields, fieldErr := NewFields(semanticabi.LayoutStructInstance)
			if fieldErr != nil {
				benchmark.Fatal(fieldErr)
			}
			benchmark.ResetTimer()
			for iteration := 0; iteration < benchmark.N; iteration++ {
				if setErr := setCellsOwned(semanticabi.LayoutStructInstance, fields, "fields", values...); setErr != nil {
					benchmark.Fatal(setErr)
				}
				newStructOwnedCarrierSink = fields[1].Cells
			}
		}).NsPerOp())
	}
	t.Logf(
		"allocations/run %.2f -> %.2f; repeated ns/op %v -> %v",
		baselineAllocs,
		candidateAllocs,
		baseline,
		candidate,
	)
}

func testNewStructOwnedCarrierProduction(t *testing.T) {
	t.Helper()
	executor := newStructOwnedCarrierExecutor(t, "sensor_calibration", 14_303)
	defer closeNewStructOwnedCarrierExecutor(t, executor)
	zeroDefinition := findZeroFieldStructDefinition(t, executor)
	before := executor.instance.Heap().Stats().LiveObjects
	zero, err := executor.newStruct(zeroDefinition, nil)
	if err != nil {
		t.Fatal(err)
	}
	zeroCells := structInstanceCells(t, executor, zero)
	if len(zeroCells) != 0 {
		t.Fatalf("zero-field struct cells = %d", len(zeroCells))
	}
	reading := mustNewSensorReading(t, executor, "sensor-a")
	cells := structInstanceCells(t, executor, reading)
	if len(cells) != 6 {
		t.Fatalf("SensorReading width = %d", len(cells))
	}
	if cap(cells) < len(cells) {
		t.Fatalf("production carrier cap=%d len=%d", cap(cells), len(cells))
	}
	if got, err := executor.stringValue(executionCell(cells[0])); err != nil || got != "sensor-a" {
		t.Fatalf("production sensor = %q err=%v", got, err)
	}
	if got := executor.instance.Heap().Stats().LiveObjects; got <= before {
		t.Fatalf("production newStruct did not allocate: before=%d after=%d", before, got)
	}

	executor.frames = []*executionFrame{{registers: []executionValue{reading, zero}}}
	executor.allocations = semanticCollectionPeriod
	if _, err := executor.newString("collection trigger"); err != nil {
		t.Fatal(err)
	}
	if got, err := executor.stringValue(executionCell(structInstanceCells(t, executor, reading)[0])); err != nil || got != "sensor-a" {
		t.Fatalf("rooted production struct did not survive collection: %q err=%v", got, err)
	}
}

func publishStructCarrier(copyValues bool, values []semanticabi.Cell) ([]FieldValue, error) {
	fields, err := NewFields(semanticabi.LayoutStructInstance)
	if err != nil {
		return nil, err
	}
	if err := SetObjects(semanticabi.LayoutStructInstance, fields, "definition", 0); err != nil {
		return nil, err
	}
	if copyValues {
		if err := SetCells(semanticabi.LayoutStructInstance, fields, "fields", values...); err != nil {
			return nil, err
		}
	} else if err := setCellsOwned(semanticabi.LayoutStructInstance, fields, "fields", values...); err != nil {
		return nil, err
	}
	if err := SetScalar(semanticabi.LayoutStructInstance, fields, "type_arguments", 0); err != nil {
		return nil, err
	}
	return fields, nil
}

func collectPrivateStructCells(
	values []executionValue,
	materialize func(executionValue) (semanticabi.Cell, error),
) ([]semanticabi.Cell, error) {
	structFields := make([]semanticabi.Cell, 0, len(values))
	for _, value := range values {
		materialized, err := materialize(value)
		if err != nil {
			return nil, err
		}
		structFields = append(structFields, materialized)
	}
	return structFields, nil
}

func newStructCarrierCells(length, capacity int) []semanticabi.Cell {
	if capacity < length {
		capacity = length
	}
	values := make([]semanticabi.Cell, length, capacity)
	for index := range values {
		values[index] = immediateInteger(uint64(index + 1))
	}
	return values
}

func newStructOwnedCarrierExecutor(t *testing.T, application string, id uint64) *Executor {
	t.Helper()
	program := loadStringBridgeAdmissionProgram(t, application, id)
	instance, err := NewInstanceForProgram(program, FeatureSupport())
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(instance, HostServices{})
	if err != nil {
		t.Fatal(err)
	}
	executor.frameRoot = instance.Heap().OpenRootFrame()
	return executor
}

func closeNewStructOwnedCarrierExecutor(t *testing.T, executor *Executor) {
	t.Helper()
	if executor.frameRoot != 0 {
		if err := executor.instance.Heap().CloseRootFrame(executor.frameRoot); err != nil {
			t.Error(err)
		}
		executor.frameRoot = 0
	}
	if err := executor.Close(); err != nil {
		t.Error(err)
	}
}

func mustFindStructDefinition(t *testing.T, executor *Executor, name string) uint32 {
	t.Helper()
	definition, err := executor.findStructDefinition(name)
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func mustNewSensorReading(t *testing.T, executor *Executor, sensor string) executionValue {
	t.Helper()
	cell, err := executor.newString(sensor)
	if err != nil {
		t.Fatal(err)
	}
	kind, err := executor.newString("temp")
	if err != nil {
		t.Fatal(err)
	}
	quality, err := executor.newString("ok")
	if err != nil {
		t.Fatal(err)
	}
	reading, err := executor.newStruct(mustFindStructDefinition(t, executor, "SensorReading"), map[string]executionValue{
		"sensor":  executionCell(cell),
		"kind":    executionCell(kind),
		"raw":     integerValue(4, 215),
		"offset":  integerValue(4, 3),
		"scale":   integerValue(4, 2),
		"quality": executionCell(quality),
	})
	if err != nil {
		t.Fatal(err)
	}
	return reading
}

func findZeroFieldStructDefinition(t *testing.T, executor *Executor) uint32 {
	t.Helper()
	for index, record := range executor.program.Definitions {
		if record.Kind != semanticabi.ProgramDefinitionStruct {
			continue
		}
		fields := 0
		for member := record.MemberStart; member < record.MemberStart+record.MemberCount; member++ {
			if executor.program.DefinitionMembers[member].Kind == semanticabi.ProgramDefinitionMemberField {
				fields++
			}
		}
		if fields == 0 {
			return uint32(index)
		}
	}
	t.Fatal("program has no zero-field struct")
	return 0
}

func structInstanceCells(t *testing.T, executor *Executor, value executionValue) []semanticabi.Cell {
	t.Helper()
	slot, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(value.payload()))
	if err != nil {
		t.Fatal(err)
	}
	return slot.object.Fields[1].Cells
}
