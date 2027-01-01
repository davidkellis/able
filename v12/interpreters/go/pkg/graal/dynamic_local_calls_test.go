package graal

import "testing"

func TestDynamicLocalCallsUpdateHelpersInsideSavedBodies(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_helper", `
 fn make()->i64 {0_i64}
 fn helper()->i64 {10_i64}
 fn add(a:i64,b:i64)->i64 {helper()+a+b}`, `
 dynimport index.local_helper.producer.{add}
 saved:=add(1_i64);print(saved(2_i64))
 p:=dyn.package("index.local_helper.producer")!
 p.def("fn helper()->i64 {100_i64}")!
 print(saved(2_i64));print(add(1_i64,2_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_helper.able", source)); got != "13\n103\n103\n" {
		t.Fatalf("live helper: %q", got)
	}
}

func TestDynamicLocalCallsPreservePrivateAccess(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_private", `
 fn make()->i64 {0_i64}
 private fn helper()->i64 {10_i64}
 fn add(a:i64,b:i64)->i64 {helper()+a+b}`, `
 dynimport index.local_private.producer.{add}
 saved:=add(1_i64)
 p:=dyn.package("index.local_private.producer")!
 p.def("private fn helper()->i64 {100_i64}")!
 print(saved(2_i64))
 do {dynimport index.local_private.producer.{helper};print(helper())} rescue {case _:Error=>print("private")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_private.able", source)); got != "103\nprivate\n" {
		t.Fatalf("private helper: %q", got)
	}
}

func TestDynamicLocalCallsUsePrivateNativeArgumentsAndDefaults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_arguments", `
 fn make()->Array i64 {[3_i64]}
 private fn read(items:Array i64,tag:?String)->i64 {items[0] or {err=>raise err}}
 fn bridge(items:Array i64,n:i64)->i64 {read(items)+n}`, `
 dynimport index.local_arguments.producer.{bridge}
 items:=make();saved:=bridge(items);print(saved(2_i64))
 p:=dyn.package("index.local_arguments.producer")!
 p.def("private fn read(items:Array i64,tag:?String)->i64 {100_i64+(items[0] or {err=>raise err})}")!
 print(saved(2_i64));print(items[0])`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_arguments.able", source)); got != "5\n105\n3\n" {
		t.Fatalf("private native arguments: %q", got)
	}
}

func TestDynamicLocalCallsUseStagedDefinitionsDuringInitialization(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `
 fn main(){
  p:=dyn.def_package("local.initializers")!
  p.def("private fn helper()->i64 {10_i64};seed:i64:=helper();saved:i64->i64:=fn(n:i64)->i64 {helper()+n};fn seed_value()->i64 {seed};fn callback()->i64->i64 {saved}")!
  dynimport local.initializers.{seed_value,callback}
  p.def("private fn helper()->i64 {100_i64};next:i64:=helper();fn next_value()->i64 {next}")!
  dynimport local.initializers.{next_value}
  print(seed_value());print(next_value());value:i64->i64:=callback();print(value(1_i64))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_initializers.able", source)); got != "10\n100\n101\n" {
		t.Fatalf("initialization binding: %q", got)
	}
}

func TestDynamicLocalCallsSelectAfterArgumentEffects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_order", `
 fn make()->i64 {0_i64}
 private fn helper(n:i64)->i64 {10_i64+n}
 fn change()->i64 {p:=dyn.package("index.local_order.producer")!;p.def("private fn helper(n:i64)->i64 {100_i64+n}")!;print("argument");1_i64}
 fn run()->i64 {helper(change())}`, `
 dynimport index.local_order.producer.{run}
 print(run())`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_order.able", source)); got != "argument\n101\n" {
		t.Fatalf("local call order: %q", got)
	}
}

func TestDynamicLocalCallsPreserveOriginalSuppliedArity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_arity", `
 fn make()->i64 {0_i64}
 private fn helper(n:i64,tag:?String)->i64 {10_i64+n}
 fn run(tail:i64)->i64 {helper(1_i64)+tail}`, `
 dynimport index.local_arity.producer.{run}
 saved:=run();print(saved(2_i64))
 p:=dyn.package("index.local_arity.producer")!
 p.def("private fn helper(n:i64)->i64 {100_i64+n}")!
 print(saved(2_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_arity.able", source)); got != "13\n103\n" {
		t.Fatalf("supplied arity: %q", got)
	}
}

