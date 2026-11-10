package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"testing"
)

func TestArrayForUsesNativeIteratorInBothModes(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         int64
	}{
		{"grow", `values:=[1,2];trace:=0;for value in values {trace=trace*10+value;if value==1 {values.length=3;values[2]=3}};trace`, 123},
		{"current_backing", `values:=[1,2];trace:=0;for value in values {trace=trace*10+value;if value==1 {values.length=3;values[1]=9;values[2]=3}};trace`, 193},
		{"rebind", `values:=[1,2];trace:=0;for value in values {trace=trace*10+value;values=[9,8,7]};trace`, 12},
		{"empty", `values:Array i32:=[];trace:=0;for value in values {trace+=value};trace`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module := mustParseModuleSource(t, tc.source)
			for _, mode := range []string{"treewalker", "bytecode"} {
				t.Run(mode, func(t *testing.T) {
					var got runtime.Value
					if mode == "treewalker" {
						got = mustEvalModule(t, New(), module)
					} else {
						got = runBytecodeModule(t, module)
					}
					value, ok := got.(runtime.IntegerValue)
					if !ok || !value.BigInt().IsInt64() || value.BigInt().Int64() != tc.want {
						t.Fatalf("got %#v, want %d", got, tc.want)
					}
				})
			}
		})
	}
}

func TestArrayStorageHandleMaterializesLazyBacking(t *testing.T) {
	interp := New()
	array := &runtime.ArrayValue{Elements: []runtime.Value{runtime.NewSmallInt(9, runtime.IntegerI64)}}
	if array.Handle != 0 {
		t.Fatal("expected lazy array")
	}
	value, err := interp.arrayMember(array, ast.ID("storage_handle"))
	if err != nil {
		t.Fatal(err)
	}
	handle, err := hostIntegerToInt64(value)
	if err != nil || handle == 0 || array.Handle != handle {
		t.Fatalf("invalid handle: %v, %v", value, err)
	}
	state, err := interp.ensureArrayState(array, 0)
	if err != nil || len(state.Values) != 1 {
		t.Fatalf("lost elements: %v, %v", state, err)
	}
	again, err := interp.arrayMember(array, ast.ID("storage_handle"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := hostIntegerToInt64(again)
	if err != nil || second != handle {
		t.Fatal("handle changed without a storage change")
	}
}

func TestForLoopBindsNativeErrorElementsInBothModes(t *testing.T) {
	module := mustParseModuleSource(t, `count:=0;for value in values {count+=1};count`)
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			interp := New()
			if mode == "bytecode" {
				interp = NewBytecode()
			}
			errorValue := runtime.ErrorValue{Message: "element"}
			interp.GlobalEnvironment().Define("values", &runtime.ArrayValue{Elements: []runtime.Value{runtime.NilValue{}, runtime.VoidValue{}, runtime.BoolValue{Val: false}, errorValue, &errorValue}})
			got := mustEvalModule(t, interp, module)
			integer, ok := got.(runtime.IntegerValue)
			if !ok || integer.BigInt().Int64() != 5 {
				t.Fatalf("Error element stopped iteration: %#v", got)
			}
		})
	}
}
