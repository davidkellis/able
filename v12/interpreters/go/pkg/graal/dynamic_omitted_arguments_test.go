package graal

import "testing"

func TestDynamicNamedCallsOmitFinalNullableArgument(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("omission.scalars")!
 p.def("fn value(n:i64,extra:?i64)->i64 {n+(extra or {7_i64})};fn text(tag:?String)->String {tag or {\"none\"}};fn wide(n:u128,extra:?i64)->u128 {n};fn single(n:f32,extra:?i64)->f32 {n}")!
 dynimport omission.scalars.{value,text,wide,single}
 print(value(5));print(value(5,9));print(text());print(text("explicit"))
 print(wide(18446744073709551616_u128));print(single(1.5_f32))
}`
	want := "12\n14\nnone\nexplicit\n18446744073709551616\n1.5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_scalars.able", source)); got != want {
		t.Fatalf("omitted scalar arguments: %q, want %q", got, want)
	}
}

func TestDynamicNamedOmittedArgumentsKeepNativeAliases(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("omitted_aliases", `
 struct Box {value:i64}
 struct Holder {box:Box,items:Array i64,callback:i64->i64}
 fn make()->Holder {Holder{box:Box{value:7_i64},items:[3_i64],callback:fn(n:i64)->i64{n+4_i64}}}
 fn box(value:Box,other:?Box)->i64 {value.value+=1_i64;(other or {value}).value}
 fn array(value:Array i64,other:?Array i64)->i64 {value[0]+=2_i64;(other or {value})[0] or {err=>raise err}}
 fn callback(value:i64->i64,other:?(i64->i64))->i64 {(other or {value})(9_i64)}`, `
 dynimport index.omitted_aliases.producer.{box,array,callback}
 holder:=make();print(box(holder.box));print(array(holder.items));print(callback(holder.callback))
 print(holder.box.value);print(holder.items[0])`)
	want := "8\n5\n13\n8\n5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_aliases.able", source)); got != want {
		t.Fatalf("omitted native aliases: %q, want %q", got, want)
	}
}

func TestDynamicNamedOmittedArgumentsPreserveFutureHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("omitted_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {task:Future i64}
 fn make()->Holder {Holder{task:spawn {gate.receive();7_i64}}}
 fn finish(task:Future i64,other:?Future i64)->i64 {
   print(task.status() match {case Pending=>"pending",case _=>"wrong"})
   gate.send(1);(other or {task}).value() or {err=>raise err}}`, `
 dynimport index.omitted_future.producer.{finish}
 holder:=make();print(finish(holder.task))`)
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_future.able", source)); got != "pending\n7\n" {
		t.Fatalf("omitted Future argument: %q", got)
	}
}

func TestDynamicNamedOmittedArgumentsUseDeclaredNilLayouts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("omission.layouts")!
 p.def("type Maybe=?i64;union Choice = nil | String | i64;fn alias(value:Maybe)->i64 {value or {7_i64}};fn union_value(value:Choice)->String {value match {case nil=>\"nil\",case _:String=>\"text\",case _:i64=>\"integer\"}};fn result(value:!(?i64))->i64 {value match {case nil=>11_i64,case n:i64=>n,case err:Error=>{raise err}}}")!
 dynimport omission.layouts.{alias,union_value,result}
 print(alias());print(union_value());print(result());print(alias(9));print(union_value("explicit"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_layouts.able", source)); got != "7\nnil\n11\n9\ntext\n" {
		t.Fatalf("omitted native nil layouts: %q", got)
	}
}

func TestDynamicNamedOmittedArgumentsKeepResultContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("omitted_results", `
 struct Box {value:i64}
 struct Missing;impl Error for Missing {fn message(self:Self)->String{"missing"};fn cause(self:Self)->?Error{nil}}
 fn make(tag:?i64)->Box {Box{value:7_i64}}
 fn yes(tag:?i64)->bool {true}
 fn none(tag:?i64)->void {print("body")}
 fn failure(tag:?i64)->!i64 {Missing}`, `
 dynimport index.omitted_results.producer.{yes,none,failure}
 box:=make();print(box.value);if yes() {print("yes")}
 none();print(none());print(failure() or {err=>err.message()})
 print(3_i64+box.value)`)
	want := "7\nyes\nbody\nbody\nvoid\nmissing\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_results.able", source)); got != want {
		t.Fatalf("omitted result contexts: %q, want %q", got, want)
	}
}

func TestDynamicNamedOmittedArgumentsRelinkCompleteDeclarations(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("omission.replace")!
 p.def("fn value(n:i64,extra:?i64)->i64 {n+(extra or {7_i64})}")!
 dynimport omission.replace.{value}
 print(value(5_i64))
 p.def("fn value(n:i64,extra:!i64)->i64 {99_i64}")!
 partial:=value(5_i64);print(partial);print(partial(2_i64))
 p.def("fn value(n:i64,extra:?String)->String {extra or {\"new\"}}")!
 print(value(5_i64))
 p.def("fn value(n:i64,extra:?i64)->i64 {n+(extra or {9_i64})}")!
 print(value(5_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_replace.able", source)); got != "12\n<function>\n99\nnew\n14\n" {
		t.Fatalf("omitted declaration replacements: %q", got)
	}
}

func TestDynamicNamedOmittedArgumentsKeepArgumentChecks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("omission.checks")!
 p.def("fn narrow(n:u8,extra:?i64)->u8 {print(\"body\");n};fn optional(value:?i64)->i64 {n:=value or {0_i64};value=9_i64;n}")!
 dynimport omission.checks.{narrow,optional}
 print(narrow(255));do {narrow(256)} rescue {case _:Error=>print("range")}
 n:=7_i64;do {narrow(n)} rescue {case _:Error=>print("width")}
 print(optional());print(optional());print(optional(3))
}`
	want := "body\n255\nrange\nwidth\n0\n0\n3\n"
	if got := runJar(t, graalJava(t), compileJar(t, "omitted_dynamic_checks.able", source)); got != want {
		t.Fatalf("omitted checked arguments: %q, want %q", got, want)
	}
}

func TestDynamicNamedOmittedArgumentsForSourceBackedFunctions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := writeReexportPackage(t, map[string]string{
		"producer.able": `package producer
struct Box {value:i64}
fn make(extra:?i64)->Box {Box{value:extra or {7_i64}}}
fn consume(box:Box,extra:?i64)->i64 {box.value+(extra or {2_i64})}`,
		"main.able": `fn main(){
dynimport collisions.producer.{make,consume}
print(consume(make()));print(consume(make(9),3))
}`,
	})
	runImplementationEntry(t, entry, "9\n12\n")
}
