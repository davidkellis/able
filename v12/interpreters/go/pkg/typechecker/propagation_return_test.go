package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestCompletionPropagationReturnContracts(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"completion", `fn done()->!void{void};fn install()->!void{done()!;void}`, ""},
		{"alias", `type Completion=!void;fn done()->Completion{void};fn install()->Completion{done()!;void}`, ""},
		{"explicit_union", `type Completion=Error|void;fn done()->Completion{void};fn install()->Completion{done()!;void}`, ""},
		{"all_failures", `fn read()->!(?i32){nil};fn pass()->nil|Error|i32{read()!}`, ""},
		{"false", `fn flag()->bool{false!}`, ""},
		{"void_function", `fn done()->!void{void};fn wrong()->void{done()!}`, "must accept propagated"},
		{"void_main", `fn done()->!void{void};fn main()->void{done()!}`, "must accept propagated"},
		{"alias_void", `type Unit=void;fn done()->!void{void};fn wrong()->Unit{done()!}`, "must accept propagated"},
		{"missing_nil", `fn read()->!nil{nil};fn wrong()->!void{read()!;void}`, "must accept propagated"},
		{"nullable_into_result", `fn read()->?i32{nil};fn wrong()->!i32{read()!;7}`, "must accept propagated"},
		{"explicit_union_missing_nil", `type Maybe=nil|Error|i32;fn read()->Maybe{nil};fn wrong()->Error|void{read()!;void}`, "must accept propagated"},
		{"bare_completion_return", `fn wrong()->!void{return}`, "return expects"},
		{"dynamic_completion", `fn install()->!void{p:=dyn.def_package("checked")!;p.def("fn value()->i32{7}")!;void}`, ""},
		{"dynamic_into_void", `fn main()->void{p:=dyn.def_package("checked")!;p.def("fn value()->i32{7}")!}`, "must accept propagated"},
		{"definition_into_void", `fn main()->void{p:=dyn.def_package("checked") or{e=>raise e};p.def("fn value()->i32{7}")!}`, "must accept propagated"},
		{"generic_result", `fn done<T>(x:T)->!T{x};fn keep<T>(x:T)->!T{done<T>(x)!}`, ""},
		{"generic_return_cannot_discard_error", `fn done<T>(x:T)->!T{x};fn wrong<T>(x:T)->T{done<T>(x)!}`, "must accept propagated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(diags) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				return
			}
			for _, d := range diags {
				if strings.Contains(d.Message, tc.want) {
					return
				}
			}
			t.Fatalf("missing %q: %v", tc.want, diags)
		})
	}
}
