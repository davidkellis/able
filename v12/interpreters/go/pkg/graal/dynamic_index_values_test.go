package graal

import (
	"strconv"
	"testing"
)

func dynamicIndexProgram(name, producer, body string) string {
	consumer := "fn run()->i64 {dynimport index." + name + ".producer.{make};" + body + ";0_i64}"
	return "fn main(){p:=dyn.def_package(" + strconv.Quote("index."+name+".producer") + ")!;p.def(" + strconv.Quote(producer) + ")!;q:=dyn.def_package(" + strconv.Quote("index."+name+".consumer") + ")!;q.def(" + strconv.Quote(consumer) + ")!;dynimport index." + name + ".consumer.{run};run()}"
}

func TestDynamicIndexValuesPreserveArraySnapshots(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("snapshots", `fn make()->Array i64 {[3_i64,5_i64]}`, `
 values:=make();saved:=values
 print(values[0]);print(values[1]+2_i64)
 print(values[-1] or {11_i64})
 print(values[99] or {err=>print(err.message());13_i64})
 p:=dyn.package("index.snapshots.producer") or {err=>raise err}
 p.def("fn make()->Array String {[\"new\"]}") or {err=>raise err}
 fresh:=make();print(fresh[0]);print(saved[1])
 print(saved[0] match {case _:i64=>true,case _=>false})`)
	want := "3\n7\n11\nindex 99 out of bounds for length 2\n13\nnew\n5\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_array_snapshots.able", source)); got != want {
		t.Fatalf("dynamic array reads: %q, want %q", got, want)
	}
}

func TestDynamicIndexUsesNominalProtocol(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("nominal", `
 interface Index K V {fn get(self:Self,key:K)->!V}
 struct Missing;impl Error for Missing {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
 struct Rack {item:u8}
 impl Index u8 u8 for Rack {fn get(self:Self,key:u8)->!u8 {print("get");if key==3_u8 {raise Missing};if key==1_u8 {self.item} else {Missing}}}
 methods Rack {fn get(self:Self,key:u8)->String {"wrong"}}
 fn make()->Rack {Rack{item:7_u8}}`, `
 value:=make();print(value[1_u8]);print(value[1_u8] match {case _:u8=>true,case _=>false})
 print(value[2_u8] or {err=>"handled:"+err.message()});do {print(value[3_u8] or {9_u8})} rescue {case _:Error=>print("getter raised")}`)
	want := "get\n7\nget\ntrue\nget\nhandled:missing\nget\ngetter raised\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_nominal_index.able", source)); got != want {
		t.Fatalf("dynamic nominal Index: %q, want %q", got, want)
	}
}

func TestDynamicIndexViewsFollowFieldsAndFutures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("nested", `
 struct Envelope {items:Array i64}
 fn make()->!Envelope {Envelope{items:[17_i64]}}
 fn later()->Future (Array i64) {spawn {[29_i64]}}`, `
 value:=make();print((value or {err=>raise err}).items[0])
 dynimport index.nested.producer.{later}
 task:=later();print(task.value()!![0]);print(task.value()!![0])`)
	if got := runJar(t, graalJava(t), compileJar(t, "open_nested_index.able", source)); got != "17\n29\n29\n" {
		t.Fatalf("nested dynamic Index views: %q", got)
	}
}

func TestDynamicIndexOfFutureKeepsHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 fn make()->Array (Future i64) {[spawn {gate.receive();31_i64}]}
 fn release()->void {gate.send(1)}`, `
 dynimport index.future.producer.{release}
 tasks:=make();task:=tasks[0] or {err=>raise err};print("stored");release()
 print(task.value()!!+1_i64);handle:Future i64:=task;print(handle.value())`)
	if got := runJar(t, graalJava(t), compileJar(t, "open_future_elements.able", source)); got != "stored\n32\n31\n" {
		t.Fatalf("indexed Future handle: %q", got)
	}
}

func TestDynamicIndexEvaluatesReceiverAndKeyOnce(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("order", `struct KeyFailure;impl Error for KeyFailure {fn message(self:Self)->String {"key"};fn cause(self:Self)->?Error {nil}};fn bad()->i64 {print("bad key");raise KeyFailure};fn make()->Array i64 {[41_i64]}`, `
 fn receiver(){print("receiver");value:=make();value}
 fn key()->i64 {print("key");0_i64}
 print(100_i64+(receiver()[key()] or {err=>raise err}))
 dynimport index.order.producer.{bad}
 do {print(receiver()[bad()] or {999_i64})} rescue {case _:Error=>print("key raised")}
 p:=dyn.package("index.order.producer") or {err=>raise err}
 p.def("fn make()->bool {false}") or {err=>raise err}
 do {print(receiver()[key()])} rescue {case _:Error=>print("not indexable")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_order.able", source)); got != "receiver\nkey\n141\nreceiver\nbad key\nkey raised\nreceiver\nkey\nnot indexable\n" {
		t.Fatalf("dynamic indexing order: %q", got)
	}
}

