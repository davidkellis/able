package graal

import (
	"fmt"
	"testing"
)

func TestWrappedFieldPriority(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"zero", `struct Holder{callback:?(() -> i64)};interface Act21 for Self{fn callback(self:Self)->i64};impl Act21 for Holder{fn callback(self:Self)->i64{99_i64}}
fn run(present:bool)->i64{callback:?(() -> i64):=if present{fn()->i64{7_i64}}else{nil};holder:=Holder{callback};holder.callback()}`,
			`print(run(true));print(run(false))`, "7\n99\n"},
		{"optional", `struct Holder{callback:?(i64->i64)};interface Act22 for Self{fn callback(self:Self,x:i64)->i64};impl Act22 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n99\n"},
		{"result", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:!(i64->i64)};interface Act23 for Self{fn callback(self:Self,x:i64)->i64};impl Act23 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{callback:!(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{Stop{}};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n99\n"},
		{"snapshot", `struct Holder{callback:?(i64->i64)};interface Act24 for Self{fn callback(self:Self,x:i64)->i64};impl Act24 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn change(holder:Holder)->i64{print("argument");holder.callback=fn(x:i64)->i64{100_i64};7_i64}
fn run(present:bool)->i64{callback:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(change(holder))}`,
			`print(run(true));print(run(false))`, "argument\n8\nargument\n99\n"},
		{"receiver", `struct Holder{callback:?(i64->i64)};interface Act25 for Self{fn callback(self:Self,x:i64)->i64};impl Act25 for Holder{fn callback(self:Self,x:i64)->i64{print("method");99_i64}}
fn receiver(holder:Holder)->Holder{print("receiver");holder};fn event()->i64{print("argument");7_i64}
fn run(present:bool)->i64{callback:?(i64->i64):=if present{fn(x:i64)->i64{print("field");x+1_i64}}else{nil};holder:=Holder{callback};receiver(holder).callback(event())}`,
			`print(run(true));print(run(false))`, "receiver\nargument\nfield\n8\nreceiver\nargument\nmethod\n99\n"},
		{"partial", `struct Holder{value:i64,callback:?((i64,i64)->i64)};interface Act26 for Self{fn callback(self:Self,a:i64,b:i64)->i64};impl Act26 for Holder{fn callback(self:Self,a:i64,b:i64)->i64{self.value+a+b}}
fn event(n:i64)->i64{print(n);n}
fn run(present:bool)->i64{callback:?((i64,i64)->i64):=if present{fn(a:i64,b:i64)->i64{a+b}}else{nil};holder:=Holder{value:20_i64,callback};selected:=holder.callback(event(3_i64));holder.callback=nil;holder.value=40_i64;selected(event(5_i64))}`,
			`print(run(true));print(run(false))`, "3\n5\n8\n3\n5\n48\n"},
		{"ufcs", `struct Holder{value:i64,callback:?(i64->i64)};fn callback(self:Holder,x:i64)->i64{self.value+x}
fn run(present:bool)->i64{value:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{value:20_i64,callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n27\n"},
		{"lexical", `struct Holder{value:i64,callback:?(i64->i64)}
fn run(present:bool)->i64{offset:=20_i64;fn callback(self:Holder,x:i64)->i64{self.value+x+offset};value:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{value:10_i64,callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n37\n"},
		{"void", `struct Holder{callback:?(i64->void)};interface Act27 for Self{fn callback(self:Self,x:i64)->void};impl Act27 for Holder{fn callback(self:Self,x:i64)->void{print("method");print(x)}}
fn run(present:bool)->bool{callback:?(i64->void):=if present{fn(x:i64)->void{print("field");print(x)}}else{nil};holder:=Holder{callback};holder.callback(7_i64)==void}`,
			`print(run(true));print(run(false))`, "field\n7\ntrue\nmethod\n7\ntrue\n"},
		{"prefix", `struct Holder{callback:?(f64->f64)};interface Act28 for Self{fn callback(self:Self,x:f64)->f64};impl Act28 for Holder{fn callback(self:Self,x:f64)->f64{99.0}}
fn run(present:bool)->f64{callback:?(f64->f64):=if present{fn(x:f64)->f64{x+0.25}}else{nil};holder:=Holder{callback};100.0+holder.callback(1.5)}`,
			`print(run(true));print(run(false))`, "101.75\n199.0\n"},
		{"safe", `struct Holder{callback:?(i64->i64)};interface Act29 for Self{fn callback(self:Self,x:i64)->i64};impl Act29 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn event()->i64{print("argument");7_i64}
fn run(present:bool)->i64{value:=Holder{callback:fn(x:i64)->i64{x+1_i64}};holder:?Holder:=if present{value}else{nil};holder?.callback(event()) or {-1_i64}}`,
			`print(run(true));print(run(false))`, "argument\n8\n-1\n"},
		{"overload", `struct Holder{callback:?(i64->i64)};interface Act30 for Self{fn callback(self:Self,x:i64)->i64};impl Act30 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}};interface Act31 for Self{fn callback(self:Self,x:String)->String};impl Act31 for Holder{fn callback(self:Self,x:String)->String{x}}
fn run(present:bool)->i64{callback:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n99\n"},
		{"argument_error", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:?(i64->i64)};interface Act32 for Self{fn callback(self:Self,x:i64)->i64};impl Act32 for Holder{fn callback(self:Self,x:i64)->i64{print("wrong");99_i64}}
fn event()->i64{print("argument");raise Stop{}}
fn run(present:bool)->bool{callback:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:=Holder{callback};do{holder.callback(event());false}rescue{case _:Stop=>true,case _:Error=>false}}`,
			`print(run(true));print(run(false))`, "argument\ntrue\nargument\ntrue\n"},
		{"returned_error", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:?(bool->!i64)};interface Act33 for Self{fn callback(self:Self,ok:bool)->!i64};impl Act33 for Holder{fn callback(self:Self,ok:bool)->!i64{99_i64}}
fn run(present:bool,ok:bool)->i64{callback:?(bool->!i64):=if present{fn(ok:bool)->!i64{if ok{7_i64}else{Stop{}}}}else{nil};holder:=Holder{callback};holder.callback(ok) or {-1_i64}}`,
			`print(run(true,true));print(run(true,false));print(run(false,true));print(run(false,false))`, "7\n-1\n99\n99\n"},
		{"raised_error", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder{callback:?(i64->i64)};interface Act34 for Self{fn callback(self:Self,x:i64)->i64};impl Act34 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->bool{callback:?(i64->i64):=if present{fn(x:i64)->i64{raise Stop{}}}else{nil};holder:=Holder{callback};do{holder.callback(7_i64);false}rescue{case _:Stop=>true,case _:Error=>false}}`,
			`print(run(true));print(run(false))`, "true\nfalse\n"},
		{"nested", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
type Callback=i64->i64;struct Holder{callback:?!Callback};interface Act35 for Self{fn callback(self:Self,x:i64)->i64};impl Act35 for Holder{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(tag:i64)->i64{callback:?!Callback:=if tag==0_i64{nil}else{if tag==1_i64{Stop{}}else{fn(x:i64)->i64{x+1_i64}}};holder:=Holder{callback};holder.callback(7_i64)}`,
			`print(run(0_i64));print(run(1_i64));print(run(2_i64))`, "99\n99\n8\n"},
		{"safe_lexical", `struct Holder{value:i64,callback:?(i64->i64)}
fn event()->i64{print("argument");7_i64}
fn run(receiverPresent:bool,present:bool)->i64{offset:=20_i64;fn callback(self:Holder,x:i64)->i64{self.value+x+offset};value:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};record:=Holder{value:10_i64,callback:value};holder:?Holder:=if receiverPresent{record}else{nil};holder?.callback(event()) or {-1_i64}}`,
			`print(run(true,true));print(run(true,false));print(run(false,false))`, "argument\n8\nargument\n37\n-1\n"},
		{"generic_owner", `struct Holder T{value:T,callback:?(T->T)};interface Act36 T for Self{fn callback(self:Self,x:T)->T};impl Act36 T for Holder T{fn callback(self:Self,x:T)->T{self.value}}
fn run(present:bool)->i64{value:?(i64->i64):=if present{fn(x:i64)->i64{x+1_i64}}else{nil};holder:Holder i64:=Holder{value:20_i64,callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "8\n20\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.priority.%s")!;p.def(%q)!;dynimport checked.priority.%s.{run};%s}`, test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "field_priority_"+test.name+".able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestOrHandlerBoundMethodValue(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `struct Box{value:f64};methods Box{fn #add(x:f64)->f64{#value+x}}
fn run(present:bool)->f64{candidate:?(f64->f64):=if present{fn(x:f64)->f64{x+0.25}}else{nil};box:=Box{value:20.0};100.0+(candidate or {box.add})(1.5)}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.priority.handler")!;p.def(%q)!;dynimport checked.priority.handler.{run};print(run(true));print(run(false))}`, body)
	if got := runJar(t, graalJava(t), compileJar(t, "or_bound_method.able", source)); got != "101.75\n121.5\n" {
		t.Fatalf("got %q", got)
	}
}
