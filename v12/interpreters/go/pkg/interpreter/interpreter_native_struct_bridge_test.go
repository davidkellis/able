package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type testNativeStructBridge struct {
	carrier any
	fields  []runtime.Value
}

func (b *testNativeStructBridge) NativeStructCarrier() any {
	return b.carrier
}

func (b *testNativeStructBridge) LoadNativeStructField(_ *runtime.StructInstanceValue, index int) (runtime.Value, bool) {
	if b == nil || index < 0 || index >= len(b.fields) {
		return nil, false
	}
	return b.fields[index], true
}

func (b *testNativeStructBridge) StoreNativeStructField(_ *runtime.StructInstanceValue, index int, value runtime.Value) bool {
	if b == nil || index < 0 || index >= len(b.fields) {
		return false
	}
	b.fields[index] = value
	return true
}

func nativeBridgeTestStruct() (*runtime.StructDefinitionValue, *runtime.StructInstanceValue, *testNativeStructBridge) {
	node := ast.StructDef(
		"Box",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "value"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	definition := newStructDefinitionValue(node)
	instance, fields := runtime.NewStructInstancePositionalSized(definition, 1, nil)
	fields[0] = runtime.NewSmallInt(1, runtime.IntegerI32)
	native := &testNativeStructBridge{
		carrier: instance,
		fields:  []runtime.Value{runtime.NewSmallInt(41, runtime.IntegerI32)},
	}
	instance.Native = native
	return definition, instance, native
}

func TestInterpreterNamedMemberAccessUsesNativeStructBridge(t *testing.T) {
	_, instance, native := nativeBridgeTestStruct()
	interp := New()

	got, err := interp.memberAccessOnValue(instance, ast.ID("value"), interp.GlobalEnvironment())
	if err != nil {
		t.Fatalf("member access: %v", err)
	}
	assertIntValue(t, got, runtime.IntegerI32, 41)

	next := runtime.NewSmallInt(42, runtime.IntegerI32)
	if _, err := assignStructMember(interp, instance, ast.ID("value"), next, ast.AssignmentAssign, "", false); err != nil {
		t.Fatalf("member assignment: %v", err)
	}
	assertIntValue(t, native.fields[0], runtime.IntegerI32, 42)
}

func TestBytecodePlannedMemberAccessUsesNativeStructBridge(t *testing.T) {
	definition, instance, native := nativeBridgeTestStruct()
	plan := bytecodeNamedStructMemberPlan{definition: definition, fieldIndex: 0}

	got, ok := bytecodeDirectPlannedStructMemberValue(instance, plan, false)
	if !ok {
		t.Fatal("planned member read did not use native bridge")
	}
	assertIntValue(t, got, runtime.IntegerI32, 41)

	next := runtime.NewSmallInt(43, runtime.IntegerI32)
	got, ok, err := bytecodeDirectPlannedStructMemberSet(New(), instance, plan, next, ast.AssignmentAssign, "", false)
	if err != nil {
		t.Fatalf("planned member assignment: %v", err)
	}
	if !ok {
		t.Fatal("planned member assignment did not use native bridge")
	}
	assertIntValue(t, got, runtime.IntegerI32, 43)
	assertIntValue(t, native.fields[0], runtime.IntegerI32, 43)
}
