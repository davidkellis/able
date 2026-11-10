package interpreter

import (
	"reflect"
	"strconv"
	"testing"
)

func TestDynamicArrayNativeMemberContracts(t *testing.T) {
	cases := []struct {
		name, head, declaration, body string
		want                          []string
	}{
		{"bound", "", `fn make()->Array i64{[7_i64]}`, `count:=a.size;append:=a.push;take:=a.pop;print(count());append(8);print(count());print(take()or{e=>raise e})`, []string{"1", "2", "8"}},
		{"aliases", "", `fn make()->Array i64{[7_i64]}`, `same:=a;copy:=a.clone_shallow();a.push(8);print(same.size());print(copy.size());copy[0]=9_i64;print(a[0]or{e=>raise e});print(copy[0]or{e=>raise e})`, []string{"2", "1", "7", "9"}},
		{"completion", "", `fn make()->Array ?bool{[]}`, `a.push(nil)or{raise "wrong"};print("after");a.push(false);print(a.pop()or{true});print(a.pop()or{"nil"});print(a.size())`, []string{"after", "false", "nil", "0"}},
		{"handles", "", `fn make()->Array(Future i64){[]}`, `inner:=spawn do{7_i64};a.push(inner);saved:Future i64:=a.pop()or{e=>raise e};print(saved.value()or{e=>raise e});print(saved.status()match{case Resolved=>true,case _=>false})`, []string{"7", "true"}},
		{"spawn", "", `fn make()->Array i64{[7_i64]}`, `task:=spawn a.push(do{print("argument");8});task.value()or{e=>raise e};print(a.size());take:=a.pop;result:=spawn take();print(result.value()or{e=>raise e})`, []string{"argument", "2", "8"}},
		{"scoped", `fn size(a:Array i64)->i64{99_i64}`, `fn make()->Array i64{[7_i64]}`, `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, []string{"99", "99", "99"}},
	}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, tc := range cases {
			t.Run(string(mode)+"/"+tc.name, func(t *testing.T) {
				source := tc.head + `
fn main()->void{
 p:=dyn.def_package("array.member.reference")or{e=>raise e}
 p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e}
 dynimport array.member.reference.{make}
 a:=make()
 ` + tc.body + `
}`
				got, err := runStdlibExecSource(t, source, mode)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("output %q, error %v; want %q", got, err, tc.want)
				}
			})
		}
	}
}
