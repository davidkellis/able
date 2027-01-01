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
		{"false", `fn flag()->?bool{x:?bool:=false;x!}`, ""},
		{"no_failure", `fn flag()->bool{false!}`, "'!' requires an Option or Result value, got bool"},
		{"void_completion", `fn show()->void{print("x")!}`, "requires an Option or Result value, got void"},
		{"void_function", `fn done()->!void{void};fn wrong()->void{done()!}`, "must accept propagated"},
		{"void_main", `fn done()->!void{void};fn main()->void{done()!}`, "must accept propagated"},
		{"alias_void", `type Unit=void;fn done()->!void{void};fn wrong()->Unit{done()!}`, "must accept propagated"},
		{"missing_nil", `fn read()->!nil{nil};fn wrong()->!void{read()!;void}`, "must accept propagated"},
		{"nullable_into_result", `fn read()->?i32{nil};fn wrong()->!i32{read()!;7}`, "must accept propagated"},
		{"explicit_union_missing_nil", `type Maybe=nil|Error|i32;fn read()->Maybe{nil};fn wrong()->Error|void{read()!;void}`, "must accept propagated"},
		{"bare_completion_return", `fn done()->!void{return}`, ""},
		{"bare_return_without_value", `fn wrong()->!i32{return}`, "return expects"},
		{"dynamic_completion", `fn install()->!void{p:=dyn.def_package("checked")!;p.def("fn value()->i32{7}")!;void}`, ""},
		{"dynamic_into_void", `fn main()->void{p:=dyn.def_package("checked")!;p.def("fn value()->i32{7}")!}`, "must accept propagated"},
		{"definition_into_void", `fn main()->void{p:=dyn.def_package("checked") or{e=>raise e};p.def("fn value()->i32{7}")!}`, "must accept propagated"},
		{"generic_result", `fn done<T>(x:T)->!T{x};fn keep<T>(x:T)->!T{done<T>(x)!}`, ""},
		{"generic_return_cannot_discard_error", `fn done<T>(x:T)->!T{x};fn wrong<T>(x:T)->T{done<T>(x)!}`, "must accept propagated"},
		{"package_level", `fn read()->?i32{nil};x:=read()!`, "at package level"},
		{"package_level_no_failure", `print("x")!`, "at package level"},
		{"package_level_lambda", `fn read()->?i32{nil};f:=fn(){read()!}`, ""},
		{"omitted_main_nil", `fn read()->?i32{nil};fn main(){read()!;void}`, "must accept propagated"},
		{"omitted_main_error", `fn done()->!void{void};fn main(){done()!}`, "must accept propagated"},
		{"omitted_main_handled", `fn read()->?i32{nil};fn main(){x:=read() or {0};print(x)}`, ""},
		{"inferred_local_option", `fn read()->?String{nil};fn take(s:?String)->?String{s};fn main()->void{fn w(){x:=read()!;x};take(w())}`, ""},
		{"inferred_local_option_not_success", `fn read()->?String{nil};fn take(s:String)->String{s};fn main()->void{fn w(){x:=read()!;x};take(w())}`, "String"},
		{"inferred_lambda_result", `fn done()->!i32{1};fn main()->void{f:=fn(){done()! + 1};y:!i32=f()}`, ""},
		{"inferred_lambda_not_success", `fn take(n:i32)->i32{n};fn done()->!i32{1};fn main()->void{f:=fn(){done()! + 1};take(f())}`, "i32"},
		{"inferred_lambda_return_values", `fn main()->void{f:=fn(n:i32){if n>0 {return "pos"};n};y:String|i32=f(1)}`, ""},
		{"expected_lambda_return", `fn apply(f:(i32)->?i32)->?i32{f(1)};fn read()->?i32{nil};fn main()->void{apply(fn(n:i32){read()! + n})}`, ""},
		{"expected_lambda_rejects", `fn apply(f:(i32)->i32)->i32{f(1)};fn read()->?i32{nil};fn main()->void{apply(fn(n:i32){read()! + n})}`, "must accept propagated"},
		{"nested_lambda_owns_failure", `fn read()->?i32{nil};fn outer()->i32{f:=fn(){read()!};7}`, ""},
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
