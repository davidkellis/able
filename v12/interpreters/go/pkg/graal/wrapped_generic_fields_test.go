package graal

import (
	"fmt"
	"testing"
)

func TestWrappedGenericFieldPriority(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"optional", `struct Holder F{callback:F};interface Act0 for Self{fn callback(self:Self,x:i64)->i64};impl Act0 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T)->T{x}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "7\n99\n"},
		{"result", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder F{callback:!F};interface Act1 for Self{fn callback(self:Self,x:i64)->i64};impl Act1 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{holder:=Holder{callback:fn<T>(x:T)->T{x}};if !present{holder.callback=Stop{}};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "7\n99\n"},
		{"explicit", `struct Holder F{callback:F};interface Act2 for Self{fn callback<T>(self:Self,x:T)->T};impl Act2 for Holder F{fn callback<T>(self:Self,x:T)->T{print("method");x}}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T)->T{print("field");x}}else{nil};holder:=Holder{callback:value};holder.callback<i64>(7_i64)}`,
			`print(run(true));print(run(false))`, "field\n7\nmethod\n7\n"},
		{"snapshot", `struct Holder F{callback:?F};interface Act3 for Self{fn callback(self:Self,x:i64)->i64};impl Act3 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn change<F>(holder:Holder F)->i64{print("argument");holder.callback=fn<T>(x:T)->T{print("new");x};7_i64}
fn run(present:bool)->i64{holder:=Holder{callback:fn<T>(x:T)->T{print("field");x}};if !present{holder.callback=nil};holder.callback(change(holder))}`,
			`print(run(true));print(run(false))`, "argument\nfield\n7\nargument\n99\n"},
		{"partial", `struct Holder F{callback:F};interface Act4 for Self{fn callback(self:Self,a:i64,b:i64)->i64};impl Act4 for Holder F{fn callback(self:Self,a:i64,b:i64)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>(a:T,b:T)->T{a}}else{nil};holder:=Holder{callback:value};selected:=holder.callback(3_i64);holder.callback=nil;selected(5_i64)}`,
			`print(run(true));print(run(false))`, "3\n99\n"},
		{"safe", `struct Holder F{callback:F};interface Act5 for Self{fn callback(self:Self,x:i64)->i64};impl Act5 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}};fn event()->i64{print("argument");7_i64}
fn run(receiverPresent:bool,present:bool)->i64{value:=if present{fn<T>(x:T)->T{x}}else{nil};record:=Holder{callback:value};holder:=if receiverPresent{record}else{nil};holder?.callback(event()) or {-1_i64}}`,
			`print(run(true,true));print(run(true,false));print(run(false,false))`, "argument\n7\nargument\n99\n-1\n"},
		{"prefix", `struct Holder F{callback:F};interface Act6 for Self{fn callback(self:Self,x:f64)->f64};impl Act6 for Holder F{fn callback(self:Self,x:f64)->f64{99.0}}
fn run(present:bool)->f64{value:=if present{fn<T>(x:T)->T{x}}else{nil};holder:=Holder{callback:value};100.0+holder.callback(1.5)}`,
			`print(run(true));print(run(false))`, "101.5\n199.0\n"},
		{"void", `struct Holder F{callback:F};interface Act7 for Self{fn callback(self:Self,x:i64)->void};impl Act7 for Holder F{fn callback(self:Self,x:i64)->void{print("method");print(x)}}
