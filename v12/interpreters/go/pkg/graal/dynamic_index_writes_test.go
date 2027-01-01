package graal

import "testing"

func TestDynamicIndexCompoundWritesThroughAliases(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_alias", `fn make()->Array i64 {[3_i64,5_i64]}`, `
 values:=make();alias:=values
 result:=(values[0]+=2);print(result);print(alias[0])
 print(result match {case _:i64=>true,case _=>false})
 values[1]*=3_i32;print(alias[1])
 print((values[99]+=7_i64) or {err=>err.message()})
 print(values[0]);print(values[1])`)
	want := "5\n5\ntrue\n15\nindex 99 out of bounds for length 2\n5\n15\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_alias.able", source)); got != want {
		t.Fatalf("dynamic indexed update: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundUsesSetterResultAndOriginalGetterError(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_protocol", `
 interface Index K V {fn get(self:Self,key:K)->!V}
 interface IndexMut K V {fn set(self:Self,key:K,value:V)->!void}
 struct Missing {code:i64};impl Error for Missing {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
 problem:=Missing {code:41_i64}
 struct Cell {value:i64}
 impl Index u8 i64 for Cell {fn get(self:Self,key:u8)->!i64 {print("get");if key==1_u8 {problem} else {self.value}}}
 impl IndexMut u8 i64 for Cell {fn set(self:Self,key:u8,value:i64)->!void {print("set");if key==2_u8 {return problem};self.value=value;return void}}
 methods Cell {fn get(self:Self,key:u8)->i64 {999_i64};fn set(self:Self,key:u8,value:i64)->!void {raise problem}}
 fn make()->Cell {Cell {value:7_i64}}
 fn bump()->void {problem.code+=1_i64}`, `
 dynimport index.write_protocol.producer.{bump}
 value:=make();print(value[0]+=3_i32);print(value.value)
 failure:=(value[1]+=false);print(failure.code);bump();print(failure.code)
 print(failure or {err=>err.message()});print(value.value)
 failed_write:=(value[2]+=5_i64);print(failed_write.code);bump();print(failed_write.code);print(value.value)`)
	want := "get\nset\n10\n10\nget\n41\n42\nmissing\n10\nget\nset\n42\n43\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_protocol.able", source)); got != want {
		t.Fatalf("dynamic IndexMut outcomes: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundPreservesPrimitiveContracts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_numbers", `
 fn make()->Array u8 {[255_u8]}
 fn big()->Array u128 {[340282366920938463463374607431768211454_u128]}
 fn real()->Array f32 {[1.5_f32]}`, `
 values:=make()
 do {print(values[0]+=1)} rescue {case _:Error=>print("overflow")};print(values[0])
 do {values[0]+=1_i32} rescue {case _:MatchError=>print("no narrowing")};print(values[0])
 print(values[0]-=1_u8);print((values[0].&=15_u8) match {case _:u8=>true,case _=>false})
 print(values[0].<<=1_u8);print(values[0])
 dynimport index.write_numbers.producer.{big,real}
 wide:=big();print(wide[0]+=1_u128)
 do {print(wide[0]+=1_u128)} rescue {case _:Error=>print("wide overflow")}
 print(wide[0].>>=127_u32)
 floats:=real();print(floats[0]+=7);print(floats[0] match {case _:f32=>true,case _=>false})
 do {floats[0]+=2_f64} rescue {case _:MatchError=>print("float narrowing")};print(floats[0])`)
	want := "overflow\n255\nno narrowing\n255\n254\ntrue\n28\n28\n340282366920938463463374607431768211455\nwide overflow\n1\n8.5\ntrue\nfloat narrowing\n8.5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_numbers.able", source)); got != want {
		t.Fatalf("dynamic update primitive contracts: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundInsideZeroAndNonzeroLoops(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_loops", `fn make()->Array i64 {[0_i64,0_i64,0_i64,0_i64]}`, `
 fn total(count:i64)->i64 {
  values:=make();index:=0_i64
  while index < count {values[index .& 3_i64]+=index;index+=1_i64}
  sum:=0_i64;for key in 0..3 {sum+=(values[key] or {err=>raise err})};sum
 }
 print(total(0_i64));print(total(1_i64));print(total(2_i64));print(total(7_i64));print(total(37_i64))`)
	want := "0\n0\n1\n21\n666\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_loops.able", source)); got != want {
		t.Fatalf("dynamic update loop joins: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundDefersFutureRHSUntilAfterGetter(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_rhs_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 fn make()->Array i64 {[3_i64]}
 fn later()->Future i64 {spawn {gate.receive();2_i64}}
 fn release()->void {gate.send(1)}`, `
 dynimport index.write_rhs_future.producer.{later,release}
 values:=make();waiting:=later()
 print((values[99]+=2_i64) or {err=>"missing"});print("not joined")
 release();print(waiting.value()!!+1_i64)
 fn receiver(){print("receiver");values}
 print(receiver()[0]+=2_i64);print(values[0])`)
	want := "missing\nnot joined\n3\nreceiver\n5\n5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_rhs_future.able", source)); got != want {
		t.Fatalf("dynamic update Future RHS views: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundUsesMemoizedFutureReceiver(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_receiver_future", `
 count:=0_i64
 fn make()->Future (Array i64) {spawn {count+=1_i64;[3_i64]}}
 fn calls()->i64 {count}`, `
 dynimport index.write_receiver_future.producer.{calls}
 future:=make();print(future.value()!![0]+=2_i64);print(future.value()!![0]+=3_i64);print(future.value()!![0]);print(calls())`)
	want := "5\n8\n8\n1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_receiver_future.able", source)); got != want {
		t.Fatalf("dynamic update Future receiver view: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundEvaluatesRHSReceiverAndKeyOnce(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_order", `fn make()->Array i64 {[7_i64]}`, `
 values:=make()
 fn rhs()->i64 {print("rhs");2_i64}
 fn receiver(){print("receiver");values}
 fn key()->i64 {print("key");0_i64}
 print(100_i64+(receiver()[key()]+=rhs()));print(values[0])
 p:=dyn.package("index.write_order.producer") or {err=>raise err}
 p.def("fn make()->Array String {[\"a\"]}") or {err=>raise err}
 values=make();print(receiver()[key()]+="b");print(values[0])`)
	want := "rhs\nreceiver\nkey\n109\n9\nreceiver\nkey\nab\nab\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_order.able", source)); got != want {
		t.Fatalf("dynamic update evaluation order: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundPreservesRaisedFailureOrder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_failures", `
 struct Stop;impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}}
 fn make()->Array i64 {[7_i64]}
 fn raised()->i64 {print("raised");raise Stop}
 fn bad()->Future (Array i64) {spawn {raise Stop}}`, `
 dynimport index.write_failures.producer.{raised,bad}
 values:=make()
 fn rhs()->i64 {print("rhs");2_i64}
 fn receiver(){print("receiver");values}
 fn key()->i64 {print("key");0_i64}
 do {print(receiver()[raised()]+=rhs())} rescue {case _:Error=>print("key failed")}
 do {print(receiver()[key()]+=raised())} rescue {case _:Error=>print("rhs failed")}
 do {print(bad().value()!![key()]+=rhs())} rescue {case _:Error=>print("future failed")}
 p:=dyn.package("index.write_failures.producer") or {err=>raise err}
 p.def("fn make()->bool {false}") or {err=>raise err};values=make()
 do {print(receiver()[key()]+=rhs())} rescue {case _:Error=>print("receiver failed")}`)
	want := "rhs\nreceiver\nraised\nkey failed\nraised\nrhs failed\nrhs\nfuture failed\nrhs\nreceiver\nkey\nreceiver failed\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_failures.able", source)); got != want {
		t.Fatalf("dynamic update raised failures: %q, want %q", got, want)
	}
}

func TestDynamicIndexCompoundPreservesOperandReturns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("write_returns", `fn make()->Array i64 {[7_i64]}`, `
 fn first()->i64 {values:=make();values[0]+=do {print("rhs");return 17_i64};99_i64}
 fn second()->i64 {values:=make();values[do {print("key");return 19_i64}]+=2_i64;99_i64}
 fn third()->i64 {do {print("receiver");return 23_i64}[0]+=2_i64;99_i64}
 print(first());print(second());print(third())`)
	want := "rhs\n17\nkey\n19\nreceiver\n23\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_index_write_returns.able", source)); got != want {
		t.Fatalf("dynamic update operand returns: %q, want %q", got, want)
	}
}
