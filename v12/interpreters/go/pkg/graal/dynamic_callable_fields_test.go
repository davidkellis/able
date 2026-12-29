package graal

import (
	"fmt"
	"testing"
)

func TestDynamicCallableFields(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"optional", `struct Holder {callback:?(i64->i64)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool)->i64 {callback:?(i64->i64):=if present {fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"result", `struct Stop{};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder {callback:!(i64->i64)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool)->i64 {callback:!(i64->i64):=if present {fn(x:i64)->i64{x+1_i64}}else{Stop{}};holder:=Holder{callback};holder.callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"partial", `struct Holder {callback:?((i64,i64)->i64)}
fn event(n:i64)->i64 {print(n);n}
fn run(present:bool)->i64 {callback:?((i64,i64)->i64):=if present {fn(a:i64,b:i64)->i64{a+b}}else{nil};holder:=Holder{callback};selected:=holder.callback(event(3_i64));holder.callback=nil;selected(event(5_i64))}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "3\n5\n8\n3\ntrue\n"},
		{"generic", `struct Holder F {callback:F}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool)->i64 {callback:=if present {fn<T>(x:T)->T{x}}else{nil};holder:=Holder{callback};holder.callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n7\nargument\ntrue\n"},
		{"generic_partial", `struct Holder F {callback:F}
fn event(n:i64)->i64 {print(n);n}
fn run(present:bool)->i64 {callback:=if present {fn<T>(a:T,b:T)->T{a}}else{nil};holder:=Holder{callback};selected:=holder.callback(event(3_i64));holder.callback=nil;selected(event(5_i64))}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "3\n5\n3\n3\ntrue\n"},
		{"snapshot", `struct Holder {callback:?(i64->i64)}
fn change(holder:Holder)->i64 {print("argument");holder.callback=fn(x:i64)->i64{99_i64};7_i64}
fn run(present:bool)->i64 {callback:?(i64->i64):=if present {fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(change(holder))}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"receiver", `struct Holder {callback:?(i64->i64)}
fn receiver(holder:Holder)->Holder {print("receiver");holder}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool)->i64 {callback:?(i64->i64):=if present {fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};receiver(holder).callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "receiver\nargument\n8\nreceiver\nargument\ntrue\n"},
		{"receiver_error", `struct Holder {callback:?(i64->i64)}
fn event()->i64 {print("argument");7_i64}
fn run(index:i64)->i64 {holders:=[Holder{callback:fn(x:i64)->i64{x+1_i64}}];holders[index].callback(event())}`,
			`print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n8\ntrue\n"},
		{"argument_error", `struct Stop{};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder {callback:?(i64->i64)}
fn event()->i64 {print("argument");raise Stop{}}
fn run()->bool {holder:=Holder{callback:nil};do {holder.callback(event());false} rescue {case _:Stop=>true,case _:Error=>false}}`,
			`print(run())`, "argument\ntrue\n"},
		{"context", `struct Holder {callback:?((i64->i64)->i64)}
fn run(present:bool)->i64 {callback:?((i64->i64)->i64):=if present {fn(f:i64->i64)->i64{f(7_i64)}}else{nil};holder:=Holder{callback};holder.callback({x=>x+1_i64})}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "8\ntrue\n"},
		{"prefix", `struct Holder {callback:?(f64->f64)}
fn event()->f64 {print("argument");1.5}
fn run(present:bool)->f64 {callback:?(f64->f64):=if present {fn(x:f64)->f64{x+0.25}}else{nil};holder:=Holder{callback};100.0+holder.callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n101.75\nargument\ntrue\n"},
		{"nullable_argument", `struct Holder {callback:?((i64,?i64)->i64)}
fn run(present:bool)->i64 {callback:?((i64,?i64)->i64):=if present {fn(x:i64,y:?i64)->i64{x+(y or {1_i64})}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "8\ntrue\n"},
		{"void", `struct Holder {callback:?(i64->void)}
fn event()->i64 {print("argument");7_i64}
fn run(present:bool)->i64 {callback:?(i64->void):=if present {fn(x:i64)->void{print(x)}}else{nil};holder:=Holder{callback};holder.callback(event());3_i64}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n7\n3\nargument\ntrue\n"},
		{"apply", `interface Apply A R for Self {fn apply(self:Self,value:A)->R};struct Scale {factor:i64};impl Apply i64 i64 for Scale {fn apply(self:Self,value:i64)->i64{self.factor*value}}
struct Holder {callback:?Scale}
fn event()->i64 {print("argument");3_i64}
fn run(present:bool)->i64 {callback:?Scale:=if present {Scale{factor:4_i64}}else{nil};holder:=Holder{callback};holder.callback(event())}`,
			`print(run(true));print(do {run(false);false} rescue {case _:Error=>true})`, "argument\n12\nargument\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.fields.%s")!;p.def(%q)!;dynimport checked.fields.%s.{run};%s}`, test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "callable_field_"+test.name+".able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestStaticCallableFieldStillRequiresHandling(t *testing.T) {
	for _, typ := range []string{"?(i64->i64)", "!(i64->i64)"} {
		source := fmt.Sprintf(`struct Holder {callback:%s};fn main(){holder:=Holder{callback:fn(x:i64)->i64{x}};print(holder.callback(7_i64))}`, typ)
		if _, err := compileSource("static_callable_field.able", []byte(source)); err == nil {
			t.Fatalf("accepted unhandled field %s", typ)
		}
	}
}

func TestWrappedCallableFieldPrefersStoredCallable(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){p:=dyn.def_package("checked.fields.collision")!;
p.def("struct Holder {callback:?(i64->i64)};interface Act20 for Self{fn callback(self:Self,x:i64)->i64};impl Act20 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}};fn run(present:bool)->i64 {callback:?(i64->i64):=if present{fn(x:i64)->i64{x}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}")!
dynimport checked.fields.collision.{run};print(run(true));print(run(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "wrapped_field_collision.able", source)); got != "7\n99\n" {
		t.Fatalf("callable field priority %q", got)
	}
}
