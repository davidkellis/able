package interpreter

import (
	"fmt"
	"strings"
	"testing"
)

func TestCallableFieldFallbackCapturesBeforeArguments(t *testing.T) {
	body := `struct Holder{callback:?(i64->i64)};methods Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn change(holder:Holder)->i64{print("argument");holder.callback=fn(x:i64)->i64{100_i64};7_i64}
fn run(present:bool)->i64{callback:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(change(holder))}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.fallback.capture")!;p.def(%q)!;dynimport checked.fallback.capture.{run};print(run(true));print(run(false))}`, body)
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			lines, err := runStdlibExecSource(t, source, mode)
			if err != nil || strings.Join(lines, "\n") != "argument\n8\nargument\n99" {
				t.Fatalf("got %v, %v", lines, err)
			}
		})
	}
}

func TestCallableFieldLexicalFallbackAndSafeReceiver(t *testing.T) {
	body := `struct Holder{value:i64,callback:?(i64->i64)}
fn event()->i64{print("argument");7_i64}
fn run(receiverPresent:bool,present:bool)->i64{offset:=20_i64;fn callback(self:Holder,x:i64)->i64{self.value+x+offset};value:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};record:=Holder{value:10_i64,callback:value};holder:?Holder:=if receiverPresent{record}else{nil};holder?.callback(event()) or {-1_i64}}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.fallback.lexical")!;p.def(%q)!;dynimport checked.fallback.lexical.{run};print(run(true,true));print(run(true,false));print(run(false,false))}`, body)
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			lines, err := runStdlibExecSource(t, source, mode)
			if err != nil || strings.Join(lines, "\n") != "argument\n8\nargument\n37\n-1" {
				t.Fatalf("got %v, %v", lines, err)
			}
		})
	}
}
