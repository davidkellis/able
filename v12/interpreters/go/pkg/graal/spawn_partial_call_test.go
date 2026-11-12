package graal

import (
	"strings"
	"testing"
)

func TestSpawnPartialCallResults(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"function", `fn add(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn add(5_i64);f:=task.value()!;print(f(7_i64))}`, "12\n"},
		{"generic", `fn choose<T>(x:T,y:T)->T{x};fn main(){task:=spawn choose<String>("kept");f:=task.value()!;print(f("other"))}`, "kept\n"},
		{"method", `struct Box{value:i64};methods Box{fn add(self:Self,x:i64,y:i64)->i64{self.value+x+y}};fn main(){box:=Box{value:3_i64};task:=spawn box.add(4_i64);f:=task.value()!;print(f(5_i64))}`, "12\n"},
		{"placeholder", `fn add(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn add(@,7_i64);f:=task.value()!;print(f(5_i64))}`, "12\n"},
		{"method_placeholder", `struct Box{value:i64};methods Box{fn add(self:Self,x:i64,y:i64)->i64{self.value+x+y}};fn main(){box:=Box{value:3_i64};task:=spawn box.add(@,4_i64);f:=task.value()!;print(f(5_i64))}`, "12\n"},
		{"function_value", `fn add(x:i64,y:i64)->i64{x+y};fn main(){work:=add;task:=spawn work(5_i64);f:=task.value()!;print(f(7_i64))}`, "12\n"},
		{"no_arguments", `fn add(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn add();f:=task.value()!;print(f(5_i64,7_i64))}`, "12\n"},
		{"result_context", `fn choose<T>(x:i64,y:T)->T{y};fn main(){task:Future (fn(String)->String):=spawn choose(5_i64);f:=task.value()!;print(f("context"))}`, "context\n"},
		{"nullable_complete", `fn work(x:i64,note:?String)->String{note or {"none"}};fn main(){task:=spawn work(5_i64);print(task.value()!)}`, "none\n"},
		{"complete_overload", `fn choose(x:i64)->i64{x+7_i64};fn choose(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn choose(5_i64);print(task.value()!)}`, "12\n"},
		{"void_callable", `struct Box{value:i64};fn set(box:Box,n:i64)->void{box.value=n};fn main(){box:=Box{value:0_i64};task:=spawn set(box);f:=task.value()!;f(7_i64);print(box.value)}`, "7\n"},
		{"future_callable", `fn add(x:i64,y:i64)->Future i64{spawn {x+y}};fn main(){task:=spawn add(5_i64);f:=task.value()!;next:=f(7_i64);print(next.value()!)}`, "12\n"},
		{"apply", `interface Apply A R{fn apply(self:Self,x:A,y:A)->R};struct Box{value:i64};impl Apply i64 i64 for Box{fn apply(self:Self,x:i64,y:i64)->i64{self.value+x+y}};fn main(){box:=Box{value:3_i64};task:=spawn box(4_i64);f:=task.value()!;print(f(5_i64))}`, "12\n"},
		{"generic_method", `struct Box{value:i64};methods Box{fn work<R>(self:Self,n:i64,f:fn(i64)->R)->R{f(self.value+n)}};fn main(){box:=Box{value:3_i64};task:=spawn box.work<String>(4_i64);f:=task.value()!;print(f(fn(n){"mapped"}))}`, "mapped\n"},
		{"interface", `interface Work{fn work(self:Self,x:i64,y:i64)->i64};struct Box{value:i64};impl Work for Box{fn work(self:Self,x:i64,y:i64)->i64{self.value+x+y}};fn main(){box:Work:=Box{value:3_i64};task:=spawn box.work(4_i64);f:=task.value()!;print(f(5_i64))}`, "12\n"},
		{"callable_field", `struct Box{work:fn(i64,i64)->i64};fn main(){box:=Box{work:fn(x:i64,y:i64)->i64{x+y}};task:=spawn box.work(5_i64);f:=task.value()!;print(f(7_i64))}`, "12\n"},
		{"callback_placeholder", `fn work(n:i64,f:fn(i64)->i64)->i64{f(n)};fn main(){task:=spawn work(5_i64,@+7_i64);print(task.value()!)}`, "12\n"},
	})
}

func TestSpawnPartialPreservesAliasesAndMemoization(t *testing.T) {
	source := `struct Counter{calls:i64,value:i64}
 methods Counter{fn work(self:Self,x:i64,y:i64)->i64{self.calls+=1_i64;self.value+x+y}}
 fn main(){
 counter:=Counter{calls:0_i64,value:3_i64};task:=spawn counter.work(4_i64)
 f:=task.value()!;print(counter.calls);counter.value=10_i64
 print(f(5_i64));print(counter.calls)
 again:=task.value()!;print(counter.calls);print(again(6_i64));print(counter.calls)
 }`
	runCallbackUsageCases(t, []callbackUsageCase{{"alias_memoization", source, "0\n19\n1\n1\n20\n2\n"}})
}

func TestSpawnPartialResultContracts(t *testing.T) {
	for _, source := range []string{
		`fn add(x:i64,y:i64)->i64{x+y};fn bad()->Future i64{spawn add(5_i64)};fn main(){bad()}`,
		`fn add(x:i64,y:i64)->i64{x+y};fn bad()->Future (fn(String)->String){spawn add(5_i64)};fn main(){bad()}`,
		`fn add(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn add("wrong")}`,
		`fn add(x:i64,y:i64)->i64{x+y};fn main(){task:=spawn add<i64>(5_i64)}`,
	} {
		if _, err := compileSource("spawn_partial_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid partial result contract: %v", err)
		}
	}
}
