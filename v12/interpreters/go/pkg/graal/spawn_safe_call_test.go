package graal

import (
	"strings"
	"testing"
)

func TestSpawnSafeCalls(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"method", `struct Box{value:i64};methods Box{fn add(self:Self,n:i64)->i64{self.value+n}};fn main(){b:?Box:=Box{value:5_i64};f:Future ?i64:=spawn b?.add(7_i64);print(f.value() or {0_i64});print(f.value() or {0_i64})}`, "12\n12\n"},
		{"nil", `struct Box;methods Box{fn add(self:Self,n:i64)->i64{print("wrong");n}};fn arg()->i64{raise "wrong"};fn main(){b:?Box:=nil;f:=spawn b?.add(arg());print(f.value() match{case nil=>true,case _=>false})}`, "true\n"},
		{"field", `struct Box{work:fn(i64)->i64};fn main(){b:?Box:=Box{work:fn(n:i64)->i64{n+5_i64}};f:=spawn b?.work(7_i64);print(f.value() or {0_i64})}`, "12\n"},
		{"generic", `struct Box T{value:T};methods Box T{fn use<R>(self:Self,f:fn(T)->R)->R{f(self.value)}};fn main(){b:?Box i64:=Box{value:7_i64};f:=spawn b?.use(fn(n){n+5_i64});print(f.value() or {0_i64})}`, "12\n"},
		{"interface", `interface Work{fn work(self:Self,n:i64)->i64};struct Box;impl Work for Box{fn work(self:Self,n:i64)->i64{n+5_i64}};fn main(){b:?Work:=Box;f:=spawn b?.work(7_i64);print(f.value() or {0_i64})}`, "12\n"},
		{"ufcs", `struct Box{value:i64};fn main(){adjust:=fn(b:Box,n:i64)->i64{b.value+n};b:?Box:=Box{value:5_i64};f:=spawn b?.adjust(7_i64);print(f.value() or {0_i64})}`, "12\n"},
		{"partial", `struct Box;methods Box{fn add(self:Self,a:i64,b:i64)->i64{print("body");a+b}};fn main(){b:?Box:=Box;f:=spawn b?.add(5_i64);c:=f.value() or {fn(n:i64)->i64{0_i64}};print("prepared");print(c(7_i64))}`, "prepared\nbody\n12\n"},
		{"option", `struct Box;methods Box{fn read(self:Self,ok:bool)->?i64{if ok{7_i64}else{nil}}};fn main(){b:?Box:=Box;f:Future ?i64:=spawn b?.read(true);g:Future ?i64:=spawn b?.read(false);print(f.value() or {0_i64});print(g.value() match{case nil=>true,case _=>false})}`, "7\ntrue\n"},
		{"result", `struct Problem;impl Error for Problem{fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}};struct Box;methods Box{fn read(self:Self)->!i64{Problem}};fn main(){b:?Box:=Box;n:?Box:=nil;f:Future ?(!i64):=spawn b?.read();g:Future ?(!i64):=spawn n?.read();print(f.value() match{case _:Problem=>"error",case _=>"wrong"});print(g.value() match{case nil=>true,case _=>false})}`, "error\ntrue\n"},
		{"void", `struct Box{gate:Channel bool};methods Box{fn work(self:Self)->void{self.gate.send(true)}};fn main(){gate:Channel bool:=Channel.new(1);b:?Box:=Box{gate:gate};f:=spawn b?.work();print((f.value()!) ==void);print(gate.receive() or {false});n:?Box:=nil;g:=spawn n?.work();print(g.value() match{case nil=>true,case _=>false})}`, "true\ntrue\ntrue\n"},
		{"redundant", `struct Box;methods Box{fn work(self:Self)->i64{7_i64}};fn main(){b:=Box;f:=spawn b?.work();print(f.value() or {0_i64})}`, "7\n"},
		{"nullable_tail", `struct Box;methods Box{fn work(self:Self,n:?i64)->i64{n or {7_i64}}};fn main(){b:?Box:=Box;f:=spawn b?.work();print(f.value() or {0_i64})}`, "7\n"},
		{"prefix_loop", `struct Box{value:f64};methods Box{fn read(self:Self)->f64{self.value}};fn total(n:i64)->f64{b:?Box:=nil;sum:=0.0;i:=0_i64;while i < n {if i==1_i64{b=Box{value:2.5}};sum=sum+do{f:=spawn b?.read();f.value() or {1.5}};i+=1_i64};sum};fn main(){print(total(0_i64));print(total(1_i64));print(total(3_i64))}`, "0.0\n1.5\n6.5\n"},
		{"apply_field", `interface Apply A R{fn apply(self:Self,n:A)->R};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,n:i64)->i64{self.factor*n}};struct Holder{work:Scale};fn main(){h:?Holder:=Holder{work:Scale{factor:3_i64}};f:=spawn h?.work(4_i64);print(f.value() or {0_i64})}`, "12\n"},
		{"overload", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{n+5_i64};fn work(self:Self,s:String)->String{s}};fn main(){b:?Box:=Box;f:=spawn b?.work(7_i64);g:=spawn b?.work("chosen");print(f.value() or {0_i64});print(g.value() or {"wrong"})}`, "12\nchosen\n"},
		{"placeholder", `struct Box{value:i64};methods Box{fn work(self:Self,a:i64,b:i64)->i64{print("body");self.value+a+b}};fn main(){b:?Box:=Box{value:1_i64};f:=spawn b?.work(@,5_i64);b=Box{value:10_i64};c:=f.value()!;print("prepared");print(c(7_i64) or {0_i64});b=nil;print(c(7_i64) or {0_i64})}`, "prepared\nbody\n22\n0\n"},
		{"placeholder_receiver", `struct Box;methods Box{fn work(self:Self,a:i64,b:i64)->i64{print("wrong");a+b}};fn receiver()->?Box{print("receiver");nil};fn main(){f:=spawn receiver()?.work(@,5_i64);print("prepared");c:=f.value()!;print(c(7_i64) or {0_i64})}`, "prepared\nreceiver\n0\n"},
		{"callback_placeholder", `struct Box;methods Box{fn work(self:Self,n:i64,f:i64->i64)->i64{f(n)}};fn main(){b:?Box:=Box;f:=spawn b?.work(5_i64,@+7_i64);print(f.value() or {0_i64})}`, "12\n"},
	})
}

func TestSpawnSafeCallerOrderAndCaptures(t *testing.T) {
	source := `struct Box{value:i64,gate:Channel bool}
 methods Box{fn work(self:Self,n:i64,f:fn(i64)->i64)->i64{self.gate.receive();print("body");f(self.value+n)}}
 fn receiver(b:?Box)->?Box{print("receiver");b}
 fn argument()->i64{print("argument");7_i64}
 fn main(){gate:Channel bool:=Channel.new(0);box:=Box{value:5_i64,gate:gate};offset:=3_i64
 task:=spawn receiver(box)?.work(argument(),fn(n){n+offset})
 print("submitted");box.value=8_i64;offset=9_i64;gate.send(true)
 print(task.value() or {0_i64});print(task.value() or {0_i64})
 absent:?Box:=nil;skipped:=spawn receiver(absent)?.work(argument(),fn(n){n+offset});print(skipped.value() match{case nil=>true,case _=>false})
 }`
	runCallbackUsageCases(t, []callbackUsageCase{{"caller_order", source, "receiver\nargument\nsubmitted\nbody\n24\n24\nreceiver\ntrue\n"}})
}

func TestSpawnSafeFailuresAndFieldSnapshot(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"argument_failure", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{print("wrong");n}};fn arg()->i64{print("argument");raise "argument"};fn main(){b:?Box:=Box;do{f:=spawn b?.work(arg());print("wrong")}rescue{case _:Error=>print("caller")}}`, "argument\ncaller\n"},
		{"receiver_failure", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{n}};fn receiver()->?Box{raise "receiver"};fn arg()->i64{print("wrong");7_i64};fn main(){do{f:=spawn receiver()?.work(arg());print("wrong")}rescue{case _:Error=>print("caller")}}`, "caller\n"},
		{"body_failure", `struct Box;methods Box{fn work(self:Self)->i64{raise "body"}};fn main(){b:?Box:=Box;f:=spawn b?.work();print(f.value() match{case _:Error=>true,case _=>false});print(f.value() match{case _:Error=>true,case _=>false})}`, "true\ntrue\n"},
		{"field_snapshot", `struct Box{work:fn(i64)->i64};fn main(){box:=Box{work:fn(n:i64)->i64{n+5_i64}};b:?Box:=box;arg:=fn()->i64{box.work=fn(n:i64)->i64{n+100_i64};7_i64};f:=spawn b?.work(arg());print(f.value() or {0_i64});print(box.work(7_i64))}`, "12\n107\n"},
	})
}

func TestSpawnSafeContracts(t *testing.T) {
	for _, source := range []string{
		`struct Box;methods Box{fn work(self:Self,n:i64)->i64{n}};fn main(){b:?Box:=nil;f:=spawn b?.work("wrong")}`,
		`struct Box;methods Box{fn work(self:Self)->i64{7_i64}};fn invalid()->Future i64{b:?Box:=Box;spawn b?.work()};fn main(){}`,
		`struct Box;methods Box{fn work(self:Self)->!i64{7_i64}};fn consume(n:!i64)->void{};fn main(){b:?Box:=Box;f:=spawn b?.work();consume(f)}`,
	} {
		if _, err := compileSource("spawn_safe_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid safe spawn contract: %v", err)
		}
	}
}
