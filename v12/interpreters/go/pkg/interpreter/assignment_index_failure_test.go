package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestIndexedMismatchRetainsStorage(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"module", `values:Array i64:=[7_i64];failed:=(values[0]="wrong");[failed,values[0]]`},
		{"local", `fn run(){values:Array i64:=[7_i64];failed:=(values[0]="wrong");[failed,values[0]]};run()`},
		{"loop", `fn run(){values:Array i64:=[7_i64];n:=0;while n < 4{(values[0]="wrong") or{err=>void};n+=1};failed:=(values[0]="wrong");[failed,values[0]]};run()`},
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
				if failure, ok := values.Elements[0].(runtime.ErrorValue); !ok || failure.Message == "" {
					t.Fatalf("expected returned diagnostic: %T (%v)", values.Elements[0], values.Elements[0])
				}
				if value, ok := values.Elements[1].(runtime.IntegerValue); !ok || value.TypeSuffix != runtime.IntegerI64 || value.BigInt().Int64() != 7 {
					t.Fatalf("mismatch changed storage: %T (%v)", values.Elements[1], values.Elements[1])
				}
			})
		}
	}
}
