package graal

import (
	"strings"
	"testing"
)

const genericIdentityApply = `interface Apply{fn apply<T>(self:Self,item:T)->T}
struct Identity
impl Apply for Identity{fn apply<T>(self:Self,item:T)->T{item}}
`

func TestGenericApplySharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_04_generic_apply/main.able", "7\nok\n13\n17\n")
}

func TestGenericApplyCalls(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"identity", genericIdentityApply + `fn main(){id:=Identity;print(id(7_i64));print(id("ok"));print(id<i64>(13_i64));print(id<bool>(false))}`, "7\nok\n13\nfalse\n"},
		{"inherent", `struct Identity;methods Identity{fn apply<T>(self:Self,item:T)->T{item}};fn main(){id:=Identity;print(id(7_i64))}`, "7\n"},
		{"spawn", genericIdentityApply + `fn main(){id:=Identity;task:=spawn id(7_i64);print(task.value()!);other:=spawn id<String>("ok");print(other.value()!)}`, "7\nok\n"},
		{"view", genericIdentityApply + `fn main(){id:Apply:=Identity;print(id(7_i64));print(id<String>("ok"));task:=spawn id(13_i64);print(task.value()!)}`, "7\nok\n13\n"},
		{"default", `interface Apply{fn apply<T>(self:Self,item:T)->T{item}};struct Identity;impl Apply for Identity{};fn main(){id:Apply:=Identity;print(id(7_i64));print(id("ok"))}`, "7\nok\n"},
		{"protocol", genericIdentityApply + `interface Noise{fn apply<T>(self:Self,item:T)->String};impl Noise for Identity{fn apply<T>(self:Self,item:T)->String{"noise"}};fn main(){id:=Identity;print(id(7_i64));print(id<String>("ok"))}`, "7\nok\n"},
		{"self", `interface Apply{fn apply(self:Self,other:Self)->Self};struct Box{value:i64};impl Apply for Box{fn apply(self:Self,other:Self)->Self{Box{value:self.value+other.value}}};fn main(){box:=Box{value:7_i64};print(box(Box{value:13_i64}).value);task:=spawn box(Box{value:17_i64});print(task.value()!.value)}`, "20\n24\n"},
	})
}

func TestGenericApplyContext(t *testing.T) {
	const runner = `interface Apply{fn apply<T,R>(self:Self,item:T,callback:T->R)->R}
struct Runner
impl Apply for Runner{fn apply<T,R>(self:Self,item:T,callback:T->R)->R{callback(item)}}
`
	runCallbackUsageCases(t, []callbackUsageCase{
		{"callback", runner + `fn main(){runner:=Runner;print(runner(7_i64,fn(n){n+1_i64}));task:=spawn runner(13_i64,fn(n){n+2_i64});print(task.value()!)}`, "8\n15\n"},
		{"forwarded", runner + `fn relay(runner:Runner,callback){runner(7_i64,callback)};fn main(){print(relay(Runner,fn(n){n+1_i64}))}`, "8\n"},
		{"partial", `interface Apply{fn apply<T>(self:Self,first:T,second:T)->T};struct Second;impl Apply for Second{fn apply<T>(self:Self,first:T,second:T)->T{second}};fn main(){second:=Second;rest:=second<i64>(7_i64);print(rest(13_i64));task:=spawn second<i64>(17_i64);more:=task.value()!;print(more(19_i64))}`, "13\n19\n"},
		{"result", `interface Apply{fn apply<T>(self:Self)->Array T};struct Empty;impl Apply for Empty{fn apply<T>(self:Self)->Array T{[]}};fn main(){empty:=Empty;values:Array i64:=empty();print(values.length);task:Future(Array String):=spawn empty();print(task.value()!.length)}`, "0\n0\n"},
		{"nullable", `interface Apply{fn apply<T>(self:Self,first:T,second:?T)->T};struct First;impl Apply for First{fn apply<T>(self:Self,first:T,second:?T)->T{second or{first}}};fn main(){first:=First;print(first(7_i64));print(first<String>("first","second"));rest:=first<i64>();print(rest(13_i64,nil))}`, "7\nsecond\n13\n"},
		{"bounds", `interface Read{fn read(self:Self)->i64};struct Item{value:i64};impl Read for Item{fn read(self:Self)->i64{self.value}};interface Apply{fn apply<T:Read>(self:Self,item:T)->i64};struct Reader;impl Apply for Reader{fn apply<T:Read>(self:Self,item:T)->i64{item.read()}};fn main(){reader:Apply:=Reader;print(reader(Item{value:7_i64}));task:=spawn reader(Item{value:13_i64});print(task.value()!)}`, "7\n13\n"},
	})
}

func TestGenericApplySpawnPreparation(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"order", `interface Apply{fn apply<T>(self:Self,item:T)->T};struct Identity;gate:Channel i32:=Channel.new(0);impl Apply for Identity{fn apply<T>(self:Self,item:T)->T{gate.receive();print("body");item}};fn callee()->Identity{print("callee");Identity};fn argument()->i64{print("argument");7_i64};fn main(){task:=spawn callee()(argument());print("submitted");gate.send(1);print(task.value()!)}`, "callee\nargument\nsubmitted\nbody\n7\n"},
		{"failure", genericIdentityApply + `fn argument()->i64{print("argument");raise "failed"};fn main(){id:=Identity;do{task:=spawn id(argument());print("wrong")}rescue{case _:Error=>print("caller")}}`, "argument\ncaller\n"},
		{"future", genericIdentityApply + `fn main(){gate:Channel i32:=Channel.new(0);inner:Future i64:=spawn do{gate.receive();7_i64};id:=Identity;outer:Future(Future i64):=spawn id<Future i64>(inner);saved:Future i64:=outer.value()!;print(saved.status() match{case Pending=>true,case _=>false});gate.send(1);print(saved.value()!)}`, "true\n7\n"},
	})
}

func TestGenericApplyRejectsInvalidContracts(t *testing.T) {
	for _, source := range []string{
		genericIdentityApply + `fn main(){id:=Identity;id<i64>("wrong")}`,
		genericIdentityApply + `fn main(){id:=Identity;id<i64,String>(7_i64)}`,
		genericIdentityApply + `fn main(){id:=Identity;id<i64>(7_i64);id<String>(13_i64)}`,
		genericIdentityApply + `fn main(){id:=Identity;spawn id<i64>("wrong")}`,
		`interface Apply{fn apply(self:Self,other:Self)->Self};struct Box;impl Apply for Box{fn apply(self:Self,other:Self)->Self{other}};fn main(){box:Apply:=Box;box(Box)}`,
	} {
		if _, err := compileSource("generic_apply_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid Apply contract: %v", err)
		}
	}
}
