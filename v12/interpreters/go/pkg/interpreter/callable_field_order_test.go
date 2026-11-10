package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/parser"
	"able/interpreter-go/pkg/runtime"
)

func TestCallableFieldsKeepEvaluationOrderAndArity(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         int64
	}{
		{"snapshot", `struct Holder {callback:?(i32->i32)}
fn change(holder:Holder)->i32 {holder.callback=fn(x:i32)->i32{99};7}
holder:=Holder{callback:fn(x:i32)->i32{x+1}}
first:=holder.callback(change(holder))
first*100+holder.callback(0)`, 899},
		{"unknown_receiver_partial", `struct Holder {callback:(i32,i32)->i32}
fn select(holder) {holder.callback(3)}
holder:=Holder{callback:fn(a:i32,b:i32)->i32{a+b}}
partial:=select(holder)
partial(5)`, 8},
		{"nil_snapshot", `struct Holder {callback:?(i32->i32)}
seen:=0
fn change(holder:Holder)->i32 {seen=seen+1;holder.callback=fn(x:i32)->i32{99};7}
holder:=Holder{callback:nil}
failed:=do {holder.callback(change(holder));0} rescue {case _:Error=>1}
failed*10+seen`, 11},
		{"safe_receiver", `struct Holder {callback:?(i32->i32)}
seen:=0
fn change(holder:Holder)->i32 {seen=seen+1;holder.callback=fn(x:i32)->i32{99};7}
fn select(holder) {holder?.callback(change(holder))}
holder:=Holder{callback:fn(x:i32)->i32{x+1}}
first:=select(holder) or {0}
select(nil)
first*100+seen*10+holder.callback(0)`, 909},
	} {
		t.Run(test.name, func(t *testing.T) {
			moduleParser, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer moduleParser.Close()
			module, err := moduleParser.ParseModule([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			for mode, interp := range map[string]*Interpreter{"treewalker": New(), "bytecode": NewBytecode()} {
				value, _, err := interp.EvaluateModule(module)
				if err != nil {
					t.Fatalf("%s: %v", mode, err)
				}
				integer, ok := value.(runtime.IntegerValue)
				if !ok || integer.BigInt().Int64() != test.want {
					t.Fatalf("%s returned %#v, want %d", mode, value, test.want)
				}
			}
		})
	}
}
