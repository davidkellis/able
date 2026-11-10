package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestArrayCapacityFailuresRaiseInBothModes(t *testing.T) {
	module := mustParseModuleSource(t, `h:=__able_array_new();__able_array_write(h,0,7);checks:=0
 do{__able_array_with_capacity(-1)}or{checks+=100}rescue{case e:Error=>{
  if e.message()=="capacity must be a non-negative integer"{checks+=1}
 }}
 (do{__able_array_reserve(h,-2147483648_i32)}ensure{checks+=10})rescue{case e:Error=>{
  if e.message()=="capacity must be a non-negative integer"{checks+=1}
 }}
 if __able_array_size(h)!=1||__able_array_read(h,0)!=7{checks+=1000}
 checks`)
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			interp := New()
			if mode == "bytecode" {
				interp = NewBytecode()
			}
			got := mustEvalModule(t, interp, module)
			value, ok := got.(runtime.IntegerValue)
			if !ok || value.BigInt().Int64() != 12 {
				t.Fatalf("lost Error channel, diagnostic, cleanup or stored value: %#v", got)
			}
		})
	}
}

func TestArrayCapacityReserveHookPreservesHandleAndValues(t *testing.T) {
	interp := New()
	array := interp.newArrayValue([]runtime.Value{runtime.NewSmallInt(7, runtime.IntegerI32)}, 0)
	handle := array.Handle
	callee, err := interp.GlobalEnvironment().Get("__able_array_reserve")
	if err != nil {
		t.Fatal(err)
	}
	reserve := callee.(runtime.NativeFunctionValue)
	previous := 0
	for _, count := range []int64{9, 0, 1} {
		result, err := reserve.Impl(nil, []runtime.Value{runtime.NewSmallInt(handle, runtime.IntegerI64), runtime.NewSmallInt(count, runtime.IntegerI32)})
		if err != nil {
			t.Fatal(err)
		}
		actual, ok := result.(runtime.IntegerValue)
		if !ok || actual.TypeSuffix != runtime.IntegerI64 || actual.Int64Fast() != handle {
			t.Fatalf("reserve must retain the opaque i64 handle: %#v", result)
		}
		size, err := runtime.ArrayStoreSize(handle)
		if err != nil || size != 1 {
			t.Fatalf("changed length: %d, %v", size, err)
		}
		capacity, err := runtime.ArrayStoreCapacity(handle)
		if err != nil || capacity < 9 || capacity < previous {
			t.Fatalf("shrunk backing: %d, %v", capacity, err)
		}
		element, err := runtime.ArrayStoreRead(handle, 0)
		stored, ok := element.(runtime.IntegerValue)
		if err != nil || !ok || stored.Int64Fast() != 7 {
			t.Fatalf("lost element: %#v, %v", element, err)
		}
		previous = capacity
	}
}
