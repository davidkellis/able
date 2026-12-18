package graal

import "testing"

func TestDynamicOpenCallableFieldsPreserveSnapshots(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_snapshot", `
 struct Holder {callback:(i64,i64)->i64}
 item:=Holder{callback:fn(a:i64,b:i64)->i64{a+b+7_i64}}
 fn make()->Holder {print("receiver");item}
 fn change()->i64 {print("argument");item.callback=fn(a:i64,b:i64)->i64{99_i64};3_i64}`, `
 dynimport index.member_snapshot.producer.{change}
 print(make().callback(change(),5_i64))
 holder:=make();print(holder.callback(1_i64,2_i64))`)
	want := "receiver\nargument\n15\nreceiver\n99\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_snapshot.able", source)); got != want {
		t.Fatalf("open callable snapshot: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsSupportNativeSignatures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_shapes", `
 interface Apply A R {fn apply(self:Self,value:A)->R}
 struct Scale {factor:i64}
 impl Apply i64 i64 for Scale {fn apply(self:Self,value:i64)->i64{self.factor*value}}
 struct Box T {value:T}
 struct Holder {sum:(i64,i64)->i64,optional:(i64,?i64)->i64,zero:()->i64,effect:i64->void,apply:Scale,box:i64->Box i64}
 fn make()->Holder {Holder{
   sum:fn(a:i64,b:i64)->i64{a+b},optional:fn(a:i64,b:?i64)->i64{a+(b or {1_i64})},
   zero:fn()->i64{11_i64},effect:fn(n:i64)->void{print(n)},apply:Scale{factor:4_i64},
   box:fn(n:i64)->Box i64{Box{value:n}}}}`, `
 fn sum<T>(holder:T,a:i64,b:i64)->i64 {print("wrong UFCS");99_i64}
 holder:=make();print(holder.sum(3_i64,5_i64))
 prefix:=holder.sum(10_i64);print(prefix(7_i64));empty:=holder.sum();print(empty(2_i64,4_i64))
 print(holder.optional(7_i64));print(holder.optional(7_i64,3_i64));print(holder.zero())
 print(holder.effect(13_i64)==void);print(holder.apply(6_i64));print(holder.box(19_i64).value)`)
	want := "8\n17\n6\n8\n10\n11\n13\ntrue\n24\n19\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_shapes.able", source)); got != want {
		t.Fatalf("open callable signatures: %q, want %q", got, want)
	}
}

func TestDynamicOpenSafeCallableFieldsSkipArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_safe", `
 struct Child {callback:i64->i64}
 struct Holder {child:?Child}
 fn make(present:bool,child:bool)->?Holder {print("receiver");if present {Holder{child:if child {Child{callback:fn(x:i64)->i64{x+1_i64}}}else{nil}}}else{nil}}
 fn argument()->i64 {print("argument");7_i64}`, `
 dynimport index.member_safe.producer.{argument}
 print(make(false,false)?.child?.callback(argument()) or {"nil receiver"})
 print(make(true,false)?.child?.callback(argument()) or {"nil child"})
 print(make(true,true)?.child?.callback(argument()) or {"wrong"})
 print(100_i64+(make(true,true)?.child?.callback(argument()) or {0_i64}))`)
	want := "receiver\nnil receiver\nreceiver\nnil child\nreceiver\nargument\n8\nreceiver\nargument\n108\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_safe_member.able", source)); got != want {
		t.Fatalf("open safe callable fields: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsKeepArgumentChecks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_checked", `
 struct Holder {small:u8->u8,single:f32->f32}
 fn make()->Holder {Holder{small:fn(n:u8)->u8{n},single:fn(n:f32)->f32{n}}}
 fn argument()->i32 {print("argument");7_i32}`, `
 dynimport index.member_checked.producer.{argument}
 holder:=make();print(holder.small(255));print(holder.single(16777217))
 do {holder.small(argument())} rescue {case _:Error=>print("no narrowing")}
 do {holder.small(256)} rescue {case _:Error=>print("range")}
 do {holder.small(false)} rescue {case _:Error=>print("type")}
 do {holder.small(1_u8,2_u8)} rescue {case _:Error=>print("arity")}`)
	want := "255\n16777216.0\nargument\nno narrowing\nrange\ntype\narity\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_checks.able", source)); got != want {
		t.Fatalf("open callable field checks: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsPreserveLookupAndErrors(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_errors", `
 struct Stop {}
 impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
 struct Holder {empty:?(i64->i64),wrong:i64}
 fn make()->Holder {Holder{empty:nil,wrong:7_i64}}
 fn argument()->i64 {print("argument");3_i64}
 fn failing()->i64 {print("failing");raise Stop{}}`, `
 dynimport index.member_errors.producer.{argument,failing}
 holder:=make()
 do {holder.missing(argument())} rescue {case _:Error=>print("missing")}
 do {holder.wrong(argument())} rescue {case _:Error=>print("not callable")}
 do {holder.empty(argument())} rescue {case _:Error=>print("nil callable")}
 do {holder.empty(failing())} rescue {case err:Error=>print(err.message())}
 do {holder?.empty(argument())} rescue {case _:Error=>print("present nil callable")}`)
	want := "missing\nargument\nnot callable\nargument\nnil callable\nfailing\nstop\nargument\npresent nil callable\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_errors.able", source)); got != want {
		t.Fatalf("open field error/effect order: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsPreserveFutureArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {handle:(Future i64,i64)->i64,sum:(i64,i64)->i64}
 fn make()->Holder {Holder{
   handle:fn(task:Future i64,n:i64)->i64 {print("call");gate.send(1);(task.value() or {err=>raise err})+n},
   sum:fn(a:i64,b:i64)->i64{a+b}}}
 fn first()->Future i64 {spawn{gate.receive();5_i64}}
 fn release()->i64 {print("release");gate.send(1);2_i64}`, `
 dynimport index.member_future.producer.{first,release}
 holder:=make();task:=first();print(holder.handle(task,2_i64))
 print(holder.sum(first(),release()))`)
	want := "call\n7\nrelease\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_future.able", source)); got != want {
		t.Fatalf("open field Future arguments: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsObserveCalleeAfterArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_future_callee", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {callback:Future (i64->i64)}
 fn make()->Holder {Holder{callback:spawn{gate.receive();return fn(n:i64)->i64{n+1_i64}}}}
 fn release()->i64 {print("argument");gate.send(1);7_i64}`, `
 dynimport index.member_future_callee.producer.{release}
 holder:=make();print(holder.callback(release()))`)
	want := "argument\n8\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_future_callee.able", source)); got != want {
		t.Fatalf("open field Future callee: %q, want %q", got, want)
	}
}

func TestDynamicOpenSafeCallableFieldsPreserveFutureResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_safe_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Holder {callback:()->Future i64,finish:(?Future i64)->i64}
 fn make()->Holder {Holder{
   callback:fn()->Future i64{spawn{gate.receive();7_i64}},
   finish:fn(task:?Future i64)->i64 {
     handle:Future i64:=task or {err=>raise err}
     print(handle.status() match {case Pending=>"pending",case _=>"wrong"})
     gate.send(1);handle.value() or {err=>raise err}}}}`, `
 holder:=make();result:=holder?.callback();print(holder.finish(result))`)
	want := "pending\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_safe_member_future.able", source)); got != want {
		t.Fatalf("open safe field Future result: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsKeepCapturedTargets(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_replace", `
 struct Holder {callback:i64->i64}
 fn make()->Holder {Holder{callback:fn(n:i64)->i64{n+7_i64}}}`, `
 fn callback<T>(holder:T,n:i64)->i64 {print("wrong UFCS");99_i64}
 holder:=make();saved:=holder.callback;prefix:=holder.callback()
 print(holder.callback(3_i64));print(saved(4_i64));print(prefix(5_i64))
 p:=dyn.package("index.member_replace.producer") or {err=>raise err}
 p.def("struct Other {callback:i64->String};fn make()->Other {Other{callback:fn(n:i64)->String{\"new\"}}}") or {err=>raise err}
 print(make().callback(3_i64));print(holder.callback(6_i64));print(saved(7_i64));print(prefix(8_i64))`)
	want := "10\n11\n12\nnew\n13\n14\n15\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_replacement.able", source)); got != want {
		t.Fatalf("open field captured targets: %q, want %q", got, want)
	}
}

