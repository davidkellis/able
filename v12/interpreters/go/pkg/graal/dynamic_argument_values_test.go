package graal

import "testing"

func TestDynamicNativeArgumentsPreserveNullableFuture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {task:Future i64}
 fn make()->Holder {Holder{task:spawn{gate.receive();7_i64}}}
 fn finish(task:?Future i64)->i64 {
   handle:Future i64:=task or {err=>raise err}
   print(handle.status() match {case Pending=>"pending",case _=>"wrong"})
   gate.send(1);handle.value() or {err=>raise err}}`, `
 dynimport index.argument_future.producer.{finish}
 holder:=make();result:=holder?.task;print(finish(result))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_future.able", source)); got != "pending\n7\n" {
		t.Fatalf("nullable Future argument: %q", got)
	}
}

func TestDynamicNativeArgumentsObserveFuturesForRequiredOutcomes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_future_outcome", `
 struct Holder {task:Future i64}
 fn result()->i64 {7_i64}
 fn make()->Holder {Holder{task:spawn result()}}
 fn optional(value:?i64)->i64 {value or {0_i64}}
 fn result_value(value:!i64)->i64 {value or {err=>raise err}}`, `
 dynimport index.argument_future_outcome.producer.{optional,result_value}
 holder:=make();print(optional(holder.task.value()!!));print(result_value(holder.task.value()))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_future_outcome.able", source)); got != "7\n7\n" {
		t.Fatalf("required outcome Future values: %q", got)
	}
}

func TestDynamicNativeArgumentsRetainInnerFutureHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_nested_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {task:Future (Future i64)}
 fn inner()->Future i64 {spawn{gate.receive();7_i64}}
 fn make()->Holder {Holder{task:spawn inner()}}
 fn finish(task:?Future i64)->i64 {
   handle:Future i64:=task or {err=>raise err}
   print(handle.status() match {case Pending=>"pending",case _=>"wrong"})
   gate.send(1);handle.value() or {err=>raise err}}`, `
 dynimport index.argument_nested_future.producer.{finish}
 holder:=make();print(finish(holder.task.value()!!))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_nested_future.able", source)); got != "pending\n7\n" {
		t.Fatalf("nested Future argument handles: %q", got)
	}
}

func TestDynamicNativeArgumentsPreserveNominalArrayAndCallableAliases(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_aliases", `
 struct Box {value:i64}
 struct Holder {box:Box,items:Array i64,callback:i64->i64}
 fn make()->Holder {Holder{box:Box{value:9_i64},items:[5_i64],callback:fn(n:i64)->i64{n+3_i64}}}
 fn update(box:Box,items:Array i64,callback:i64->i64)->i64 {
   box.value+=1_i64;items[0]+=2_i64;callback(box.value+(items[0] or {err=>raise err}))}`, `
 dynimport index.argument_aliases.producer.{update}
 holder:=make();print(update(holder.box,holder.items,holder.callback))
 print(holder.box.value);print(holder.items[0])`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_aliases.able", source)); got != "20\n10\n7\n" {
		t.Fatalf("native argument aliases: %q", got)
	}
}

func TestDynamicNativeArgumentsKeepOptionalAndResultValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_outcomes", `
 struct Missing {}
 impl Error for Missing {fn message(self:Self)->String{"missing"};fn cause(self:Self)->?Error{nil}}
 struct Holder {optional:?i64,result:!i64}
 fn make()->Holder {Holder{optional:nil,result:Missing{}}}
 fn optional(value:?i64)->i64 {value or {11_i64}}
 fn result(value:!i64)->String {value match {case _:Error=>"error",case _:i64=>"value"}}`, `
 dynimport index.argument_outcomes.producer.{optional,result}
 holder:=make();print(optional(holder.optional));print(result(holder.result))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_outcomes.able", source)); got != "11\nerror\n" {
		t.Fatalf("optional/result arguments: %q", got)
	}
}

func TestDynamicNativeArgumentsKeepConversionOrderAcrossLanes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_order", `
 struct Stop {label:String}
 impl Error for Stop {fn message(self:Self)->String{self.label};fn cause(self:Self)->?Error{nil}}
 struct Holder {first:Future i64,second:Future i64}
 fn failed(label:String)->i64 {raise Stop{label};0_i64}
 fn make()->Holder {Holder{first:spawn failed("first"),second:spawn failed("second")}}
 fn take(first:i64,second:i64)->i64 {print("wrong body");first+second}`, `
 dynimport index.argument_order.producer.{take}
 holder:=make()
 do {take(holder.first.value()!!,holder.second.value()!!)} rescue {case err:Error=>print(err.message())}`)
	// A failure in the first encoded value must precede the later native
	// Future observation. Both argument expressions have already run.
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_order.able", source)); got != "first\n" {
		t.Fatalf("mixed argument conversion order: %q", got)
	}
}

func TestDynamicNativeArgumentsAdoptOnlyLiteralContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("argument.literals")!
 p.def("fn small(value:u8)->u8 {value};fn single(value:f32)->f32 {value}")!
 dynimport argument.literals.{small,single}
 print(small(255));print(single(16777217))
 do {small(256)} rescue {case _:Error=>print("range")}
 stored:=7_i32
 do {small(stored)} rescue {case _:Error=>print("stored width")}
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_literals.able", source)); got != "255\n16777216.0\nrange\nstored width\n" {
		t.Fatalf("literal argument contexts: %q", got)
	}
}

func TestDynamicNativeArgumentsAcceptStaticArrayAndCallback(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("argument.static_values")!
 p.def("fn update(values:Array i64,callback:i64->i64)->i64 {values[0]+=1_i64;callback(values[0] or {err=>raise err})}")!
 dynimport argument.static_values.{update}
 values: Array i64:=[3_i64]
 callback:=fn(n:i64)->i64 {n+4_i64}
 print(update(values,callback));print(values[0])
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_static.able", source)); got != "8\n4\n" {
		t.Fatalf("static argument values: %q", got)
	}
}

func TestDynamicNativeArgumentsPreserveStaticFutureHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.kernel.{Channel}
fn main() {
 p:=dyn.def_package("argument.static_future")!
 p.def("fn finish(task:?Future i64,release:()->void)->i64 {handle:Future i64:=task or {err=>raise err};print(handle.status() match {case Pending=>\"pending\",case _=>\"wrong\"});release();handle.value() or {err=>raise err}}")!
 dynimport argument.static_future.{finish}
 gate:Channel i32:=Channel.new(0)
 task:Future i64:=spawn{gate.receive();7_i64}
 release:=fn()->void{gate.send(1)}
 print(finish(task,release))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_static_future.able", source)); got != "pending\n7\n" {
		t.Fatalf("static Future handle argument: %q", got)
	}
}

func TestDynamicNativeArgumentsPreserveNestedCallResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_nested", `
 struct Box {value:i64}
 fn make()->Box {Box{value:7_i64}}
 fn consume(box:Box)->i64 {box.value+2_i64}`, `
 dynimport index.argument_nested.producer.{consume}
 print(consume(make()))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_nested.able", source)); got != "9\n" {
		t.Fatalf("nested dynamic argument result: %q", got)
	}
}

