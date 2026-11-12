package graal

import (
	"strings"
	"testing"
)

func TestSpawnResolvedMethodsAndCallables(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"method_function", `struct Box{value:i64};methods Box{fn work(self:Self,n:i64)->i64{self.value+n}};fn main(){box:=Box{value:5_i64};task:=spawn work(box,7_i64);print(task.value()!)}`, "12\n"},
		{"generic_static", `struct Box;methods Box{fn work<T>(value:T)->T{value}};fn main(){task:=spawn Box.work<i64>(17_i64);print(task.value()!)}`, "17\n"},
		{"shadowed_function", `fn work(n:i64)->i64{100_i64};fn main(){work:=fn(n:i64)->i64{n+2_i64};task:=spawn work(7_i64);print(task.value()!)}`, "9\n"},
		{"future_context", `fn make<T>()->Array T{[]};fn main(){task:Future (Array i64):=spawn make();items:=task.value()!;print(items.size())}`, "0\n"},
		{"nested_future", `struct Box;methods Box{fn work(self:Self)->Future i64{spawn{19_i64}}};fn main(){task:Future (Future i64):=spawn Box.work();inner:Future i64:=task.value()!;print(inner.value()!)}`, "19\n"},
		{"ordinary", `struct Box{value:i64};methods Box{fn add(self:Self,n:i64)->i64{self.value+n}};fn main(){box:=Box{value:5_i64};task:=spawn box.add(7_i64);print(task.value()!)}`, "12\n"},
		{"generic", `struct Box{value:i64};methods Box{fn add<R>(self:Self,n:i64,f:fn(i64)->R)->R{f(self.value+n)}};fn main(){box:=Box{value:5_i64};task:=spawn box.add<i64>(7_i64,fn(n){n+1_i64});print(task.value()!)}`, "13\n"},
		{"inferred", `struct Box{value:i64};methods Box{fn add<R>(self:Self,n:i64,f:fn(i64)->R)->R{f(self.value+n)}};fn main(){box:=Box{value:5_i64};task:=spawn box.add(7_i64,fn(n){n+1_i64});print(task.value()!)}`, "13\n"},
		{"nullable_tail", `struct Box;methods Box{fn note(self:Self,note:?String)->String{note or {"none"}}};fn main(){task:=spawn Box.note();print(task.value()!)}`, "none\n"},
		{"lexical_ufcs", `struct Box{value:i64};fn main(){box:=Box{value:5_i64};adjust:=fn(x:Box,n:i64)->i64{x.value+n};task:=spawn box.adjust(7_i64);print(task.value()!)}`, "12\n"},
		{"function_field", `struct Box{work:fn(i64)->i64};fn main(){box:=Box{work:fn(n:i64)->i64{n+5_i64}};task:=spawn box.work(7_i64);print(task.value()!)}`, "12\n"},
		{"apply", `interface Apply A R{fn apply(self:Self,n:A)->R};struct Box{value:i64};impl Apply i64 i64 for Box{fn apply(self:Self,n:i64)->i64{self.value+n}};fn main(){box:=Box{value:5_i64};task:=spawn box(7_i64);print(task.value()!)}`, "12\n"},
		{"apply_field", `interface Apply A R{fn apply(self:Self,n:A)->R};struct Box{value:i64};impl Apply i64 i64 for Box{fn apply(self:Self,n:i64)->i64{self.value+n}};struct Holder{work:Box};fn main(){holder:=Holder{work:Box{value:5_i64}};task:=spawn holder.work(7_i64);print(task.value()!)}`, "12\n"},
		{"interface", `interface Work{fn work(self:Self,n:i64)->i64};struct Box{value:i64};impl Work for Box{fn work(self:Self,n:i64)->i64{self.value+n}};fn main(){box:Work:=Box{value:5_i64};task:=spawn box.work(7_i64);print(task.value()!)}`, "12\n"},
		{"qualified", `interface Work{fn work<R>(self:Self,n:i64,f:fn(i64)->R)->R};struct Box{value:i64};impl Work for Box{fn work<R>(self:Self,n:i64,f:fn(i64)->R)->R{f(self.value+n)}};fn main(){box:=Box{value:5_i64};task:=spawn Work.work<i64>(box,7_i64,fn(n){n+1_i64});print(task.value()!)}`, "13\n"},
		{"named_impl", `interface Work{fn work(self:Self,n:i64)->i64};struct Box{value:i64};Chosen=impl Work for Box{fn work(self:Self,n:i64)->i64{self.value+n}};fn main(){box:=Box{value:5_i64};task:=spawn Chosen.work(box,7_i64);print(task.value()!)}`, "12\n"},
		{"bound_value", `struct Box{value:i64};methods Box{fn work(self:Self,n:i64)->i64{self.value+n}};fn main(){box:=Box{value:5_i64};work:=box.work;task:=spawn work(7_i64);print(task.value()!)}`, "12\n"},
		{"void", `struct Box{gate:Channel bool};methods Box{fn work(self:Self)->void{self.gate.send(true)}};fn main(){gate:Channel bool:=Channel.new(1);box:=Box{gate:gate};task:=spawn box.work();task.value()!;print(gate.receive() or {false})}`, "true\n"},
		{"returned_function", `struct Box{value:i64};methods Box{fn work(self:Self,n:i64)->fn(i64)->i64{offset:=self.value+n;return fn(m:i64)->i64{m+offset}}};fn main(){box:=Box{value:5_i64};task:=spawn box.work(7_i64);f:=task.value()!;print(f(3_i64))}`, "15\n"},
		{"self_result", `struct Box{value:i64};methods Box{fn keep(self:Self)->Self{self}};fn main(){box:=Box{value:5_i64};task:=spawn box.keep();alias:=task.value()!;alias.value=9_i64;print(box.value)}`, "9\n"},
		{"raised_error", `struct Box;methods Box{fn work(self:Self)->i64{raise "failed"}};fn main(){task:=spawn Box.work();print(task.value() match{case _:Error=>"failed",case _=>"wrong"});print(task.value() match{case _:Error=>"failed",case _=>"wrong"})}`, "failed\nfailed\n"},
		{"caller_failure", `struct Box;methods Box{fn work(self:Self,n:i64)->void{print("wrong")}};fn argument()->i64{raise "argument"};fn main(){do{task:=spawn Box.work(argument());print("wrong")}rescue{case _:Error=>print("argument")}}`, "argument\n"},
	})
}

