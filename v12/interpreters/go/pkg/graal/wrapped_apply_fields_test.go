package graal

import (
	"fmt"
	"testing"
)

func TestWrappedApplyFieldPriority(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"optional", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{callback:?Scale};interface Act37 for Self{fn callback(self:Self,x:i64)->i64};impl Act37 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n99\n"},
		{"result", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:!Scale};interface Act38 for Self{fn callback(self:Self,x:i64)->i64};impl Act38 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:!Scale:=if present{Scale{factor:2_i64}}else{Stop{}};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n99\n"},
		{"snapshot", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{callback:?Scale};interface Act39 for Self{fn callback(self:Self,x:i64)->i64};impl Act39 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn receiver(holder:Holder)->Holder{print("receiver");holder};fn change(holder:Holder)->i64{print("argument");holder.callback=Scale{factor:100_i64};7_i64}
fn run(present:bool)->i64{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};receiver(holder).callback(change(holder))}`,
			`print(run(true));print(run(false))`, "receiver\nargument\n14\nreceiver\nargument\n99\n"},
		{"partial", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{value:i64,callback:?Scale};interface Act40 for Self{fn callback(self:Self,x:i64)->i64};impl Act40 for Holder{fn callback(self:Self,x:i64)->i64{self.value+x}}
fn run(present:bool)->i64{value:=Scale{factor:2_i64};callback:?Scale:=if present{value}else{nil};holder:=Holder{value:20_i64,callback};selected:=holder.callback();holder.callback=nil;holder.value=40_i64;value.factor=3_i64;selected(7_i64)}`,
			`print(run(true));print(run(false))`, "21\n47\n"},
		{"safe", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{callback:?Scale};interface Act41 for Self{fn callback(self:Self,x:i64)->i64};impl Act41 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}};fn event()->i64{print("argument");7_i64}
fn run(receiverPresent:bool,present:bool)->i64{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};value:=Holder{callback};holder:?Holder:=if receiverPresent{value}else{nil};holder?.callback(event()) or {-1_i64}}`,
			`print(run(true,true));print(run(true,false));print(run(false,false))`, "argument\n14\nargument\n99\n-1\n"},
		{"prefix", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:f64};impl Apply f64 f64 for Scale{fn apply(self:Self,x:f64)->f64{self.factor*x}}
struct Holder{callback:?Scale};interface Act42 for Self{fn callback(self:Self,x:f64)->f64};impl Act42 for Holder{fn callback(self:Self,x:f64)->f64{99.0}}
fn run(present:bool)->f64{callback:?Scale:=if present{Scale{factor:2.0}}else{nil};holder:=Holder{callback};100.0+holder.callback(1.5)}`,
			`print(run(true));print(run(false))`, "103.0\n199.0\n"},
		{"void", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Printer{};impl Apply i64 void for Printer{fn apply(self:Self,x:i64)->void{print("field");print(x)}}
struct Holder{callback:?Printer};interface Act43 for Self{fn callback(self:Self,x:i64)->void};impl Act43 for Holder{fn callback(self:Self,x:i64)->void{print("method");print(x)}}
fn run(present:bool)->bool{callback:?Printer:=if present{Printer{}}else{nil};holder:=Holder{callback};holder.callback(7_i64)==void}`,
			`print(run(true));print(run(false))`, "field\n7\ntrue\nmethod\n7\ntrue\n"},
		{"lexical", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{value:i64,callback:?Scale}
fn run(present:bool)->i64{offset:=20_i64;fn callback(self:Holder,x:i64)->i64{self.value+x+offset};value:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{value:10_i64,callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n37\n"},
		{"inherent_first", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}};methods Scale{fn apply(self:Self,x:i64)->i64{999_i64}}
struct Holder{callback:?Scale};interface Act44 for Self{fn callback(self:Self,x:i64)->i64};impl Act44 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "999\n99\n"},
		{"callable_error", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct CallableError{factor:i64};impl Apply i64 i64 for CallableError{fn apply(self:Self,x:i64)->i64{self.factor*x}};impl Error for CallableError{fn message(self:Self)->String{"callable"};fn cause(self:Self)->?Error{nil}}
struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:!CallableError};interface Act45 for Self{fn callback(self:Self,x:i64)->i64};impl Act45 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:!CallableError:=if present{CallableError{factor:2_i64}}else{Stop{}};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n99\n"},
		{"nested", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:?!Scale};interface Act46 for Self{fn callback(self:Self,x:i64)->i64};impl Act46 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(tag:i64)->i64{callback:?!Scale:=if tag==0_i64{nil}else{if tag==1_i64{Stop{}}else{Scale{factor:2_i64}}};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(0_i64));print(run(1_i64));print(run(2_i64))`, "99\n99\n14\n"},
		{"view", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}}
