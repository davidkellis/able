package interpreter

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDynamicMethodFunctionExports(t *testing.T) {
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			source := `fn main()->void {
 p:=dyn.def_package("method.exports.reference")or{e=>raise e}
 p.def("struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->T{v}};fn make()->Box{Box{base:11_i64}}")or{e=>raise e}
 dynimport method.exports.reference.{make,echo}
 box:=make();print(echo<i64>(box,7));print(box.echo<i64>(7))
 task:=spawn box.echo<i64>(7);print(task.value()or{e=>raise e})
 saved:=box.echo;print(saved<i64>(8))
 task2:=spawn saved<i64>(9);print(task2.value()or{e=>raise e})
 safe:=box?.echo;print(safe<i64>(10))
 again:=box.echo(box);print(again.base)
 callback:=box.echo(fn(v:i64)->i64{v+1_i64});print(callback(7_i64))
 }`
			got, err := runStdlibExecSource(t, source, mode)
			if err != nil || !reflect.DeepEqual(got, []string{"7", "7", "7", "8", "9", "10", "11", "8"}) {
				t.Fatalf("method exports: %q, %v", got, err)
			}
		})
	}
}

func TestDynamicMethodScopeAndCapture(t *testing.T) {
	const declaration = `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->T{v}};fn make()->Box{Box{base:11_i64}}`
	const replacement = `methods Box{fn echo<T>(self:Self,v:T)->i64{107_i64}}`
	cases := []struct {
		name, declaration, imports, body string
		want                             []string
	}{
		{"static_generic", `struct Box{base:i64};fn echo<T>(box:Box,v:T)->T{v};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;print(saved<i64>(7));p.def("methods Box{fn echo()->i64{99_i64}}")or{e=>raise e};print(saved<i64>(8));print(box.echo<i64>(9))`, []string{"7", "8", "9"}},
		{"static_native", `struct Box{base:i64};fn echo(box:Box,v:i64)->i64{v};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;print(saved(7_i64));p.def("methods Box{fn echo()->i64{99_i64}}")or{e=>raise e};print(saved(8_i64));print(box.echo(9_i64))`, []string{"7", "8", "9"}},
		{"live", declaration, "make,echo", `saved:=box.echo;print(saved<i64>(7));p.def(` + strconv.Quote(replacement) + `)or{e=>raise e};print(saved<i64>(7));print(box.echo<i64>(7))`, []string{"7", "107", "107"}},
		{"snapshot", declaration, "make,echo", `task:=spawn box.echo<i64>(do{p.def(` + strconv.Quote(replacement) + `)or{e=>raise e};7});print(task.value()or{e=>raise e});print(box.echo<i64>(7))`, []string{"7", "107"}},
		{"bound_snapshot", declaration, "make,echo", `saved:=box.echo;task:=spawn saved<i64>(do{p.def(` + strconv.Quote(replacement) + `)or{e=>raise e};7});print(task.value()or{e=>raise e});print(saved<i64>(7))`, []string{"7", "107"}},
		{"field", `struct Box F{echo:F};methods Box F{fn echo<T>(self:Self,v:T)->String{"method"}};fn alternative(v:i64)->String{"field"};fn make(){Box{echo:alternative}}`, "make,echo", `print(box.echo(7_i64));saved:=box.echo;print(saved(7_i64));task:=spawn box.echo(7_i64);print(task.value()or{e=>raise e})`, []string{"field", "field", "field"}},
		{"mixed", `struct Box{base:i64};methods Box{fn echo(self:Self,v:i64)->String{"method"}};fn echo<T>(box:Box,v:T)->String{"free"};fn make()->Box{Box{base:11_i64}}`, "make,echo", `print(box.echo(7_i64));print(box.echo("text"));saved:=box.echo;print(saved(7_i64));print(saved("text"))`, []string{"method", "free", "method", "free"}},
	}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, tc := range cases {
			t.Run(string(mode)+"/"+tc.name, func(t *testing.T) {
				source := `fn main()->void{p:=dyn.def_package("method.scope.reference")or{e=>raise e};p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e};dynimport method.scope.reference.{` + tc.imports + `};box:=make();` + tc.body + `}`
				got, err := runStdlibExecSource(t, source, mode)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("scope/capture: %q, %v; want %q", got, err, tc.want)
				}
			})
		}
	}
}

func TestDynamicMethodScopeDiagnostics(t *testing.T) {
	cases := []struct{ name, declaration, imports, diagnostic string }{
		{"unimported", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->T{v}};fn make()->Box{Box{base:11_i64}}`, "make", "No field or method"},
	}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, tc := range cases {
			t.Run(string(mode)+"/"+tc.name, func(t *testing.T) {
				source := `fn main()->void{p:=dyn.def_package("method.scope.negative")or{e=>raise e};p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e};dynimport method.scope.negative.{` + tc.imports + `};box:=make();print(box.echo<i64>(7))}`
				got, err := runStdlibExecSource(t, source, mode)
				if err == nil || !strings.Contains(err.Error(), tc.diagnostic) || len(got) != 0 {
					t.Fatalf("scope diagnostic: %q, %v", got, err)
				}
			})
		}
	}
}