func TestSpawnCallerCapturesAndArgumentOrder(t *testing.T) {
	source := `struct Box{gate:Channel bool,value:i64}
 methods Box{fn work<R>(self:Self,n:i64,f:fn(i64)->R)->R{self.gate.receive();print("body");f(self.value+n)}}
 fn receiver(box:Box)->Box{print("receiver");box}
 fn argument()->i64{print("argument");7_i64}
 fn main(){
 gate:Channel bool:=Channel.new(0);box:=Box{gate:gate,value:5_i64};offset:=3_i64
 task:=spawn receiver(box).work<i64>(argument(),fn(n){n+offset})
 print("submitted");box.value=8_i64;offset=9_i64;gate.send(true)
 print(task.value()!);print(task.value()!)
 }`
	runCallbackUsageCases(t, []callbackUsageCase{{"caller_order", source, "receiver\nargument\nsubmitted\nbody\n24\n24\n"}})
}

func TestSpawnCallableSelectionPrecedesArgumentMutation(t *testing.T) {
	source := `struct Box{work:fn(i64)->i64}
 fn main(){
 box:=Box{work:fn(n:i64)->i64{n+5_i64}}
 argument:=fn()->i64{box.work=fn(n:i64)->i64{n+100_i64};7_i64}
 task:=spawn box.work(argument())
 print(task.value()!);print(box.work(7_i64))
 }`
	runCallbackUsageCases(t, []callbackUsageCase{{"selected_field", source, "12\n107\n"}})
}

func TestSpawnCallContracts(t *testing.T) {
	for _, source := range []string{
		`struct Box;methods Box{fn work(self:Self,n:i64)->i64{n}};fn main(){task:=spawn Box.work("wrong")}`,
		`struct Box;methods Box{fn work(self:Self,n:i64)->i64{n}};fn main(){task:=spawn Box.work<i64>(7_i64)}`,
		`struct Box;methods Box{fn apply(self:Self,n:i64)->i64{n}};fn main(){task:=spawn Box(7_i64)}`,
		`struct Box{work:fn(i64)->i64};fn main(){box:=Box{work:fn(n:i64)->i64{n}};task:=spawn box.work<String>(7_i64)}`,
	} {
		if _, err := compileSource("spawn_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid spawn contract: %v", err)
		}
	}
}

func TestSpawnImportedValuesAndCapturedProofs(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"producer.able": `package producer
interface Work{fn work(self:Self,n:i64)->i64}
struct Box
private impl Work for Box{fn work(self:Self,n:i64)->i64{n+10_i64}}
fn make()->Work{Box}
worker:fn(i64)->i64:=fn(n:i64)->i64{n+20_i64}`,
		"main.able": `import collisions.producer
import collisions.producer.{Work,Box,make}
impl Work for Box{fn work(self:Self,n:i64)->i64{n+1000_i64}}
fn main(){view:=make();first:=spawn view.work(7_i64);second:=spawn producer.worker(7_i64);print(first.value()!);print(second.value()!)}`,
	})
	runImplementationEntry(t, entry, "17\n27\n")
}

func TestSpawnMethodCancellation(t *testing.T) {
	source := `struct Box{started:Channel bool,gate:Channel bool}
 methods Box{fn work(self:Self)->i64{self.started.send(true);self.gate.receive();9_i64}}
 fn main(){
 started:Channel bool:=Channel.new(1);gate:Channel bool:=Channel.new(0)
 box:=Box{started:started,gate:gate};task:=spawn box.work();started.receive()
 task.cancel();task.cancel()
 print(task.status() match{case Cancelled=>true,case _=>false})
 print(task.value() match{case _:Error=>true,case _=>false})
 }`
	runCallbackUsageCases(t, []callbackUsageCase{{"cancel_method", source, "true\ntrue\n"}})
}

func TestSpawnCallSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_24_spawn_callable_targets/main.able", "13\n13\nmapped\n12\n14\n12\n12\n13\n15\n17\ntrue\n12\n107\n6\n")
}