func TestDynamicIndexLiteralKeysUseDeclaredContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("literals", `
 interface Index K V {fn get(self:Self,key:K)->!V}
 struct Tiny;impl Index u8 u8 for Tiny {fn get(self:Self,key:u8)->!u8 {print("get");key}}
 struct Wide;impl Index u128 u128 for Wide {fn get(self:Self,key:u128)->!u128 {key}}
 struct Single;impl Index f32 f32 for Single {fn get(self:Self,key:f32)->!f32 {key}}
 fn make()->Tiny {Tiny};fn wide()->Wide {Wide};fn single()->Single {Single}`, `
 value:=make();print(value[255]);print(value[255] match {case _:u8=>true,case _=>false})
 do {print(value[256])} rescue {case _:Error=>print("overflow")}
 stored:=255_i32;do {print(value[stored])} rescue {case _:Error=>print("no narrowing")}
 print(value[255_u8])
 dynimport index.literals.producer.{wide,single}
 big:=wide();print(big[340282366920938463463374607431768211455]);print(big[18446744073709551615])
 real:=single();print(real[16777217]==16777216_f32);print(real[7] match {case _:f32=>true,case _=>false})`)
	want := "get\n255\nget\ntrue\noverflow\nno narrowing\nget\n255\n340282366920938463463374607431768211455\n18446744073709551615\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_literals.able", source)); got != want {
		t.Fatalf("dynamic Index literal context: %q, want %q", got, want)
	}
}

func TestDynamicOpaqueOutcomesHandleReturnedValuesOnly(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("outcomes", `
 struct Missing;impl Error for Missing {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
 fn make()->!i64 {Missing};fn absent()->?i64 {nil};fn false_value()->bool {false}
 fn raised()->i64 {raise Missing};fn result()->!i64 {Missing};fn later()->Future !i64 {spawn result()}`, `
 value:=make();print(value or {err=>"handled:"+err.message()})
 dynimport index.outcomes.producer.{absent,false_value,raised,later}
 missing:=absent();print(missing or {41_i64});boolean:=false_value();print(boolean or {true})
 do {print(raised() or {73_i64})} rescue {case _:Error=>print("raised")}
 task:=later();print(task.value() or {err=>"future:"+err.message()})
 fn propagate()->!i64 {dynimport index.outcomes.producer.{make};value:=make();value!}
 print(propagate() or {err=>"prop:"+err.message()})`)
	want := "handled:missing\n41\nfalse\nraised\nfuture:missing\nprop:missing\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_outcomes.able", source)); got != want {
		t.Fatalf("opaque outcomes: %q, want %q", got, want)
	}
}

func TestDynamicIndexInsideZeroAndNonzeroLoops(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("loops", `fn make()->Array i64 {[3_i64,5_i64]}`, `
 fn total(count:i64)->i64 {
  values:=make();sum:i64:=0_i64;index:=0_i64
  while index < count {sum+=(values[index .& 1_i64] or {err=>raise err});index+=1_i64}
  sum
 }
 print(total(0_i64));print(total(1_i64));print(total(2_i64));print(total(7_i64))
 value:=make();for index in 0..3 {print(value[index .& 1] or {err=>raise err})}`)
	want := "0\n3\n8\n27\n3\n5\n3\n5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_loops.able", source)); got != want {
		t.Fatalf("dynamic indexing in loops: %q, want %q", got, want)
	}
}
