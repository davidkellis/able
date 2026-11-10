package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestNativeArrayAssignmentReturnsInspectableErrorsInBothModes(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"write_bounds", `values:Array i64:=[7_i64];values[9]=3_i64`, "index 9 out of bounds for length 1"},
		{"getter_bounds", `values:Array i64:=[7_i64];values[9]+=3_i64`, "index 9 out of bounds for length 1"},
		{"payload_identity", `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
problem:=Problem {message:"original"};values:Array (!i64):=[problem]
result:=(values[0]+=3_i64)
result match {case failure:Problem=>{failure.message="same";problem.message},case _=>"bad"}`, "same"},
		{"setter_after_resize", `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Amount {value:i64}
values:Array Amount:=[Amount {value:7_i64}]
impl Add i64 Amount for Amount {fn add(self:Self,rhs:i64)->Amount {values.length=0;Amount {value:self.value+rhs}}}
values[0]+=3_i64`, "index 0 out of bounds for length 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module := mustParseModuleSource(t, tc.source)
			for _, mode := range []string{"treewalker", "bytecode"} {
				t.Run(mode, func(t *testing.T) {
					var value runtime.Value
					if mode == "treewalker" {
						value = mustEvalModule(t, New(), module)
					} else {
						value = runBytecodeModule(t, module)
					}
					if tc.name == "payload_identity" {
						got, ok := value.(runtime.StringValue)
						if !ok || got.Val != tc.want {
							t.Fatalf("got %#v, want %q", value, tc.want)
						}
					} else {
						got, ok := value.(runtime.ErrorValue)
						if !ok || got.Message != tc.want {
							t.Fatalf("got %#v, want Error %q", value, tc.want)
						}
					}
				})
			}
		})
	}
}
