package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestSafeBoundMemberValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"zero", `struct Box {value:i64};methods Box {fn #read()->i64{print("method");#value}}
fn receiver(value:?Box)->?Box{print("receiver");value}
fn main(){box:=Box{value:7_i64};present:?Box:=box;absent:?Box:=nil
candidate:=receiver(present)?.read;print("captured");selected:=candidate or {fn()->i64{0_i64}};box.value=11_i64;present=nil;print(selected());print(receiver(absent)?.read==nil)}`, "receiver\ncaptured\nmethod\n11\nreceiver\ntrue\n"},
		{"void", `struct Box {value:i64};methods Box {fn #add(amount:i64)->void{print("method");#value=#value+amount}}
fn main(){box:=Box{value:7_i64};present:?Box:=box;absent:?Box:=nil
candidate:=present?.add;selected:=candidate or {fn(x:i64)->void{}};print("captured");print(selected(3_i64)==void);print(box.value);print(absent?.add==nil)}`, "captured\nmethod\ntrue\n10\ntrue\n"},
		{"partial", `struct Box {value:i64};methods Box {fn #sum(a:i64,b:i64)->i64{#value+a+b}}
fn event()->i64{print("argument");3_i64}
fn main(){present:?Box:=Box{value:7_i64};candidate:=present?.sum;selected:=candidate or {fn(a:i64,b:i64)->i64{0_i64}};partial:=selected(event());print(partial(5_i64))}`, "argument\n15\n"},
		{"ufcs", `struct Box {value:i64};fn combine(self:Box,amount:i64)->i64{self.value+amount}
fn main(){present:?Box:=Box{value:7_i64};candidate:=present?.combine;selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(3_i64))}`, "10\n"},
		{"lexical", `struct Box {value:i64}
fn main(){fn combine(self:Box,amount:i64)->i64{self.value+amount};present:?Box:=Box{value:7_i64};candidate:=present?.combine;selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(3_i64))}`, "10\n"},
		{"generic", `struct Box T {value:T};methods Box T {fn #choose<U>(value:U)->U{value}}
fn main(){present:?Box i64:=Box{value:7_i64};candidate:?(String->String):=present?.choose;selected:=candidate or {fn(x:String)->String{"missing"}};print(selected("chosen"))}`, "chosen\n"},
		{"interface", `interface Select{fn select<T>(self:Self,value:T)->T};struct Box {value:i64};impl Select for Box {fn select<T>(self:Self,value:T)->T{value}}
fn main(){view:Select:=Box{value:7_i64};present:?Select:=view;absent:?Select:=nil;candidate:?(i64->i64):=present?.select;missing:?(i64->i64):=absent?.select;selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(11_i64));print(missing==nil)}`, "11\ntrue\n"},
		{"result", `struct Problem{};impl Error for Problem{fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
struct Box {value:i64};methods Box{fn #read(ok:bool)->!i64{if ok{#value}else{Problem{}}}}
fn main(){present:?Box:=Box{value:7_i64};candidate:=present?.read;selected:=candidate or {fn(ok:bool)->!i64{0_i64}};print(selected(true) or {0_i64});print(selected(false) or {err=>err.message()})}`, "7\nproblem\n"},
		{"prefix", `struct Box {value:f64};methods Box{fn #read()->f64{#value}}
fn use(a:i64,b:f64,callback:?(() -> f64))->f64{selected:=callback or {fn()->f64{0.0}};b+selected()}
fn main(){present:?Box:=Box{value:1.5};absent:?Box:=nil;print(use(7_i64,100.0,present?.read));print(use(11_i64,100.0,absent?.read))}`, "101.5\n100.0\n"},
		{"field", `struct Box{callback:i64->i64}
fn main(){present:?Box:=Box{callback:fn(x:i64)->i64{x+1_i64}};absent:?Box:=nil;candidate:=present?.callback;selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(7_i64));print(absent?.callback==nil)}`, "8\ntrue\n"},
		{"redundant", `struct Box{value:i64};methods Box{fn #read()->i64{#value}}
fn main(){box:=Box{value:7_i64};candidate:=box?.read;selected:=candidate or {fn()->i64{0_i64}};print(selected())}`, "7\n"},
		{"overload", `struct Box{value:i64};methods Box{fn #combine(x:i64)->i64{#value+x};fn #combine(x:String)->String{x}}
fn main(){present:?Box:=Box{value:7_i64};candidate:?(i64->i64):=present?.combine;selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(3_i64))}`, "10\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, dynamic := range []bool{false, true} {
				t.Run(fmt.Sprintf("dynamic_%t", dynamic), func(t *testing.T) {
					source := test.source
					if dynamic {
						body := strings.Replace(source, "fn main()", "fn entry()", 1)
						source = fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.safe_bound.%s")!;p.def(%q)!;dynimport checked.safe_bound.%s.{entry};entry()}`, test.name, body, test.name)
					}
					if got := runJar(t, graalJava(t), compileJar(t, "safe_bound_"+test.name+".able", source)); got != test.want {
						t.Fatalf("got %q, want %q", got, test.want)
					}
				})
			}
		})
	}
}
