package interpreter

import (
	"reflect"
	"strconv"
	"testing"
)

func TestGenericImportedMemberSpawn(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"direct", `task:=spawn box.run<i64>(7);print(task.value()or{e=>raise e})`, []string{"7"}},
		{"safe", `task:=spawn box?.run<i64>(7);print(task.value()or{e=>raise e})`, []string{"7"}},
		{"nil", `empty:=make(false);task:=spawn empty?.run<i64>(do{print("wrong");7});print(task.value()or{"skipped"})`, []string{"skipped"}},
		{"snapshot", `task:=spawn box.run<i64>(do{p.def("fn identity<T>(n:T)->i64{107_i64}")or{e=>raise e};7});print(task.value()or{e=>raise e});print(box.run<i64>(7))`, []string{"7", "107"}},
		{"field_snapshot", `task:=spawn box.run<i64>(do{box.run=fn(n:i64)->i64{107_i64};7});print(task.value()or{e=>raise e});print(box.run(7_i64))`, []string{"7", "107"}},
		{"wide_block", `task:=spawn box.run<u128>(do{print("prefix");340282366920938463463374607431768211455});print(task.value()or{e=>raise e})`, []string{"prefix", "340282366920938463463374607431768211455"}},
		{"safe_wide_block", `task:=spawn box?.run<u128>(do{print("prefix");340282366920938463463374607431768211455});print(task.value()or{e=>raise e})`, []string{"prefix", "340282366920938463463374607431768211455"}},
		{"nested_wide", `task:=spawn box.run<u128>(do{print("outer");do{print("inner");340282366920938463463374607431768211455}});print(task.value()or{e=>raise e})`, []string{"outer", "inner", "340282366920938463463374607431768211455"}},
		{"negative_wide", `task:=spawn box.run<i128>(do{print("negative");-170141183460469231731687303715884105728});print(task.value()or{e=>raise e})`, []string{"negative", "-170141183460469231731687303715884105728"}},
		{"overflow_order", `p.def("fn identity<T>(n:T,later:i64)->T{print(\"wrong body\");n}")or{e=>raise e};do{task:=spawn box.run<u8>(do{print("first");256},do{print("second");7_i64});print("wrong task")}rescue{case _:Error=>print("caller")}`, []string{"first", "second", "caller"}},
		{"unconstrained_overflow", `p.def("fn identity(n:Value)->Value{print(\"wrong body\");n}")or{e=>raise e};do{task:=spawn box.run(do{print("prefix");340282366920938463463374607431768211455});print("wrong task")}rescue{case _:Error=>print("caller")}`, []string{"prefix", "caller"}},
		{"early_return", `fn early()->i64{task:=spawn box.run<i64>(do{print("prefix");return 11_i64;7});print("wrong");0_i64};print(early())`, []string{"prefix", "11"}},
		{"partial", `p.def("fn identity(n:i64,later:i64)->i64{n+later}")or{e=>raise e};task:=spawn box.run(7);saved:=task.value()or{e=>raise e};print(saved(5_i64))`, []string{"12"}},
		{"false", `task:=spawn box?.run<bool>(false);print(task.value()or{true})`, []string{"false"}},
		{"void", `task:=spawn box.run<void>(void);task.value()or{raise "wrong"};print("after")`, []string{"after"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
				t.Run(string(mode), func(t *testing.T) {
					namespace := "members.reference." + tc.name
					producer := namespace + ".producer"
					holder := namespace + ".holder"
					declaration := `dynimport ` + producer + `.{identity};struct Box F{run:F};fn make(present:bool){if present{Box{run:identity}}else{nil}}`
					source := `fn main()->void{p:=dyn.def_package("` + producer + `")or{e=>raise e};p.def("fn identity<T>(n:T)->T{n}")or{e=>raise e};q:=dyn.def_package("` + holder + `")or{e=>raise e};q.def(` + strconv.Quote(declaration) + `)or{e=>raise e};dynimport ` + holder + `.{make};box:=make(true);` + tc.body + `}`
					got, err := runStdlibExecSource(t, source, mode)
					if err != nil || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %q, %v; want %q", got, err, tc.want)
					}
				})
			}
		})
	}
}
