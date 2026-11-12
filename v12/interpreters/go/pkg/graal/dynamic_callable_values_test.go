package graal

import "testing"

func TestDynamicCallableValuesPreserveSnapshotsAndRepair(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("callables", `fn make()->(i64->i64) {fn(n:i64)->i64 {n+1_i64}}`, `
 f:=make();alias:=f;fn invoke()->i64 {f(7_i64)}
 print(f(7))
 p:=dyn.package("index.callables.producer") or {err=>raise err}
 p.def("fn make()->(String->String) {fn(text:String)->String {text+\"!\"}}") or {err=>raise err}
 fresh:=make();print(fresh("word"));print(alias(8_i64));f=make()
 do {print(invoke())} rescue {case _:Error=>print("parameter mismatch")}
 print(alias(7_i64))
 p.def("fn make()->(i64->i64) {fn(n:i64)->i64 {n+10_i64}}") or {err=>raise err}
 f=make();print(invoke());print(alias(7_i64));print(f(1))`)
	want := "8\nword!\n9\nparameter mismatch\n8\n17\n8\n11\n"
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_snapshots.able", source)); got != want {
		t.Fatalf("stored callable snapshots: %q, want %q", got, want)
	}
}

func TestDynamicCallableChecksFollowAllArgumentEffects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_order", `
 fn make()->((i64,i64)->i64) {fn(a:i64,b:i64)->i64 {a+b}}
 fn array()->Array (i64->i64) {[fn(n:i64)->i64 {n+1_i64}]}`, `
 f:=make();fn argument()->i64 {print("argument");7_i64};fn invoke()->i64 {f(argument(),argument(),argument())}
 do {print(invoke())} rescue {case _:Error=>print("arity")}
 do {print(f("wrong",argument()))} rescue {case _:Error=>print("parameter")}
 p:=dyn.package("index.call_order.producer") or {err=>raise err}
 p.def("fn make()->((i64,i64,i64)->i64) {fn(a:i64,b:i64,c:i64)->i64 {a+b+c}}") or {err=>raise err}
 f=make();print(invoke())
 dynimport index.call_order.producer.{array}
 values:=array();do {print(values[99](argument()))} rescue {case _:Error=>print("not callable")}`)
	want := "argument\nargument\nargument\narity\nargument\nparameter\nargument\nargument\nargument\n21\nargument\nnot callable\n"
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_order.able", source)); got != want {
		t.Fatalf("runtime callable validation order: %q, want %q", got, want)
	}
}

func TestDynamicIndexedCallableSnapshotSurvivesArgumentMutation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_snapshot", `
 callbacks:Array(i64->i64):=[fn(n:i64)->i64 {n+1_i64}]
 fn make()->Array(i64->i64) {callbacks}
 fn change()->i64 {callbacks[0]=fn(n:i64)->i64 {99_i64};7_i64}`, `
 dynimport index.call_snapshot.producer.{change}
 values:=make();print(values[0](change()));print(values[0](7_i64))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_indexed_callable_snapshot.able", source)); got != "8\n99\n" {
		t.Fatalf("indexed callable snapshot: %q", got)
	}
}

func TestDynamicCallableDefaultsUnitWideAndCharacterContracts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_contracts", `
 fn make()->((i64,?i64)->i64) {fn(a:i64,b:?i64)->i64 {a+(b or {1_i64})}}
 fn letter()->(char->char) {fn(c:char)->char {c}}
 fn unit()->(i64->void) {fn(n:i64)->void {print(n)}}
 fn wide()->(u128->u128) {fn(n:u128)->u128 {n}}
 fn zero()->(()->i64) {fn()->i64 {13_i64}}`, `
 f:=make();print(f(7));print(f(7,2))
 dynimport index.call_contracts.producer.{letter,unit,wide,zero}
 c:=letter();print(c('π'));do {print(c(65_u8))} rescue {case _:Error=>print("char mismatch")}
 u:=unit();result:=u(17);print(result==void)
 w:=wide();print(w(340282366920938463463374607431768211455))
 z:=zero();print(z())`)
	want := "8\n9\nπ\nchar mismatch\n17\ntrue\n340282366920938463463374607431768211455\n13\n"
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_contracts.able", source)); got != want {
		t.Fatalf("stored callable contracts: %q, want %q", got, want)
	}
}

func TestDynamicCallableArgumentsAreEvaluatedBeforeFutureProjection(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 fn make()->((i64,i64)->i64) {fn(a:i64,b:i64)->i64 {a+b}}
 fn first()->Future i64 {spawn {gate.receive();5_i64}}
 fn release()->i64 {gate.send(1);2_i64}`, `
 dynimport index.call_future.producer.{first,release}
 f:=make();task:=first();print(f(task,release()))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_future_arguments.able", source)); got != "7\n" {
		t.Fatalf("future argument evaluation order: %q", got)
	}
}

func TestDynamicNominalValueSupportsApplyAndIndex(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_apply", `
 interface Apply A R {fn apply(self:Self,value:A)->R}
 interface Index K V {fn get(self:Self,key:K)->!V}
 struct Scale {factor:i64}
 impl Apply i64 i64 for Scale {fn apply(self:Self,value:i64)->i64 {self.factor*value}}
 impl Index i64 i64 for Scale {fn get(self:Self,key:i64)->!i64 {self.factor+key}}
 fn make()->Scale {Scale{factor:3_i64}}`, `value:=make();print(value(7));print(value[2]);pending:=value();print(pending(9))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_apply_and_index.able", source)); got != "21\n5\n27\n" {
		t.Fatalf("nominal dynamic Apply/Index: %q", got)
	}
}

func TestDynamicCallableNominalArgumentsAndResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_nominal", `
 interface Read R {fn read(self:Self)->R}
 struct Box {value:i64}
 impl Read i64 for Box {fn read(self:Self)->i64 {self.value}}
 fn make()->(Box->Box) {fn(value:Box)->Box {value}}
 fn argument()->Box {Box{value:7_i64}}
 fn reader()->((Read i64)->i64) {fn(value:Read i64)->i64 {value.read()}}`, `
 dynimport index.call_nominal.producer.{argument,reader}
 f:=make();value:=argument();print(f(value).value)
 r:=reader();print(r(value))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_nominal.able", source)); got != "7\n7\n" {
		t.Fatalf("nominal callable boundary: %q", got)
	}
}

func TestDynamicCallableHigherOrderParametersAndResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_higher", `
 fn make()->(((i64->i64),i64)->i64) {fn(callback:i64->i64,n:i64)->i64 {callback(n)}}
 fn callback()->(i64->i64) {fn(n:i64)->i64 {n*2_i64}}
 fn outer()->(i64->(i64->i64)) {fn(a:i64)->(i64->i64) {fn(b:i64)->i64 {a+b}}}`, `
 dynimport index.call_higher.producer.{callback,outer}
 f:=make();c:=callback();print(f(c,7))
 o:=outer();inner:=o(3);print(inner(4))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_higher_order.able", source)); got != "14\n7\n" {
		t.Fatalf("higher-order callable boundary: %q", got)
	}
}

func TestDynamicCallablePrefixPartialsRetainTypesAndCaptures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_partial", `
 fn make()->((i64,i64,i64)->i64) {fn(a:i64,b:i64,c:i64)->i64 {print("body");a*100_i64+b*10_i64+c}}
 fn optional()->((i64,i64,?i64)->i64) {fn(a:i64,b:i64,c:?i64)->i64 {a+b+(c or {1_i64})}}`, `
 f:=make();p:=f(1);print("created");q:=p(2);print("bound");print(q(3))
 print(q match {case _:(i64->i64)=>true,case _=>false})
 print(q match {case _:(i32->i64)=>false,case _=>true})
 typed:(i64->i64):=q;print(typed(4))
 same:=f();print(same(4,5,6))
 value:=7_i64;prefix:=f(value);value=9_i64;print(prefix(8,9))
 dynimport index.call_partial.producer.{optional}
 o:=optional();h:=o(1);print(h(2));print(h(2,3))`)
	want := "created\nbound\nbody\n123\ntrue\ntrue\nbody\n124\nbody\n456\nbody\n789\n4\n6\n"
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_callable_partials.able", source)); got != want {
		t.Fatalf("runtime partial applications: %q, want %q", got, want)
	}
}

func TestDynamicCallablePartialKeepsOriginalReceiver(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("call_partial_rebind", `fn make()->((i64,i64)->i64) {fn(a:i64,b:i64)->i64 {a+b}}`, `
 f:=make();partial:=f(7)
 p:=dyn.package("index.call_partial_rebind.producer") or {err=>raise err}
 p.def("fn make()->((i64,i64)->i64) {fn(a:i64,b:i64)->i64 {a*100_i64+b}}") or {err=>raise err}
 f=make();print(partial(2));print(f(7,2))`)
	if got := runJar(t, graalJava(t), compileJar(t, "opaque_partial_rebinding.able", source)); got != "9\n702\n" {
		t.Fatalf("partial callee snapshot: %q", got)
	}
}
