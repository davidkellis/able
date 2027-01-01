package main

import (
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/interpreter"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/testcli/events"
)

func decodeTestEvent(interp *interpreter.Interpreter, value runtime.Value) (*testEvent, error) {
	return events.DecodeTestEvent(interp, value)
}

func decodeDescriptorArray(interp *interpreter.Interpreter, value runtime.Value) ([]testDescriptor, error) {
	return events.DecodeDescriptorArray(interp, value)
}

func decodeDescriptor(interp *interpreter.Interpreter, value runtime.Value) (*testDescriptor, error) {
	inst, ok := value.(*runtime.StructInstanceValue)
	if !ok || inst == nil {
		return nil, fmt.Errorf("expected TestDescriptor struct")
	}
	return &testDescriptor{
		FrameworkID: decodeString(interp, structField(inst, "framework_id")),
		ModulePath:  decodeString(interp, structField(inst, "module_path")),
		TestID:      decodeString(interp, structField(inst, "test_id")),
		DisplayName: decodeString(interp, structField(inst, "display_name")),
		Tags:        decodeStringArray(interp, structField(inst, "tags")),
		Metadata:    decodeMetadataArray(interp, structField(inst, "metadata")),
		Location:    decodeLocation(interp, structField(inst, "location")),
	}, nil
}

func decodeFailure(interp *interpreter.Interpreter, value runtime.Value) (*failureData, error) {
	inst, ok := value.(*runtime.StructInstanceValue)
	if !ok || inst == nil {
		return nil, fmt.Errorf("expected TestFailure struct")
	}
	return &failureData{
		Message:  decodeString(interp, structField(inst, "message")),
		Details:  decodeOptionalString(interp, structField(inst, "details")),
		Location: decodeLocation(interp, structField(inst, "location")),
	}, nil
}

func decodeLocation(interp *interpreter.Interpreter, value runtime.Value) *sourceLocation {
	if isNilValue(value) {
		return nil
	}
	inst, ok := value.(*runtime.StructInstanceValue)
	if !ok || inst == nil {
		return nil
	}
	return &sourceLocation{
		ModulePath: decodeString(interp, structField(inst, "module_path")),
		Line:       int(decodeNumber(structField(inst, "line"))),
		Column:     int(decodeNumber(structField(inst, "column"))),
	}
}

func decodeMetadataArray(interp *interpreter.Interpreter, value runtime.Value) []metadataEntry {
	if isNilValue(value) {
		return nil
	}
	arrayVal, err := coerceArrayValue(interp, value, "metadata array")
	if err != nil {
		return nil
	}
	out := make([]metadataEntry, 0, len(arrayVal.Elements))
	for _, entry := range arrayVal.Elements {
		inst, ok := entry.(*runtime.StructInstanceValue)
		if !ok || inst == nil {
			continue
		}
		out = append(out, metadataEntry{
			Key:   decodeString(interp, structField(inst, "key")),
			Value: decodeString(interp, structField(inst, "value")),
		})
	}
	return out
}

func decodeStringArray(interp *interpreter.Interpreter, value runtime.Value) []string {
	if isNilValue(value) {
		return nil
	}
	arrayVal, err := coerceArrayValue(interp, value, "string array")
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(arrayVal.Elements))
	for _, entry := range arrayVal.Elements {
		out = append(out, decodeString(interp, entry))
	}
	return out
}

func decodeString(_ *interpreter.Interpreter, value runtime.Value) string {
	switch v := value.(type) {
	case runtime.StringValue:
		return v.Val
	case *runtime.StringValue:
		if v != nil {
			return v.Val
		}
	}
	return runtimeValueToString(value)
}

func decodeOptionalString(interp *interpreter.Interpreter, value runtime.Value) *string {
	if isNilValue(value) {
		return nil
	}
	decoded := decodeString(interp, value)
	return &decoded
}

func decodeNumber(value runtime.Value) int64 {
	switch v := value.(type) {
	case runtime.IntegerValue:
		if v.Val != nil {
			return v.Val.Int64()
		}
	case *runtime.IntegerValue:
		if v != nil && v.Val != nil {
			return v.Val.Int64()
		}
	}
	return 0
}

func coerceArrayValue(interp *interpreter.Interpreter, value runtime.Value, label string) (*runtime.ArrayValue, error) {
	if value == nil {
		return nil, fmt.Errorf("expected %s", label)
	}
	switch v := value.(type) {
	case *runtime.ArrayValue:
		return v, nil
	default:
		if interp == nil {
			return nil, fmt.Errorf("expected %s", label)
		}
		return interp.CoerceArrayValue(value)
	}
}

func arrayLength(interp *interpreter.Interpreter, value runtime.Value) int {
	arr, err := coerceArrayValue(interp, value, "array")
	if err != nil || arr == nil {
		return 0
	}
	return len(arr.Elements)
}

func structField(inst *runtime.StructInstanceValue, name string) runtime.Value {
	if inst == nil || name == "" {
		return runtime.NilValue{}
	}
	if inst.Fields != nil {
		if value, ok := inst.Fields[name]; ok && value != nil {
			return value
		}
	}
	if inst.Definition != nil && inst.Definition.Node != nil && len(inst.Positional) > 0 {
		for idx, field := range inst.Definition.Node.Fields {
			if field != nil && field.Name != nil && field.Name.Name == name {
				if idx < len(inst.Positional) {
					return inst.Positional[idx]
				}
				break
			}
		}
	}
	return runtime.NilValue{}
}

func structTag(inst *runtime.StructInstanceValue) string {
	if inst == nil || inst.Definition == nil || inst.Definition.Node == nil || inst.Definition.Node.ID == nil {
		return ""
	}
	return inst.Definition.Node.ID.Name
}

func makeStringArray(interp *interpreter.Interpreter, values []string) (runtime.Value, error) {
	elems := make([]runtime.Value, 0, len(values))
	for _, val := range values {
		elems = append(elems, runtime.StringValue{Val: val})
	}
	arr := &runtime.ArrayValue{Elements: elems}
	if interp == nil {
		return arr, nil
	}
	coerced, err := interp.CoerceArrayValue(arr)
	if err != nil {
		return arr, nil
	}
	return coerced, nil
}

func makeIntegerValue(suffix runtime.IntegerType, value int64) runtime.IntegerValue {
	return runtime.IntegerValue{Val: big.NewInt(value), TypeSuffix: suffix}
}

func extractFailure(interp *interpreter.Interpreter, value runtime.Value) *harnessFailure {
	inst, ok := value.(*runtime.StructInstanceValue)
	if !ok || inst == nil {
		return nil
	}
	if structTag(inst) != "TestFailure" {
		return nil
	}
	message := decodeString(interp, structField(inst, "message"))
	details := decodeOptionalString(interp, structField(inst, "details"))
	return &harnessFailure{message: message, details: details}
}

func formatFailure(failure *harnessFailure) string {
	if failure == nil {
		return ""
	}
	if failure.details == nil {
		return failure.message
	}
	return fmt.Sprintf("%s (%s)", failure.message, *failure.details)
}

func isNilValue(value runtime.Value) bool {
	switch value.(type) {
	case nil:
		return true
	case runtime.NilValue:
		return true
	case *runtime.NilValue:
		return true
	default:
		return false
	}
}

func runtimeValueToString(value runtime.Value) string {
	if value == nil {
		return ""
	}
	return formatRuntimeValue(nil, value)
}

func formatMetadata(entries []metadataEntry) string {
	return events.FormatMetadata(entries)
}
