package graal

import "testing"

func TestDynamicNamedPartialsKeepSelectedBodyAndArgumentOrder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_body", `
 fn make()->i64 {0_i64}
 fn add(a:i64,b:i64)->i64 {a+b}
 fn change()->i64 {p:=dyn.package("index.partial_body.producer")!;p.def("fn add(a:i64,b:i64)->i64 {100_i64+a+b}")!;print("argument");1_i64}`, `
 dynimport index.partial_body.producer.{add,change}
 first:=add(change());print(first(2_i64))
 p:=dyn.package("index.partial_body.producer")!
 p.def("fn add(a:i64,b:i64)->i64 {200_i64+a+b}")!
 print(first(2_i64));print(add(1_i64,2_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_body.able", source)); got != "argument\n103\n103\n203\n" {
		t.Fatalf("partial body/order: %q", got)
	}
}

func TestDynamicNamedPartialsKeepNativeAliases(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_aliases", `
 struct Holder {items:Array i64,callback:i64->i64}
 fn make()->Holder {Holder{items:[3_i64],callback:fn(n:i64)->i64 {n+4_i64}}}
 fn update(items:Array i64,callback:i64->i64,n:i64)->i64 {items[0]+=n;callback(items[0] or {err=>raise err})}
 fn mutate(items:Array i64)->void {items[0]=11_i64}`, `
 dynimport index.partial_aliases.producer.{update,mutate}
 holder:=make();partial:=update(holder.items,holder.callback)
 print(partial(2_i64));mutate(holder.items);print(partial(3_i64));print(holder.items[0])`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_aliases.able", source)); got != "9\n18\n14\n" {
		t.Fatalf("partial aliases: %q", got)
	}
}

func TestDynamicNamedPartialsKeepRequiredFutureHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {task:Future i64}
 fn make()->Holder {Holder{task:spawn {gate.receive();7_i64}}}
 fn finish(task:Future i64,n:i64)->i64 {print(task.status() match {case Pending=>"pending",case _=>"wrong"});gate.send(1);(task.value() or {err=>raise err})+n}`, `
 dynimport index.partial_future.producer.{finish}
 holder:=make();partial:=finish(holder.task);print("captured");print(partial(2_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_future.able", source)); got != "captured\npending\n9\n" {
		t.Fatalf("partial Future handle: %q", got)
	}
}

func TestDynamicNamedPartialsUseCompleteTypedContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_context", `
 fn make()->i64 {0_i64}
 fn add(a:i64,b:i64)->i64 {a+b}
 fn returned()->i64->i64 {fn(n:i64)->i64 {n+9_i64}}`, `
 dynimport index.partial_context.producer.{add,returned}
 typed:i64->i64:=add(8_i64);print(typed(9_i64))
 callback:i64->i64:=returned();print(callback(1_i64))
 print(add()(4_i64,5_i64));print(add(6_i64)(7_i64))
 n:=2_i64;partial:=add(n);n=99_i64;print(partial(3_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_context.able", source)); got != "17\n10\n9\n13\n5\n" {
		t.Fatalf("partial typed contexts: %q", got)
	}
}

func TestDynamicNamedPartialsPreserveNullableCompletion(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_nullable", `
 fn make()->i64 {0_i64}
 fn label(prefix:String,n:i64,tag:?String)->String {prefix+(tag or {"none"})}`, `
 dynimport index.partial_nullable.producer.{label}
 all:=label("saved:");print(all(2_i64));print(all(3_i64,"tag"))
 print(label("full:",4_i64));print(label()("zero:",5_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_nullable.able", source)); got != "saved:none\nsaved:tag\nfull:none\nzero:none\n" {
		t.Fatalf("partial nullable completion: %q", got)
	}
}

func TestDynamicNamedPartialsCheckPrefixAfterArgumentEffects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_checks", `
 fn make()->i64 {0_i64}
 fn first()->String {print("first");"wrong"}
 fn second()->String {print("second");"text"}
 fn take(n:i64,text:String,tail:i64)->i64 {print("wrong body");n+tail}`, `
 dynimport index.partial_checks.producer.{first,second,take}
 do {saved:=take(first(),second());print("wrong construction")} rescue {case _:Error=>print("rejected")}`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_checks.able", source)); got != "first\nsecond\nrejected\n" {
		t.Fatalf("partial prefix checks: %q", got)
	}
}

func TestDynamicNamedPartialsRetainWideFloatAndVoidCarriers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_carriers", `
 fn make()->i64 {0_i64}
 fn wide(a:u128,b:u128)->u128 {a+b}
 fn real(a:f32,b:f64)->f64 {a+b}
 fn unit(a:i64,b:i64)->void {print(a+b)}`, `
 dynimport index.partial_carriers.producer.{wide,real,unit}
 w:=wide(18446744073709551616_u128);print(w(2_u128))
 f:=real(1.25_f32);print(f(2.5_f64));v:=unit(4_i64);v(5_i64)`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_carriers.able", source)); got != "18446744073709551618\n3.75\n9\n" {
		t.Fatalf("partial native carriers: %q", got)
	}
}

func TestDynamicNamedPartialsRelinkAfterIncompatibleArity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("partial_relink", `
 fn make()->i64 {0_i64}
 fn add(a:i64,b:i64,c:i64)->i64 {a+b+c}`, `
 dynimport index.partial_relink.producer.{add}
 fn capture()->i64->i64 {add(1_i64,2_i64)}
 first:=capture();print(first(3_i64))
 p:=dyn.package("index.partial_relink.producer")!
 p.def("fn add(a:i64)->i64 {print(\"wrong body\");a}")!
 do {capture();print("wrong stale partial")} rescue {case _:Error=>print("rejected")}
 p.def("fn add(a:i64,b:i64,c:i64)->i64 {100_i64+a+b+c}")!
 second:=capture();print(second(3_i64));print(first(3_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_named_partial_relink.able", source)); got != "6\nrejected\n106\n6\n" {
		t.Fatalf("partial replacement: %q", got)
	}
}