func TestDynamicNativeArgumentsForSourceBackedFunctions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := writeReexportPackage(t, map[string]string{
		"producer.able": `package producer
struct Box {value:i64}
struct Stop {}
impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
fn make()->Box {Box{value:7_i64}}
fn consume(box:Box)->i64 {box.value+2_i64}
fn small(value:u8)->u8 {value}
fn stop(){raise Stop{}}
fn integer(value:i64)->i64 {value}`,
		"main.able": `fn main(){
dynimport collisions.producer.{make,consume,small,stop,integer}
print(consume(make()));print(small(255))
do {small(256)} rescue {case _:Error=>print("range")}
do {integer(stop())} rescue {case err:Error=>print(err.message())}
}`,
	})
	runImplementationEntry(t, entry, "9\n255\nrange\nstop\n")
}

func TestDynamicNativeArgumentsCheckCompleteCallableSignatures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_callable", `
 struct Holder {good:i64->i64,bad:String->i64}
 fn make()->Holder {Holder{good:fn(n:i64)->i64{n+1_i64},bad:fn(s:String)->i64{99_i64}}}
 fn consume(callback:i64->i64)->i64 {callback(7_i64)}`, `
 dynimport index.argument_callable.producer.{consume}
 holder:=make();print(consume(holder.good))
 do {consume(holder.bad)} rescue {case _:Error=>print("signature rejected")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_callable.able", source)); got != "8\nsignature rejected\n" {
		t.Fatalf("complete callable argument signatures: %q", got)
	}
}

func TestDynamicNativeArgumentsEvaluateAllArgumentsBeforeConversion(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_effects", `
 struct Holder {first:String,second:i64}
 fn make()->Holder {Holder{first:"wrong",second:7_i64}}
 fn first()->String {print("first");"wrong"}
 fn second()->i64 {print("second");7_i64}
 fn consume(first:i64,second:i64)->i64 {print("wrong body");first+second}`, `
 dynimport index.argument_effects.producer.{consume,first,second}
 holder:=make()
 do {consume(first(),second())} rescue {case _:Error=>print("converted after arguments")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_effects.able", source)); got != "first\nsecond\nconverted after arguments\n" {
		t.Fatalf("argument effects before conversion: %q", got)
	}
}

func TestDynamicNativeArgumentsRejectWrongWidthsAndShapes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_checks", `
 struct Box {value:i64}
 struct Holder {small:i32,text:String,wide:i64}
 fn make()->Holder {Holder{small:7_i32,text:"wrong",wide:9_i64}}
 fn small(value:u8)->u8 {print("wrong body");value}
 fn box(value:Box)->i64 {print("wrong body");value.value}
 fn wide(value:i64)->i64 {value}`, `
 dynimport index.argument_checks.producer.{small,box,wide}
 holder:=make();print(wide(holder.small))
 do {small(holder.small)} rescue {case _:Error=>print("no narrowing")}
 do {box(holder.text)} rescue {case _:Error=>print("wrong nominal")}
 do {small(holder.wide)} rescue {case _:Error=>print("no narrowing wide")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_checks.able", source)); got != "7\nno narrowing\nwrong nominal\nno narrowing wide\n" {
		t.Fatalf("checked native arguments: %q", got)
	}
}

func TestDynamicNativeArgumentsRelinkOnReplacement(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("argument_replace", `
 struct Holder {value:i64}
 fn make()->Holder {Holder{value:7_i64}}
 fn consume(value:?i64)->i64 {(value or {0_i64})+1_i64}`, `
 dynimport index.argument_replace.producer.{consume}
 holder:=make();print(consume(holder.value))
 p:=dyn.package("index.argument_replace.producer") or {err=>raise err}
 p.def("fn consume(value:String)->i64 {99_i64}") or {err=>raise err}
 do {print(consume(holder.value))} rescue {case _:Error=>print("replacement rejected")}
 p.def("fn consume(value:?i64)->i64 {(value or {0_i64})+2_i64}") or {err=>raise err}
 print(consume(holder.value))`)
	if got := runJar(t, graalJava(t), compileJar(t, "native_argument_replace.able", source)); got != "8\nreplacement rejected\n9\n" {
		t.Fatalf("argument decoder replacement: %q", got)
	}
}
