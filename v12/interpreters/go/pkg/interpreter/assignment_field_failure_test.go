package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestFieldAssignmentMismatchRetainsStorage(t *testing.T) {
	for _, source := range []struct{ name, code string }{
		{"named", `struct Box{value:i64};box:=Box{value:7_i64};failed:=(box.value="wrong") rescue {case _: MatchError => true};[failed,box.value]`},
		{"generic", `struct Box T{value:T};box:Box i64:=Box{value:7_i64};failed:=(box.value="wrong") rescue {case _: MatchError => true};[failed,box.value]`},
		{"positional", `struct Pair{i64,String};pair:=Pair{7_i64,"old"};failed:=(pair.0="wrong") rescue {case _: MatchError => true};[failed,pair.0]`},
		{"cached_positional", `struct Pair{i64,String};pair:=Pair{7_i64,"old"};fn write(pair:Pair,value:i64|String){pair.0=value};write(pair,3_i64);write(pair,7_i64);failed:=write(pair,"wrong") rescue {case _: MatchError => true};[failed,pair.0]`},
	} {
		for _, mode := range []string{"tree", "bytecode"} {
			t.Run(source.name+"/"+mode, func(t *testing.T) {
				module := mustParseModuleSource(t, source.code)
				var result runtime.Value
				if mode == "tree" {
					result = mustEvalModule(t, New(), module)
				} else {
					result = runBytecodeModule(t, module)
				}
				values, ok := result.(*runtime.ArrayValue)
				if !ok || len(values.Elements) != 2 {
					t.Fatalf("expected raised mismatch and retained value, got %T (%v)", result, result)
				}
				if raised, ok := values.Elements[0].(runtime.BoolValue); !ok || !raised.Val {
					t.Fatalf("expected raised MatchError, got %T (%v)", values.Elements[0], values.Elements[0])
				}
				stored, ok := values.Elements[1].(runtime.IntegerValue)
				if !ok || stored.TypeSuffix != runtime.IntegerI64 || stored.BigInt().Int64() != 7 {
					t.Fatalf("failed write changed storage: %T (%v)", values.Elements[1], values.Elements[1])
				}
			})
		}
	}
}