func TestDynamicLocalCallsRejectIncompatibleReplacementAndRepair(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_repair", `
 fn make()->i64 {0_i64}
 private fn helper()->i64 {10_i64}
 fn run(n:i64)->i64 {helper()+n}`, `
 dynimport index.local_repair.producer.{run}
 saved:=run();print(saved(1_i64))
 p:=dyn.package("index.local_repair.producer")!
 p.def("private fn helper()->String {\"wrong\"}")!
 do {print(saved(1_i64))} rescue {case _:Error=>print("rejected")}
 p.def("private fn helper()->i64 {100_i64}")!
 print(saved(1_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_repair.able", source)); got != "11\nrejected\n101\n" {
		t.Fatalf("local replacement repair: %q", got)
	}
}

func TestDynamicLocalCallsDoNotPublishFailedInitializers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_rollback", `
 fn make()->i64 {0_i64}
 private fn helper()->i64 {10_i64}
 fn run(n:i64)->i64 {helper()+n}`, `
 dynimport index.local_rollback.producer.{run}
 saved:=run();print(saved(1_i64))
 p:=dyn.package("index.local_rollback.producer")!
 result:=p.def("private fn helper()->i64 {100_i64};broken:i64:=1_i64//0_i64")
 print(result match {case _:Error=>"rejected",case _=>"wrong"})
 print(saved(1_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_rollback.able", source)); got != "11\nrejected\n11\n" {
		t.Fatalf("local initialization rollback: %q", got)
	}
}

func TestDynamicLocalCallsPreserveVoidAndFutureViews(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_views", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 fn make()->i64 {0_i64}
 private fn action()->void {print("action")}
 private fn task()->Future i64 {spawn {gate.receive();7_i64}}
 fn wrapper()->void {return action()}
 fn pending()->i64 {handle:Future i64:=task();print(handle.status() match {case Pending=>"pending",case _=>"wrong"});gate.send(1);handle.value() or {err=>raise err}}`, `
 dynimport index.local_views.producer.{wrapper,pending}
 wrapper();print(pending())`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_views.able", source)); got != "action\npending\n7\n" {
		t.Fatalf("local value views: %q", got)
	}
}

func TestDynamicLocalCallsCapturePartialAfterArgumentEffects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_partial", `
 fn make()->i64 {0_i64}
 private fn helper(a:i64,b:i64)->i64 {10_i64+a+b}
 fn change()->i64 {p:=dyn.package("index.local_partial.producer")!;p.def("private fn helper(a:i64,b:i64)->i64 {100_i64+a+b}")!;1_i64}
 fn callback()->(i64->i64) {helper(change())}`, `
 dynimport index.local_partial.producer.{callback}
 saved:=callback();print(saved(2_i64))
 p:=dyn.package("index.local_partial.producer")!
 p.def("private fn helper(a:i64,b:i64)->i64 {1000_i64+a+b}")!
 print(saved(2_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_partial.able", source)); got != "103\n103\n" {
		t.Fatalf("local partial selection: %q", got)
	}
}

func TestDynamicLocalCallsFormatNullableResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_format", `
 fn make()->i64 {0_i64}
 private fn optional(ok:bool)->?i64 {if ok {7_i64} else {nil}}
 fn run()->void {print(optional(true));print(optional(false));print(if optional(false) {"wrong"} else {"nil"})}`, `
 dynimport index.local_format.producer.{run};run()`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_format.able", source)); got != "7\nnil\nnil\n" {
		t.Fatalf("local nullable consumers: %q", got)
	}
}

func TestDynamicLocalCallsNarrowOpenPrimitivePatterns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("local_pattern", `
 fn make()->i8 {7_i8}
 fn text()->String {"invalid"}
 fn later()->Future i8 {spawn {9_i8}}`, `
 dynimport index.local_pattern.producer.{text,later}
 value:=make()
 if [n:i64]:=[value] {print(n)} else {print("wrong")}
 value=text()
 if [n:i64]:=[value] {print("wrong")} else {print("miss")}
 value=later().value()!!
 if [n:i64]:=[value] {print(n)} else {print("wrong")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "local_primitive_pattern.able", source)); got != "7\nmiss\n9\n" {
		t.Fatalf("open primitive pattern: %q", got)
	}
}
