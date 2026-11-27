package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestIndexedMismatchRetainsStorage(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"module", `values:Array i64:=[7_i64];failed:=(values[0]="wrong") rescue{case _:MatchError=>true};[failed,values[0]]`},
		{"local", `fn run(){values:Array i64:=[7_i64];failed:=(values[0]="wrong") rescue{case _:MatchError=>true};[failed,values[0]]};run()`},
		{"index_mut", `interface IndexMut K V {fn set(self:Self,key:K,value:V)->void};struct Cell{value:i64};impl IndexMut i64 i64 for Cell{fn set(self:Self,key:i64,value:i64)->void{self.value=value}};fn run(){cell:=Cell{value:7_i64};failed:=(cell[0]="wrong") rescue{case _:MatchError=>true};[failed,cell.value]};run()`},
		{"loop", `fn run(){values:Array i64:=[7_i64];n:=0;while n < 4{do{values[0]="wrong"} rescue{case _:MatchError=>void};n+=1};failed:=(values[0]="wrong") rescue{case _:MatchError=>true};[failed,values[0]]};run()`},
	} {
		for _, mode := range []string{"tree", "bytecode"} {
			t.Run(test.name+"/"+mode, func(t *testing.T) {
				module := mustParseModuleSource(t, test.source)
				var result runtime.Value
				if mode == "tree" {
					result = mustEvalModule(t, New(), module)
				} else {
					result = runBytecodeModule(t, module)
				}
				values, ok := result.(*runtime.ArrayValue)
				if !ok || len(values.Elements) != 2 {
					t.Fatalf("expected failure and retained value: %T (%v)", result, result)
				}
				if raised, ok := values.Elements[0].(runtime.BoolValue); !ok || !raised.Val {
					t.Fatalf("expected raised mismatch: %T (%v)", values.Elements[0], values.Elements[0])
				}
				if value, ok := values.Elements[1].(runtime.IntegerValue); !ok || value.TypeSuffix != runtime.IntegerI64 || value.BigInt().Int64() != 7 {
					t.Fatalf("mismatch changed storage: %T (%v)", values.Elements[1], values.Elements[1])
				}
			})
		}
	}
}

func TestCompoundBindingMismatchRaises(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"module", `x:u8:=7_u8;failed:=(x+=1_i64) rescue{case _:MatchError=>true};[failed,x]`},
		{"local", `fn run(){x:u8:=7_u8;failed:=(x+=1_i64) rescue{case _:MatchError=>true};[failed,x]};run()`},
	} {
		for _, mode := range []string{"tree", "bytecode"} {
			t.Run(test.name+"/"+mode, func(t *testing.T) {
				module := mustParseModuleSource(t, test.source)
				var result runtime.Value
				if mode == "tree" {
					result = mustEvalModule(t, New(), module)
				} else {
					result = runBytecodeModule(t, module)
				}
				values, ok := result.(*runtime.ArrayValue)
				if !ok || len(values.Elements) != 2 {
					t.Fatalf("expected failure and retained value: %T (%v)", result, result)
				}
				if raised, ok := values.Elements[0].(runtime.BoolValue); !ok || !raised.Val {
					t.Fatalf("expected raised mismatch: %T (%v)", values.Elements[0], values.Elements[0])
				}
				if value, ok := values.Elements[1].(runtime.IntegerValue); !ok || value.TypeSuffix != runtime.IntegerU8 || value.BigInt().Int64() != 7 {
					t.Fatalf("mismatch changed storage: %T (%v)", values.Elements[1], values.Elements[1])
				}
			})
		}
	}
}