fn run(present:bool)->bool{value:=if present{fn<T>(x:T)->void{print("field");print(x)}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64)==void}`,
			`print(run(true));print(run(false))`, "field\n7\ntrue\nmethod\n7\ntrue\n"},
		{"nested", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder F{callback:?!F};interface Act8 for Self{fn callback(self:Self,x:i64)->i64};impl Act8 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(tag:i64)->i64{holder:=Holder{callback:fn<T>(x:T)->T{x}};if tag==0_i64{holder.callback=nil};if tag==1_i64{holder.callback=Stop{}};holder.callback(7_i64)}`,
			`print(run(0_i64));print(run(1_i64));print(run(2_i64))`, "99\n99\n7\n"},
		{"lexical", `struct Holder F{value:i64,callback:F}
fn run(present:bool)->i64{offset:=20_i64;fn callback<F>(self:Holder F,x:i64)->i64{self.value+x+offset};value:=if present{fn<T>(x:T)->T{x}}else{nil};holder:=Holder{value:10_i64,callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "7\n37\n"},
		{"generic_method", `struct Holder F{callback:F};interface Act9 for Self{fn callback<T>(self:Self,x:T)->T};impl Act9 for Holder F{fn callback<T>(self:Self,x:T)->T{print("method");x}}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T)->T{print("field");x}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "field\n7\nmethod\n7\n"},
		{"zero", `struct Holder F{callback:F};interface Act10 for Self{fn callback<T>(self:Self)->i64};impl Act10 for Holder F{fn callback<T>(self:Self)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>()->i64{7_i64}}else{nil};holder:=Holder{callback:value};holder.callback<i64>()}`,
			`print(run(true));print(run(false))`, "7\n99\n"},
		{"captures", `struct Holder F{callback:F};interface Act11 for Self{fn callback(self:Self,x:i64)->i64};impl Act11 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{count:=0_i64;value:=if present{fn<T>(x:T)->T{count=count+1_i64;print(count);x}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64)+holder.callback(8_i64)}`,
			`print(run(true));print(run(false))`, "1\n2\n15\n198\n"},
		{"named", `fn echo<T>(x:T)->T{x};struct Holder F{callback:F};interface Act12 for Self{fn callback(self:Self,x:i64)->i64};impl Act12 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{echo}else{nil};holder:=Holder{callback:value};holder.callback(7_i64)}`,
			`print(run(true));print(run(false))`, "7\n99\n"},
		{"returned_error", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder F{callback:F};interface Act13 for Self{fn callback(self:Self,x:i64)->!i64};impl Act13 for Holder F{fn callback(self:Self,x:i64)->!i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T)->!T{Stop{}}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64) or {-1_i64}}`,
			`print(run(true));print(run(false))`, "-1\n99\n"},
		{"argument_error", `struct Stop{};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
struct Holder F{callback:F};interface Act14 for Self{fn callback(self:Self,x:i64)->i64};impl Act14 for Holder F{fn callback(self:Self,x:i64)->i64{print("wrong");99_i64}};fn event()->i64{print("argument");raise Stop{}}
fn run(present:bool)->bool{value:=if present{fn<T>(x:T)->T{x}}else{nil};holder:=Holder{callback:value};do{holder.callback(event());false}rescue{case _:Stop=>true,case _:Error=>false}}`,
			`print(run(true));print(run(false))`, "argument\ntrue\nargument\ntrue\n"},
		{"nested_calls", `struct Holder F{seed:i64,callback:?F};interface Act15 for Self{fn callback(self:Self,x:i64)->i64};impl Act15 for Holder F{fn callback(self:Self,x:i64)->i64{self.seed+x}}
fn run(present:bool)->i64{first:=Holder{seed:10_i64,callback:fn<T>(x:T)->T{print("first");x}};second:=Holder{seed:20_i64,callback:fn<T>(x:T)->T{print("second");x}};if !present{first.callback=nil;second.callback=nil};first.callback(second.callback(7_i64))}`,
			`print(run(true));print(run(false))`, "second\nfirst\n7\n37\n"},
		{"context", `struct Holder F{callback:F};interface Act16 for Self{fn callback(self:Self,x:i64,f:i64->i64)->i64};impl Act16 for Holder F{fn callback(self:Self,x:i64,f:i64->i64)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T,f:T->T)->T{f(x)}}else{nil};holder:=Holder{callback:value};holder.callback(7_i64,{x=>x+1_i64})}`,
			`print(run(true));print(run(false))`, "8\n99\n"},
		{"explicit_partial", `struct Holder F{callback:F};interface Act17 for Self{fn callback<T>(self:Self,a:i64,b:i64)->i64};impl Act17 for Holder F{fn callback<T>(self:Self,a:i64,b:i64)->i64{99_i64}}
