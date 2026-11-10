package interpreter

import (
	"fmt"
	"strings"
	"testing"
)

func TestApplyFieldPriorityAndSnapshot(t *testing.T) {
	body := `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{callback:?Scale};methods Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn change(holder:Holder)->i64{print("argument");holder.callback=Scale{factor:100_i64};7_i64}
fn run(present:bool)->i64{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};holder.callback(change(holder))}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.applyfield.snapshot")!;p.def(%q)!;dynimport checked.applyfield.snapshot.{run};print(run(true));print(run(false))}`, body)
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			lines, err := runStdlibExecSource(t, source, mode)
			if err != nil || strings.Join(lines, "\n") != "argument\n14\nargument\n99" {
				t.Fatalf("got %v, %v", lines, err)
			}
		})
	}
}

func TestApplyFieldSelectsProtocolOverNamedMethod(t *testing.T) {
	source := `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}};methods Scale{fn apply(self:Self,x:i64)->i64{999_i64}}
struct Holder{callback:Scale};methods Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn main(){holder:=Holder{callback:Scale{factor:2_i64}};print(holder.callback(7_i64))}`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			lines, err := runStdlibExecSource(t, source, mode)
			if err != nil || strings.Join(lines, "\n") != "14" {
				t.Fatalf("got %v, %v", lines, err)
			}
		})
	}
}
