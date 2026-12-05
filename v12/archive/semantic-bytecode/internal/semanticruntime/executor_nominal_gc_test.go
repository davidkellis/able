package semanticruntime

import "testing"

func TestNominalConstructionRootsDefinitionCacheAndIntermediateFields(t *testing.T) {
	program := loadStringBridgeAdmissionProgram(t, "sensor_calibration", 14_200)
	instance, err := NewInstanceForProgram(program, FeatureSupport())
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(instance, HostServices{})
	if err != nil {
		t.Fatal(err)
	}
	executor.frameRoot = instance.Heap().OpenRootFrame()
	defer func() {
		if err := instance.Heap().CloseRootFrame(executor.frameRoot); err != nil {
			t.Error(err)
		}
		executor.frameRoot = 0
		if err := executor.Close(); err != nil {
			t.Error(err)
		}
	}()

	definition, err := executor.findStructDefinition("SensorReading")
	if err != nil {
		t.Fatal(err)
	}
	stringField := func(value string) executionValue {
		cell, fieldErr := executor.newString(value)
		if fieldErr != nil {
			t.Fatal(fieldErr)
		}
		return executionCell(cell)
	}
	values := map[string]executionValue{
		"sensor":  stringField("sensor-a"),
		"kind":    stringField("temp"),
		"raw":     integerValue(4, 215),
		"offset":  integerValue(4, 3),
		"scale":   integerValue(4, 2),
		"quality": stringField("ok"),
	}
	executor.allocations = semanticCollectionPeriod
	reading, err := executor.newStruct(definition, values)
	if err != nil {
		t.Fatal(err)
	}

	executor.frames = []*executionFrame{{registers: []executionValue{reading}}}
	executor.allocations = semanticCollectionPeriod
	if _, err := executor.newString("collection trigger"); err != nil {
		t.Fatal(err)
	}
	executor.frames = nil

	sensor, err := executor.getMember(reading, "sensor")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := executor.stringValue(sensor); err != nil || got != "sensor-a" {
		t.Fatalf("sensor field = %q, err=%v", got, err)
	}
	object := executor.defObjects[definition]
	if _, err := instance.Heap().resolveSlot(object); err != nil {
		t.Fatalf("cached nominal definition was not rooted: %v", err)
	}
}

func TestLatePrimitiveStringMemberUsesCanonicalStringOwner(t *testing.T) {
	program := loadStringBridgeAdmissionProgram(t, "sensor_calibration", 14_201)
	instance, err := NewInstanceForProgram(program, FeatureSupport())
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(instance, HostServices{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := executor.Close(); err != nil {
			t.Error(err)
		}
	}()

	cell, err := executor.newString("native")
	if err != nil {
		t.Fatal(err)
	}
	value := executionCell(cell)
	owner, err := executor.nominalName(value)
	if err != nil || owner != "String" {
		t.Fatalf("String owner = %q, err=%v", owner, err)
	}
	function, err := executor.resolveMember(value, "len_bytes")
	if err != nil {
		t.Fatal(err)
	}
	length, err := executor.callFunction(function, []executionValue{value})
	if err != nil {
		t.Fatal(err)
	}
	if length.payload() != 6 {
		t.Fatalf("late String.len_bytes = %d, want 6", length.payload())
	}
}
