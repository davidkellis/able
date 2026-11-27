package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestCheckedBindingMismatchRetainsStorage(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"module", `x:i64:=7_i64;failed:=(x="wrong") rescue {case _: MatchError => true};[failed,x]`},
		{"local", `fn run(){x:i64:=7_i64;failed:=(x="wrong") rescue {case _: MatchError => true};[failed,x]};run()`},
		{"captured", `fn run(){x:i64:=7_i64;update:=fn(){x="wrong"};failed:=update() rescue {case _: MatchError => true};[failed,x]};run()`},
		{"parameter", `fn run(x:i64){failed:=(x="wrong") rescue {case _: MatchError => true};[failed,x]};run(7_i64)`},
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
					t.Fatalf("expected mismatch and retained value, got %T (%v)", result, result)
				}
				if raised, ok := values.Elements[0].(runtime.BoolValue); !ok || !raised.Val {
					t.Fatalf("expected raised mismatch, got %T (%v)", values.Elements[0], values.Elements[0])
				}
				if value, ok := values.Elements[1].(runtime.IntegerValue); !ok || value.TypeSuffix != runtime.IntegerI64 || value.BigInt().Int64() != 7 {
					t.Fatalf("failed assignment changed storage: %T (%v)", values.Elements[1], values.Elements[1])
				}
			})
		}
	}
}
