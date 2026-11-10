package interpreter

import (
	"reflect"
	"strconv"
	"testing"
)

func TestDynamicOverloadDefinitionsShareOneBinding(t *testing.T) {
	for _, tc := range []struct {
		name, definition, body string
		want                   []string
	}{
		{"scalar", `fn choose(n:i64)->i64{n+1_i64};fn choose(n:bool)->bool{n}`, `print(choose(7_i64));print(choose(false))`, []string{"8", "false"}},
		{"private_first", `private fn choose(n:Array i64)->String{"private"};fn choose(n:?Array i64)->String{"public"};fn choose(n:bool)->String{"bool"}`, `print(choose([7_i64]));print(choose(false))`, []string{"public", "bool"}},
		{"private_last", `fn choose(n:?Array i64)->String{"public"};fn choose(n:bool)->String{"bool"};private fn choose(n:Array i64)->String{"private"}`, `print(choose([7_i64]));print(choose(false))`, []string{"public", "bool"}},
		{"replacement", `fn choose(n:i64)->i64{n+1_i64};fn choose(n:bool)->bool{n}`, `print(choose(7_i64));p.def("fn choose(n:i64)->i64{19_i64}")or{e=>raise e};print(choose(7_i64))`, []string{"8", "19"}},
		{"nested", `fn choose(n:i64)->i64{n+1_i64};fn choose(n:bool)->bool{n};other:=dyn.def_package("overloads.reference.nested.inner")or{e=>raise e};other.def("fn helper()->void{}")or{e=>raise e};fn choose(n:Array i64)->Array i64{n}`, `print(choose(7_i64));print(choose(false));values:Array i64:=choose([13_i64]);print(values[0]or{e=>raise e})`, []string{"8", "false", "13"}},
		{"lambda_binding", `fn choose(n:i64)->i64{n+1_i64};choose=fn(n:i64)->i64{19_i64}`, `print(choose(7_i64))`, []string{"19"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
				t.Run(string(mode), func(t *testing.T) {
					name := "overloads.reference." + tc.name
					source := `fn main()->void{p:=dyn.def_package("` + name + `")or{e=>raise e};p.def(` + strconv.Quote(tc.definition) + `)or{e=>raise e};dynimport ` + name + `.{choose};` + tc.body + `}`
					got, err := runStdlibExecSource(t, source, mode)
					if err != nil || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %q, %v; want %q", got, err, tc.want)
					}
				})
			}
		})
	}
}
