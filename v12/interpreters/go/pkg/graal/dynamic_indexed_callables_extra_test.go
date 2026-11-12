package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestDynamicIndexedCallableContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"callback", `fn run(n:i64)->i64 {values:=[fn(callback:i64->i64)->i64 {callback(7_i64)}];values[n]({x=>x+1_i64})}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "8\ntrue\n"},
		{"nullable", `fn event()->i64 {print("argument");7_i64};fn run(n:i64)->i64 {values:=[fn(a:i64,b:?i64)->i64{a+(b or {1_i64})}];values[n](event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"void_result", `fn event()->i64 {print("argument");7_i64};fn run(n:i64)->i64 {values:=[fn(x:i64)->void{print(x)}];values[n](event());3_i64}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n7\n3\nargument\ntrue\n"},
	} {
		for _, reader := range []string{"index", "get"} {
			name, body := reader+"_"+test.name, test.body
			if reader == "get" {
				body = "import able.collections.array.*\n" + strings.ReplaceAll(body, "values[n]", "values.get(n)")
			}
			t.Run(name, func(t *testing.T) {
				source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.contexts.%s")!;p.def(%q)!;dynimport checked.contexts.%s.{run};%s}`, name, body, name, test.main)
				if got := runJar(t, graalJava(t), compileJar(t, "checked_context_"+test.name+".able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestGenericClosureUnionPayloads(t *testing.T) {
	source := `fn choose<A>(value:A,present:bool)->A|nil {if present {value}else {nil}}
fn main(){
 callback:=choose(fn<T>(value:T)->T{value},true) or {raise "absent"}
 print(callback(7_i64));print(callback("ok"))
 print(choose(fn<T>(value:T)->T{value},false)==nil)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_closure_union_payloads.able", source)); got != "7\nok\ntrue\n" {
		t.Fatalf("generic closure union payloads %q", got)
	}
}