struct Holder{callback:?(Apply i64 i64)};interface Act47 for Self{fn callback(self:Self,x:i64)->i64};impl Act47 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:?(Apply i64 i64):=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n99\n"},
		{"generic_owner", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Value T{value:T};impl<T> Apply T T for Value T{fn apply(self:Self,x:T)->T{self.value}}
struct Holder T{callback:?(Value T)};interface Act48 T for Self{fn callback(self:Self,x:T)->T};impl Act48 T for Holder T{fn callback(self:Self,x:T)->T{x}}
fn run(present:bool)->i64{callback:?(Value i64):=if present{Value{value:14_i64}}else{nil};holder:Holder i64:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "14\n7\n"},
		{"returned_error", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Fallible{};struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};impl Apply bool !i64 for Fallible{fn apply(self:Self,ok:bool)->!i64{if ok{7_i64}else{Stop{}}}}
struct Holder{callback:?Fallible};interface Act49 for Self{fn callback(self:Self,ok:bool)->!i64};impl Act49 for Holder{fn callback(self:Self,ok:bool)->!i64{99_i64}}
fn run(present:bool,ok:bool)->i64{callback:?Fallible:=if present{Fallible{}}else{nil};holder:=Holder{callback};holder.callback(ok) or {-1_i64}}`,
			`print(run(true,true));print(run(true,false));print(run(false,true));print(run(false,false))`, "7\n-1\n99\n99\n"},
		{"argument_error", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,x:i64)->i64{self.factor*x}};struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:?Scale};interface Act50 for Self{fn callback(self:Self,x:i64)->i64};impl Act50 for Holder{fn callback(self:Self,x:i64)->i64{print("wrong");99_i64}};fn event()->i64{print("argument");raise Stop{}}
fn run(present:bool)->bool{callback:?Scale:=if present{Scale{factor:2_i64}}else{nil};holder:=Holder{callback};do{holder.callback(event());false}rescue{case _:Stop=>true,case _:Error=>false}}`,
			`print(run(true));print(run(false))`, "argument\ntrue\nargument\ntrue\n"},
		{"raised_error", `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Fallible{};struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};impl Apply i64 i64 for Fallible{fn apply(self:Self,x:i64)->i64{raise Stop{}}}
struct Holder{callback:?Fallible};interface Act51 for Self{fn callback(self:Self,x:i64)->i64};impl Act51 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->bool{callback:?Fallible:=if present{Fallible{}}else{nil};holder:=Holder{callback};do{holder.callback(7_i64);false}rescue{case _:Stop=>true,case _:Error=>false}}`,
			`print(run(true));print(run(false))`, "true\nfalse\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.applypriority.%s")!;p.def(%q)!;dynimport checked.applypriority.%s.{run};%s}`, test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "apply_priority_"+test.name+".able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestMatchStatementBoundApplyValue(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:f64};impl Apply f64 f64 for Scale{fn apply(self:Self,x:f64)->f64{self.factor*x}}
struct Box{value:f64};methods Box{fn add(self:Self,x:f64)->f64{self.value+x}}
fn run(present:bool)->f64{candidate:?Scale:=if present{Scale{factor:2.0}}else{nil};box:=Box{value:20.0};value:=0.0;candidate match{case item:Scale=>{selected:=item.apply;value=selected(1.5)},case _=>{selected:=box.add;value=selected(1.5)}};100.0+value}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.applypriority.match_statement")!;p.def(%q)!;dynimport checked.applypriority.match_statement.{run};print(run(true));print(run(false))}`, body)
	if got := runJar(t, graalJava(t), compileJar(t, "match_statement_apply.able", source)); got != "103.0\n121.5\n" {
		t.Fatalf("got %q", got)
	}
}

func TestGenericInterfaceFieldRetainsDeclaredMethods(t *testing.T) {
	source := `interface Transform A R for Self{fn transform(self:Self,x:A)->R}
struct Worker{offset:i64};struct Holder{worker:Transform i64 i64}
impl Transform i64 i64 for Worker{fn transform(self:Self,x:i64)->i64{self.offset+x}}
fn main(){holder:=Holder{worker:Worker{offset:20_i64}};print(holder.worker.transform(7_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_interface_field.able", source)); got != "27\n" {
		t.Fatalf("got %q", got)
	}
}

func TestMatchArmBoundApplyValue(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `interface Apply A R for Self{fn apply(self:Self,x:A)->R};struct Scale{factor:f64};impl Apply f64 f64 for Scale{fn apply(self:Self,x:f64)->f64{self.factor*x}}
struct Box{value:f64};methods Box{fn add(self:Self,x:f64)->f64{self.value+x}}
fn run(present:bool)->f64{candidate:?Scale:=if present{Scale{factor:2.0}}else{nil};box:=Box{value:20.0};100.0+(candidate match{case value:Scale=>value.apply,case _=>box.add})(1.5)}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.applypriority.match_value")!;p.def(%q)!;dynimport checked.applypriority.match_value.{run};print(run(true));print(run(false))}`, body)
	if got := runJar(t, graalJava(t), compileJar(t, "match_bound_apply.able", source)); got != "103.0\n121.5\n" {
		t.Fatalf("got %q", got)
	}
}
