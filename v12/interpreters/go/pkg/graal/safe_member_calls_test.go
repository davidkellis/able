package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestSafeMemberCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"void", `struct Counter {value:i64}
methods Counter {fn #add(amount:i64)->void {#value=#value+amount}}
fn event()->i64 {print("argument");3_i64}
fn receiver(value:?Counter)->?Counter {print("receiver");value}
fn main(){value:=Counter{value:7_i64};present:?Counter:=value;absent:?Counter:=nil
print(receiver(present)?.add(event())==void);print(receiver(absent)?.add(event())==nil);print(value.value)}`, "receiver\nargument\ntrue\nreceiver\ntrue\n10\n"},
		{"array_void", `fn event()->i64 {print("argument");3_i64}
fn main(){value:Array i64:=[7_i64];present:?Array i64:=value;absent:?Array i64:=nil
print(present?.push(event())==void);print(absent?.push(event())==nil);print(value.size());present?.clear();print(value.size())}`, "argument\ntrue\ntrue\n2\n0\n"},
		{"generic", `struct Box T {value:T}
methods Box T {fn #select<U>(other:U)->U {other}}
fn main(){present:?Box i64:=Box{value:7_i64};absent:?Box i64:=nil
print(present?.select<String>("chosen") or {"missing"});print(absent?.select<String>("unused") or {"missing"})}`, "chosen\nmissing\n"},
		{"interface", `interface Select {fn select<T>(self:Self,value:T)->T}
struct Box {value:i64}
impl Select for Box {fn select<T>(self:Self,value:T)->T {value}}
fn main(){view:Select:=Box{value:7_i64};present:?Select:=view;absent:?Select:=nil
print(present?.select<i64>(11_i64) or {0_i64});print(absent?.select<i64>(13_i64) or {0_i64})}`, "11\n0\n"},
		{"ufcs", `struct Box {value:i64}
fn combine(self:Box,amount:i64)->i64 {self.value+amount}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(present?.combine(3_i64) or {0_i64});print(absent?.combine(5_i64) or {0_i64})}`, "10\n0\n"},
		{"partial", `struct Box {value:i64}
methods Box {fn #sum(a:i64,b:i64)->i64 {#value+a+b}}
fn event()->i64 {print("argument");3_i64}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
candidate:=present?.sum(event());selected:=candidate or {fn(x:i64)->i64{0_i64}};print(selected(5_i64));print(absent?.sum(event())==nil)}`, "argument\n15\ntrue\n"},
		{"result", `struct Problem{};impl Error for Problem {fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
struct Box {value:i64};methods Box {fn #read(ok:bool)->!i64 {if ok{#value}else{Problem{}}}}
fn inspect(value:?(!i64))->String {value match {case nil=>"nil",case value:i64=>"value",case _:Error=>"error"}}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(inspect(present?.read(true)));print(inspect(present?.read(false)));print(inspect(absent?.read(true)))}`, "value\nerror\nnil\n"},
		{"prefix", `struct Box {value:f64};methods Box {fn #read()->f64{#value}}
fn combine(a:i64,b:f64,c:?f64)->f64 {b+(c or {0.0})}
fn main(){present:?Box:=Box{value:1.5};absent:?Box:=nil
print(combine(7_i64,100.0,present?.read()));print(combine(11_i64,100.0,absent?.read()))}`, "101.5\n100.0\n"},
		{"redundant", `struct Box {value:i64};methods Box {fn #read()->i64{#value}}
fn main(){value:=Box{value:7_i64};print(value?.read() or {0_i64});print([3_i64]?.size() or {0_u64})}`, "7\n1\n"},
		{"context", `struct Box {value:i64};methods Box {fn #use(f:i64->i64)->i64{f(#value)}}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(present?.use({x=>x+3_i64}) or {0_i64});print(absent?.use({x=>x+5_i64}) or {0_i64})}`, "10\n0\n"},
		{"option_chain", `struct Box {value:i64};methods Box {fn #next()->?Box{nil};fn #read()->?i64{#value}}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(present?.read() or {0_i64});print(absent?.read() or {0_i64});print(present?.next()?.read() or {0_i64})}`, "7\n0\n0\n"},
		{"overload", `struct Box {value:i64};methods Box {fn #use(x:i64)->i64{#value+x};fn #use(x:String)->String{x}}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(present?.use(3_i64) or {0_i64});print(present?.use("chosen") or {"missing"});print(absent?.use("unused") or {"missing"})}`, "10\nchosen\nmissing\n"},
		{"nullable_argument", `struct Box {value:i64};methods Box {fn #read(extra:?i64)->i64{#value+(extra or {0_i64})}}
fn main(){present:?Box:=Box{value:7_i64};absent:?Box:=nil
print(present?.read() or {0_i64});print(present?.read(3_i64) or {0_i64});print(absent?.read() or {0_i64})}`, "7\n10\n0\n"},
		{"argument_error", `struct Problem{};impl Error for Problem {fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
struct Box {value:i64};methods Box {fn #use(x:i64)->i64{print("method");#value+x}}
fn event()->i64 {print("argument");raise Problem{}}
fn run(value:?Box)->i64 {do{result:=value?.use(event());result or {0_i64}}rescue{case _:Problem=>11_i64}}
fn main(){print(run(Box{value:7_i64}));print(run(nil))}`, "argument\n11\n0\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, dynamic := range []bool{false, true} {
				t.Run(fmt.Sprintf("dynamic_%t", dynamic), func(t *testing.T) {
					source := test.source
					if dynamic {
						body := strings.Replace(source, "fn main()", "fn entry()", 1)
						source = fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.safe_methods.%s")!;p.def(%q)!;dynimport checked.safe_methods.%s.{entry};entry()}`, test.name, body, test.name)
					}
					if got := runJar(t, graalJava(t), compileJar(t, "safe_member_"+test.name+".able", source)); got != test.want {
						t.Fatalf("got %q, want %q", got, test.want)
					}
				})
			}
		})
	}
}

func TestSafeMemberResultRequiresNilHandling(t *testing.T) {
	source := `struct Box {value:i64};methods Box {fn #read()->!i64{#value}}
fn consume(value:!i64)->void {}
fn main(){value:?Box:=Box{value:7_i64};consume(value?.read())}`
	if _, err := compileSource("safe_result_needs_nil_handling.able", []byte(source)); err == nil {
		t.Fatal("accepted nil from safe navigation in a non-nullable Result parameter")
	}
}
