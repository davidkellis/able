package interpreter

import (
	"reflect"
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestArraySlotHooksRaiseInBothModes(t *testing.T) {
	module := mustParseModuleSource(t, `handle:=__able_array_new();checks:=0
 __able_array_write(handle,0,7)
 do{__able_array_read(handle,-1)}or{checks+=100}rescue{case e:Error=>{
  if e.message()=="array index must be non-negative"{checks+=1}
 }}
 (do{__able_array_write(handle,-1,do{checks+=10;9})}ensure{checks+=1000})rescue{case e:Error=>{
  if e.message()=="array index must be non-negative"{checks+=1}
 }}
 if __able_array_size(handle)!=1 || __able_array_read(handle,0)!=7 {checks+=10000}
 checks`)
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			interp := New()
			if mode == "bytecode" {
				interp = NewBytecode()
			}
			got := mustEvalModule(t, interp, module)
			value, ok := got.(runtime.IntegerValue)
			if !ok || value.BigInt().Int64() != 1012 {
				t.Fatalf("lost exception, changed storage or evaluation order: %#v", got)
			}
		})
	}
}

func TestArraySlotWriteHookReturnsActualVoid(t *testing.T) {
	interp := New()
	global := interp.GlobalEnvironment()
	array := interp.newArrayValue([]runtime.Value{runtime.NilValue{}}, 0)
	handle := array.Handle
	sym, err := global.Get("__able_array_write")
	if err != nil {
		t.Fatal(err)
	}
	write := sym.(runtime.NativeFunctionValue)
	values := []runtime.Value{runtime.NilValue{}, runtime.BoolValue{Val: false}, runtime.ErrorValue{Message: "stored", Payload: map[string]runtime.Value{"code": runtime.NewSmallInt(47, runtime.IntegerI32)}}, runtime.VoidValue{}}
	for _, value := range values {
		result, err := write.Impl(&runtime.NativeCallContext{Env: global}, []runtime.Value{
			runtime.NewSmallInt(handle, runtime.IntegerI64), runtime.NewSmallInt(0, runtime.IntegerI32), value,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := result.(runtime.VoidValue); !ok {
			t.Fatalf("successful write of %T returned %T, want void", value, result)
		}
		stored, err := runtime.ArrayStoreRead(handle, 0)
		if err != nil || !reflect.DeepEqual(stored, value) {
			t.Fatalf("lost stored value: %#v, %v", stored, err)
		}
	}
}
