package graal

import (
	"fmt"
	"testing"
)

func TestSafeCallableFields(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, want string }{
		{"optional", `struct Holder {callback:?(i64->i64)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool,ready:bool)->i64 {callback:?(i64->i64):=if ready{fn(x:i64)->i64{x+1_i64}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback(event());result or {0_i64}}`, "argument\n8\n0\nargument\ntrue\n"},
		{"result", `struct Stop{};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder {callback:!(i64->i64)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool,ready:bool)->i64 {callback:!(i64->i64):=if ready{fn(x:i64)->i64{x+1_i64}}else{Stop{}};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback(event());result or {0_i64}}`, "argument\n8\n0\nargument\ntrue\n"},
		{"partial", `struct Holder {callback:?((i64,i64)->i64)}
fn event(n:i64)->i64 {print(n);n}
fn run(present:bool,ready:bool)->i64 {callback:?((i64,i64)->i64):=if ready{fn(a:i64,b:i64)->i64{a+b}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};candidate:=holder?.callback(event(3_i64));selected:=candidate or {fn(x:i64)->i64{0_i64}};value.callback=nil;selected(event(5_i64))}`, "3\n5\n8\n5\n0\n3\ntrue\n"},
		{"generic", `struct Holder F {callback:F}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool,ready:bool)->i64 {callback:=if ready{fn<T>(x:T)->T{x}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback(event());result or {0_i64}}`, "argument\n7\n0\nargument\ntrue\n"},
		{"context", `struct Holder {callback:?((i64->i64)->i64)}
fn run(present:bool,ready:bool)->i64 {callback:?((i64->i64)->i64):=if ready{fn(f:i64->i64)->i64{f(7_i64)}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback({x=>x+1_i64});result or {0_i64}}`, "8\n0\ntrue\n"},
		{"snapshot", `struct Holder {callback:?(i64->i64)}
fn event(holder:Holder)->i64 {print("argument");holder.callback=fn(x:i64)->i64{99_i64};7_i64}
fn receiver(holder:?Holder)->?Holder {print("receiver");holder}
fn run(present:bool,ready:bool)->i64 {callback:?(i64->i64):=if ready{fn(x:i64)->i64{x+1_i64}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=receiver(holder)?.callback(event(value));result or {0_i64}}`, "receiver\nargument\n8\nreceiver\n0\nreceiver\nargument\ntrue\n"},
		{"prefix", `struct Holder {callback:?(f64->f64)}
fn event()->f64 {print("argument");1.5}
fn run(present:bool,ready:bool)->f64 {callback:?(f64->f64):=if ready{fn(x:f64)->f64{x+0.25}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};100.0+do{result:=holder?.callback(event());result or {0.0}}}`, "argument\n101.75\n100.0\nargument\ntrue\n"},
		{"void", `struct Holder {callback:?(i64->void)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool,ready:bool)->i64 {callback:?(i64->void):=if ready{fn(x:i64)->void{print(x)}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback(event());if result==nil{0_i64}else{1_i64}}`, "argument\n7\n1\n0\nargument\ntrue\n"},
		{"result_return", `struct Stop{};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder {callback:bool->!i64}
fn run(present:bool,ready:bool)->i64 {value:=Holder{callback:fn(flag:bool)->!i64{if flag{7_i64}else{Stop{}}}};holder:=if present{value}else{nil};holder?.callback(ready) match {case nil=>0_i64,case value:i64=>value,case _:Stop=>{print("error");11_i64}}}`, "7\n0\nerror\nfalse\n"},
		{"apply", `interface Apply A R for Self {fn apply(self:Self,value:A)->R};struct Scale {factor:i64};impl Apply i64 i64 for Scale {fn apply(self:Self,value:i64)->i64{self.factor*value}}
struct Holder {callback:?Scale}
fn event()->i64 {print("argument");3_i64}
fn run(present:bool,ready:bool)->i64 {callback:?Scale:=if ready{Scale{factor:4_i64}}else{nil};value:=Holder{callback};holder:=if present{value}else{nil};result:=holder?.callback(event());result or {0_i64}}`, "argument\n12\n0\nargument\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.safe_fields.%s")!;p.def(%q)!;dynimport checked.safe_fields.%s.{run};print(run(true,true));print(run(false,true));print(do{run(true,false);false}rescue{case _:Error=>true})}`, test.name, test.body, test.name)
			if got := runJar(t, graalJava(t), compileJar(t, "safe_field_"+test.name+".able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestSafeCallableFieldPreservesArgumentError(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){p:=dyn.def_package("checked.safe_fields.argument_error")!;
p.def("struct Stop{};impl Error for Stop {fn message(self:Self)->String{\"stop\"};fn cause(self:Self)->?Error{nil}};struct Holder {callback:?(i64->i64)};fn event()->i64 {print(\"argument\");raise Stop{}};fn run(present:bool)->i64 {value:=Holder{callback:nil};holder:=if present{value}else{nil};do {result:=holder?.callback(event());result or {0_i64}} rescue {case _:Stop=>7_i64,case _:Error=>8_i64}}")!
dynimport checked.safe_fields.argument_error.{run};print(run(true));print(run(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "safe_field_argument_error.able", source)); got != "argument\n7\n0\n" {
		t.Fatalf("got %q", got)
	}
}

func TestStaticSafeCallableFields(t *testing.T) {
	source := `struct Holder {callback:i64->i64};fn run(present:bool)->i64 {value:=Holder{callback:fn(x:i64)->i64{x+1_i64}};holder:=if present{value}else{nil};holder?.callback(7_i64) or {0_i64}};fn main(){print(run(true));print(run(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "static_safe_field.able", source)); got != "8\n0\n" {
		t.Fatalf("got %q", got)
	}
	if _, err := compileSource("static_safe_wrapped_field.able", []byte(`struct Holder {callback:?(i64->i64)};fn main(){value:=Holder{callback:fn(x:i64)->i64{x}};holder:?Holder:=value;print(holder?.callback(7_i64))}`)); err == nil {
		t.Fatal("accepted unhandled static optional callable field")
	}
}