func TestDynamicOpenSafeCallableFieldsKeepLoopStack(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_loop", `
 struct Holder {callback:i64->i64}
 fn make(present:bool)->?Holder {if present {Holder{callback:fn(n:i64)->i64{n+1_i64}}}else{nil}}`, `
 index:=0_i64;total:=0_i64
 while index < 6_i64 {
   holder:=make((index .& 1_i64)==0_i64)
   total+=100_i64+(holder?.callback(index) or {0_i64});index+=1_i64
 }
 print(total)`)
	want := "609\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_loop.able", source)); got != want {
		t.Fatalf("open safe field loop stack: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsSupportGenericPositions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_position", `
 struct Holder F {F}
 fn make()->Holder (u8->u8) {Holder{fn(n:u8)->u8{n}}}`, `
 holder:=make();print(holder.0(7));saved:=holder.0;print(saved(255))
 print(make().0(19))`)
	want := "7\n255\n19\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_position.able", source)); got != want {
		t.Fatalf("open positional callable field: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsObserveReceiverBeforeArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_future_receiver", `
 struct Stop {}
 impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
 struct Holder {callback:i64->i64}
 fn make(fail:bool)->Future Holder {print("receiver");spawn{if fail {raise Stop{}}else{Holder{callback:fn(n:i64)->i64{n+1_i64}}}}}
 fn argument()->i64 {print("argument");7_i64}`, `
 dynimport index.member_future_receiver.producer.{argument}
 print(make(false).callback(argument()))
 do {make(true).callback(argument())} rescue {case err:Error=>print(err.message())}
 do {make(true)?.callback(argument())} rescue {case err:Error=>print(err.message())}`)
	want := "receiver\nargument\n8\nreceiver\nstop\nreceiver\nstop\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_future_receiver.able", source)); got != want {
		t.Fatalf("open field Future receiver: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsFallBackToScopedUFCS(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_ufcs", `
 struct Holder {value:i64}
 fn make(present:bool)->?Holder {if present{Holder{value:7_i64}}else{nil}}`, `
 fn extra<T>(value:T,n:i64)->i64 {n+1_i64}
 fn argument()->i64 {print("wrong argument");9_i64}
 holder:=make(true);print(holder.extra(3_i64))
 saved:=holder.extra;print(saved(4_i64));prefix:=holder.extra();print(prefix(5_i64))
 print(holder?.extra(6_i64));print(make(false)?.extra(argument()) or {"skipped"})`)
	want := "4\n5\n6\n7\nskipped\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_ufcs.able", source)); got != want {
		t.Fatalf("open member UFCS fallback: %q, want %q", got, want)
	}
}

func TestDynamicOpenCallableFieldsKeepUFCSTaskHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("member_ufcs_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 fn make()->Future i64 {spawn{gate.receive();7_i64}}
 fn release()->void {print("release");gate.send(1)}`, `
 fn extra<T>(value:T,n:i64)->i64 {dynimport index.member_ufcs_future.producer.{release};release();n}
 first:=make();print(first.extra(3_i64))
 second:=make();print(second?.extra(4_i64))`)
	want := "release\n3\nrelease\n4\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_member_ufcs_future.able", source)); got != want {
		t.Fatalf("open member UFCS Future handle: %q, want %q", got, want)
	}
}
