package interpreter

import (
	"reflect"
	"strconv"
	"testing"
)

func TestDynamicImportedFunctionValues(t *testing.T) {
	for _, tc := range []struct {
		name, declaration, body string
		want                    []string
	}{
		{"native", `fn choose(n:i64)->i64{n+1_i64}`, `saved:=choose;print(saved(7_i64))`, []string{"8"}},
		{"generic", `fn choose<T>(n:T)->T{n}`, `saved:=choose;print(saved<i64>(7));print(saved(false))`, []string{"7", "false"}},
		{"overload", `fn choose(n:i64)->i64{n+1_i64};fn choose(n:bool)->bool{n}`, `saved:=choose;print(saved(7_i64));print(saved(false))`, []string{"8", "false"}},
		{"storage", `fn choose<T>(n:T)->T{n}`, `make:=fn(){choose};items:=[make()];saved:=items[0]or{e=>raise e};print(saved(7_i64));print(saved(false))`, []string{"7", "false"}},
		{"live_argument", `fn choose<T>(n:T)->T{n}`, `saved:=choose;print(saved(do{p.def("fn choose<T>(n:T)->i64{31_i64}")or{e=>raise e};7_i64}))`, []string{"31"}},
		{"spawn_snapshot", `fn choose(n:i64)->i64{n+1_i64}`, `saved:=choose;task:=spawn saved(do{p.def("fn choose(n:i64)->i64{107_i64}")or{e=>raise e};7_i64});print(task.value()or{e=>raise e});print(saved(7_i64))`, []string{"8", "107"}},
		{"absence", `fn choose<T>(n:T)->T{n}`, `saved:=choose;print(saved(void));print(saved(false)or{true});print(saved(nil)or{"missing"})`, []string{"void", "false", "missing"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
				t.Run(string(mode), func(t *testing.T) {
					name := "callables.reference." + tc.name
					source := `fn main()->void{p:=dyn.def_package("` + name + `")or{e=>raise e};p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e};dynimport ` + name + `.{choose};` + tc.body + `}`
					got, err := runStdlibExecSource(t, source, mode)
					if err != nil || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %q, %v; want %q", got, err, tc.want)
					}
				})
			}
		})
	}
}