fn run(present:bool)->i64{value:=if present{fn<T>(a:i64,b:i64)->i64{a+b}}else{nil};holder:=Holder{callback:value};selected:=holder.callback<String>(3_i64);holder.callback=nil;selected(5_i64)}`,
			`print(run(true));print(run(false))`, "8\n99\n"},
		{"receiver", `struct Holder F{callback:F};interface Act18 for Self{fn callback(self:Self,x:i64)->i64};impl Act18 for Holder F{fn callback(self:Self,x:i64)->i64{99_i64}};fn receiver<F>(holder:Holder F)->Holder F{print("receiver");holder};fn event()->i64{print("argument");7_i64}
fn run(present:bool)->i64{value:=if present{fn<T>(x:T)->T{x}}else{nil};holder:=Holder{callback:value};receiver(holder).callback(event())}`,
			`print(run(true));print(run(false))`, "receiver\nargument\n7\nreceiver\nargument\n99\n"},
		{"evidence", `interface Factory for Self{fn make()->i64};struct First{};struct Second{};impl Factory for First{fn make()->i64{11_i64}};impl Factory for Second{fn make()->i64{22_i64}}
struct Holder F{callback:F};interface Act19 for Self{fn callback<T:Factory>(self:Self)->i64};impl Act19 for Holder F{fn callback<T:Factory>(self:Self)->i64{T.make()+100_i64}}
fn run(present:bool)->i64{value:=if present{fn<T:Factory>()->i64{T.make()}}else{nil};holder:=Holder{callback:value};holder.callback<First>()+holder.callback<Second>()}`,
			`print(run(true));print(run(false))`, "33\n233\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.genericpriority.%s")!;p.def(%q)!;dynimport checked.genericpriority.%s.{run};%s}`, test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "generic_priority_"+test.name+".able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestGenericPartialRetainsExplicitUnusedTypeArgument(t *testing.T) {
	source := `fn main(){callback:=fn<T>(a:i64,b:i64)->i64{a+b};first:=callback<i64>(3_i64);second:=callback<String>(5_i64);print(first(4_i64));print(second(6_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "explicit_generic_partial.able", source)); got != "7\n11\n" {
		t.Fatalf("got %q", got)
	}
}

func TestResultFieldInfersPayloadParameter(t *testing.T) {
	source := `struct Box T{value:!T};struct Nested T{value:?!T}
fn main(){number:=Box{value:7_i64};text:=Box{value:"ok"};callback:=Box{value:fn(x:i64)->i64{x+1_i64}};nested:=Nested{value:8_i64};print(number.value or {-1_i64});print(text.value or {"wrong"});print((callback.value or {err=>raise err})(7_i64));print(nested.value or {-1_i64})}`
	if got := runJar(t, graalJava(t), compileJar(t, "result_field_payload.able", source)); got != "7\nok\n8\n8\n" {
		t.Fatalf("got %q", got)
	}
}

func TestGenericPartialRetainsExplicitConstraintEvidence(t *testing.T) {
	source := `interface Factory for Self{fn make()->i64};struct First{};struct Second{};impl Factory for First{fn make()->i64{11_i64}};impl Factory for Second{fn make()->i64{22_i64}}
fn main(){callback:=fn<T:Factory>(value:i64)->i64{T.make()+value};first:=callback<First>();second:=callback<Second>();print(first(3_i64));print(second(5_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_partial_evidence.able", source)); got != "14\n27\n" {
		t.Fatalf("got %q", got)
	}
}
