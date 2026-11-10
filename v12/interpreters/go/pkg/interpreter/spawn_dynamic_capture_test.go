package interpreter

import (
	"reflect"
	"testing"
)

func TestSpawnDynamicCalleeIsCapturedBeforeArguments(t *testing.T) {
	for _, tc := range []struct {
		name, imports, definition, call string
		want                            []string
	}{
		{"selective", `dynimport tasks.capture.selective.{work}`, `fn work(n:i64)->i64{n+1_i64}`, `work(change())`, []string{"8", "argument"}},
		{"namespace", `dynimport tasks.capture.namespace::worker`, `fn work(n:i64)->i64{n+1_i64}`, `worker.work(change())`, []string{"8", "argument"}},
		{"generic", `dynimport tasks.capture.generic.{work}`, `fn work<T>(n:T)->T{n}`, `work<i64>(change())`, []string{"7", "argument"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
				t.Run(string(mode), func(t *testing.T) {
					source := `fn main()->void{
 p:=dyn.def_package("tasks.capture.` + tc.name + `")or{e=>raise e}
 p.def("` + tc.definition + `")or{e=>raise e}
 ` + tc.imports + `
 trace:=""
 change:=fn()->i64{trace=trace+"argument";p.def("fn work(n:i64)->i64{107_i64}")or{e=>raise e};7_i64}
 task:=spawn ` + tc.call + `
 print(task.value()or{e=>raise e});print(trace)
}`
					got, err := runStdlibExecSource(t, source, mode)
					if err != nil || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %q, %v; want %q", got, err, tc.want)
					}
				})
			}
		})
	}
}
