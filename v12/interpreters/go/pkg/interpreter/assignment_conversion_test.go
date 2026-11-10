package interpreter

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestAssignmentReturnsConvertedBindingValue(t *testing.T) {
	for _, source := range []string{
		`x:i64:=0_i64; r:=(x=13_i32); [x,r]`,
		`r:=(x:i64:=13_i32); [x,r]`,
		`fn run(){x:i64:=0_i64;r:=(x=13_i32);[x,r]};run()`,
		`fn run(){x:i64:=0_i64;update:=fn(){x=13_i32};r:=update();[x,r]};run()`,
		`fn run(){x:i64:=0_i64;do{x:=1_i32;x=2_i32};r:=(x=13_i32);[x,r]};run()`,
		`fn run(x:i64){r:=(x=13_i32);[x,r]};run(0_i64)`,
		`fn run(x:i64){update:=fn(){x=13_i32};r:=update();[x,r]};run(0_i64)`,
		`fn run<T>(initial:T){x:T:=initial;r:=(x=13_i32);[x,r]};run<i32>(0_i32);run<i64>(0_i64)`,
		`struct Box{value:i64};box:=Box{value:0_i64};r:=(box.value=13_i32);[box.value,r]`,
		`struct Box T{value:T};box:Box i64:=Box{value:0_i64};r:=(box.value=13_i32);[box.value,r]`,
		`x:i64|String:=0_i64;r:=(x=13_i32);[x,r]`,
		`source:i32|String:=13_i32;x:i64|String:=0_i64;r:=(x=source);[x,r]`,
		`source:?i32:=13_i32;x:?i64:=0_i64;r:=(x=source);[x,r]`,
		`source:!i32:=13_i32;x:!i64:=0_i64;r:=(x=source);[x,r]`,
		`interface IndexMut Key Value{fn set(self:Self,key:Key,value:Value)->!void};struct Box T{value:T};impl<T> IndexMut i32 T for Box T{fn set(self:Self,key:i32,value:T)->!void{self.value=value;return void}};box:Box i64:=Box{value:0_i64};r:=(box[0]=13_i32);[box.value,r]`,
		`items:Array i64:=[0_i64];r:=(items[0]=13_i32);[items[0],r]`,
		`fn run(){items:Array i64:=[0_i64];r:=(items[0]=13_i32);[items[0],r]};run()`,
		`fn run(){x:i64:=0_i64;r:=(x:i32=13_i32);[x,r]};run()`,
		`fn run(x:i64){r:=(x:i32=13_i32);[x,r]};run(0_i64)`,
		`fn rhs()->i32{13_i32};fn run(){x:i64:=0_i64;r:=(x:i32=rhs());[x,r]};run()`,
	} {
		for _, mode := range []string{"tree", "bytecode"} {
			t.Run(mode+"/"+source, func(t *testing.T) {
				module := mustParseModuleSource(t, source)
				var got runtime.Value
				if mode == "tree" {
					got = mustEvalModule(t, New(), module)
				} else {
					got = runBytecodeModule(t, module)
				}
				array, ok := got.(*runtime.ArrayValue)
				if !ok || len(array.Elements) != 2 {
					t.Fatalf("expected two values, got %T (%v)", got, got)
				}
				for index, value := range array.Elements {
					integer, ok := value.(runtime.IntegerValue)
					if !ok || integer.TypeSuffix != runtime.IntegerI64 || integer.BigInt().Int64() != 13 {
						t.Fatalf("value %d: got %T (%v), want 13_i64", index, value, value)
					}
				}
			})
		}
	}
}

func TestAssignmentConversionSourceConformance(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "05_03_assignment_conversions", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"64", "64", "2147483648", "64", "64", "64", "64", "128", "128", "64", "64", "64", "64", "64", "64", "64", "64", "64", "64", "64", "32", "64", "64", "32", "64", "64", "64", "64", "box", "box", "box", "box", "64", "64", "64", "64", "true", "13", "serial", "parameter", "captured"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, string(source), mode)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, want %v; error %v", got, want, err)
			}
		})
	}
}

func TestDestructuringKeepsOriginalRHSWhileConvertingBindings(t *testing.T) {
	for _, mode := range []string{"tree", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			module := mustParseModuleSource(t, `x:i64:=0_i64;source:=[13_i32];r:=([x]=source);[x,r[0]]`)
			var got runtime.Value
			if mode == "tree" {
				got = mustEvalModule(t, New(), module)
			} else {
				got = runBytecodeModule(t, module)
			}
			array := got.(*runtime.ArrayValue)
			for index, suffix := range []runtime.IntegerType{runtime.IntegerI64, runtime.IntegerI32} {
				value, ok := array.Elements[index].(runtime.IntegerValue)
				if !ok || value.TypeSuffix != suffix || value.BigInt().Int64() != 13 {
					t.Fatalf("value %d: got %T (%v), want 13_%s", index, array.Elements[index], array.Elements[index], suffix)
				}
			}
		})
	}
}

func TestAssignmentReturnsConvertedInterfaceView(t *testing.T) {
	prefix := `interface Named{fn name(self:Self)->String};struct Box{value:i32};impl Named for Box{fn name(self:Self)->String{"box"}};struct Holder{value:Named};`
	for _, body := range []string{
		`holder:=Holder{value:Box{value:0}};r:=(holder.value=Box{value:13});[holder.value,r]`,
		`items:Array Named:=[Box{value:0}];r:=(items[0]=Box{value:13});[items[0],r]`,
		`fn run(){items:Array Named:=[Box{value:0}];r:=(items[0]=Box{value:13});[items[0],r]};run()`,
	} {
		for _, mode := range []string{"tree", "bytecode"} {
			t.Run(mode+"/"+body, func(t *testing.T) {
				module := mustParseModuleSource(t, prefix+body)
				var got runtime.Value
				if mode == "tree" {
					got = mustEvalModule(t, New(), module)
				} else {
					got = runBytecodeModule(t, module)
				}
				array := got.(*runtime.ArrayValue)
				var underlying runtime.Value
				for index, raw := range array.Elements {
					view, ok := raw.(*runtime.InterfaceValue)
					if !ok || view == nil {
						t.Fatalf("value %d: expected captured interface view, got %T", index, raw)
					}
					if index != 0 && view.Underlying != underlying {
						t.Fatal("assignment result lost the stored object identity")
					}
					underlying = view.Underlying
				}
			})
		}
	}
}
