package graal

import "testing"

func TestDynamicNominalOperatorsUseProducerProtocols(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_basic", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 interface Neg Result {fn neg(self:Self)->Result}
 struct Box {value:i64}
 impl Add i64 i64 for Box {fn add(self:Self,rhs:i64)->i64 {self.value+rhs}}
 impl Neg i64 for Box {fn neg(self:Self)->i64 {-self.value}}
 fn make()->Box {Box {value:7_i64}}`, `
 value:=make();print(value+2_i32);print(-value);print(value+5)`)
	want := "9\n-7\n12\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_nominal_operators.able", source)); got != want {
		t.Fatalf("dynamic nominal operators: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsUpdateIndexedValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_updates", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 struct Box {value:i64}
 impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
 fn make()->Array Box {[Box {value:7_i64}]}
 fn other()->Box {Box {value:2_i64}}`, `
 dynimport index.operator_updates.producer.{other}
 values:=make();saved:=values[0];result:=(values[0]+=other())
 print(result.value);print(values[0].value);print(saved.value)
 values[0]+=values[0];print(values[0].value);print(result.value)
 print((values[99]+=false) or {err=>"missing"})`)
	want := "9\n9\n7\n18\n9\nmissing\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_nominal_index_updates.able", source)); got != want {
		t.Fatalf("dynamic nominal indexed updates: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsPreserveFutureArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_future", `
 import able.kernel.{Channel}
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 gate:Channel i32:=Channel.new(0)
 struct Box {value:i64}
 impl Add (Future i64) i64 for Box {fn add(self:Self,rhs:Future i64)->i64 {print("operator");gate.send(1);self.value+rhs.value()!!}}
 fn make()->Box {Box {value:7_i64}}
 fn later()->Future i64 {spawn {gate.receive();2_i64}}
 fn receiver()->Future Box {spawn {make()}}`, `
 dynimport index.operator_future.producer.{later,receiver}
 value:=make();waiting:=later();print(value+waiting);print(value+later())
 future:=receiver();print(future.value()!!+later())
 p:=dyn.package("index.operator_future.producer") or {err=>raise err}
 p.def("fn make()->i64 {7_i64}") or {err=>raise err};value=make()
 print(value+(spawn {3_i64}).value()!!);print(5+(spawn {3_i64}).value()!!)`)
	want := "operator\n9\noperator\n9\noperator\n9\n10\n8\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_future_arguments.able", source)); got != want {
		t.Fatalf("dynamic operator Future arguments: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsPreserveDeclaredContracts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_contracts", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 interface Sub Rhs Result {fn sub(self:Self,rhs:Rhs)->Result}
 interface Mul Rhs Result {fn mul(self:Self,rhs:Rhs)->Result}
 interface Div Rhs Result {fn div(self:Self,rhs:Rhs)->Result}
 interface Rem Rhs Result {fn rem(self:Self,rhs:Rhs)->Result}
 interface Neg Result {fn neg(self:Self)->Result}
 interface Not Result {fn not(self:Self)->Result}
 interface BitAnd Rhs Result {fn bit_and(self:Self,rhs:Rhs)->Result}
 interface BitOr Rhs Result {fn bit_or(self:Self,rhs:Rhs)->Result}
 interface BitXor Rhs Result {fn bit_xor(self:Self,rhs:Rhs)->Result}
 interface Shl Rhs Result {fn shl(self:Self,rhs:Rhs)->Result}
 interface Shr Rhs Result {fn shr(self:Self,rhs:Rhs)->Result}
 struct Box {value:i64}
 impl Add i64 String for Box {fn add(self:Self,rhs:i64)->String {"sum"}}
 impl Sub i16 i16 for Box {fn sub(self:Self,rhs:i16)->i16 {(self.value as i16)-rhs}}
 impl Mul f64 f32 for Box {fn mul(self:Self,rhs:f64)->f32 {rhs as f32}}
 impl Div i32 String for Box {fn div(self:Self,rhs:i32)->String {"div"}}
 impl Rem i64 i64 for Box {fn rem(self:Self,rhs:i64)->i64 {self.value%rhs}}
 impl Neg String for Box {fn neg(self:Self)->String {"negative"}}
 impl Not bool for Box {fn not(self:Self)->bool {true}}
 impl BitAnd u8 u8 for Box {fn bit_and(self:Self,rhs:u8)->u8 {(self.value as u8) .& rhs}}
 impl BitOr i64 i64 for Box {fn bit_or(self:Self,rhs:i64)->i64 {self.value .| rhs}}
 impl BitXor i64 i64 for Box {fn bit_xor(self:Self,rhs:i64)->i64 {self.value .^ rhs}}
 impl Shl u8 Box for Box {fn shl(self:Self,rhs:u8)->Box {Box {value:self.value .<< rhs}}}
 impl Shr u8 i64 for Box {fn shr(self:Self,rhs:u8)->i64 {self.value .>> rhs}}
 methods Box {fn add(self:Self,rhs:i64)->String {"wrong"}}
 fn make()->Box {Box {value:6_i64}}`, `
 value:=make();print(value+3);print((value-1_i8) match {case _:i16=>true,case _=>false})
 print(value*1.5);print((value*1.5) match {case _:f32=>true,case _=>false})
 print(value/3_i32);print(value%4_i64);print(-value);print(.~value)
 print(value .& 3);print((value .& 3) match {case _:u8=>true,case _=>false})
 print(value .| 3);print(value .^ 3);print((value .<< 1).value);print(value .>> 1)`)
	want := "sum\ntrue\n1.5\ntrue\ndiv\n2\nnegative\ntrue\n2\ntrue\n7\n5\n12\n3\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_contracts.able", source)); got != want {
		t.Fatalf("dynamic operator contracts: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsCheckArgumentsBeforeInvocation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_checks", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 struct Box {value:i64}
 impl Add u8 i64 for Box {fn add(self:Self,rhs:u8)->i64 {print("called");self.value+(rhs as i64)}}
 fn make()->Box {Box {value:7_i64}}`, `
 value:=make()
 fn left(){print("left");value}
 fn right()->i32 {print("right");2_i32}
 do {print(left()+right())} rescue {case _:Error=>print("no narrowing")}
 do {print(value+300)} rescue {case _:Error=>print("literal range")}
 print(value+2)
 p:=dyn.package("index.operator_checks.producer") or {err=>raise err}
 p.def("fn make()->bool {false}") or {err=>raise err};value=make()
 do {print(left()+right())} rescue {case _:Error=>print("no operator")}`)
	want := "left\nright\nno narrowing\nliteral range\ncalled\n9\nleft\nright\nno operator\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_checks.able", source)); got != want {
		t.Fatalf("dynamic operator checks: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsRetainReturnedAndRaisedErrors(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_errors", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 interface Neg Result {fn neg(self:Self)->Result}
 struct Missing {code:i64}
 impl Error for Missing {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
 problem:=Missing {code:41_i64}
 struct Box {}
 impl Add bool (!i64) for Box {fn add(self:Self,rhs:bool)->!i64 {problem}}
 impl Neg i64 for Box {fn neg(self:Self)->i64 {raise problem}}
 fn make()->Box {Box {}}
 fn bump()->void {problem.code+=1_i64}`, `
 dynimport index.operator_errors.producer.{bump}
 value:=make();result:=value+false;print(result.code);bump();print(result.code)
 print(result or {err=>err.message()})
 do {print((-value) or {99_i64})} rescue {case err:Error=>print(err.message())}`)
	want := "41\n42\nmissing\nmissing\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_errors.able", source)); got != want {
		t.Fatalf("dynamic operator errors: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsRequireImplicitProofs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_visibility", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 struct Box {value:i64}
 methods Box {fn add(self:Self,rhs:i64)->i64 {print("wrong");999_i64}}
 Named=impl Add i64 i64 for Box {fn add(self:Self,rhs:i64)->i64 {print("wrong named");999_i64}}
 fn make()->Box {Box {value:7_i64}}`, `
 value:=make();fn right()->i64 {print("right");2_i64}
 do {print(value+right())} rescue {case _:Error=>print("no implicit proof")}
 do {print(-value)} rescue {case _:Error=>print("no Neg")}
 do {print(.~value)} rescue {case _:Error=>print("no Not")}`)
	want := "right\nno implicit proof\nno Neg\nno Not\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_visibility.able", source)); got != want {
		t.Fatalf("dynamic operator visibility: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsFollowGenericFieldsAndInheritedProofs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_nested", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 interface Plus for Self : Add i64 i64 {}
 struct Box T {value:T}
 impl Plus for Box i64 {fn add(self:Self,rhs:i64)->i64 {self.value+rhs}}
 struct Envelope {item:Box i64}
 fn identity<T>(value:T)->T {value}
 fn make()->!Envelope {Envelope {item:identity(Box {value:7_i64})}}
 fn later()->Future (Box i64) {spawn {Box {value:7_i64}}}
 fn items()->Array (Box i64) {[Box {value:7_i64}]}`, `
 dynimport index.operator_nested.producer.{later,items}
 envelope:=make();value:=(envelope or {err=>raise err}).item
 print(value+2_i64);print(later().value()!!+3_i64)
 values:=items();print((values[0] or {err=>raise err})+4_i64)`)
	want := "9\n10\n11\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_inherited_fields.able", source)); got != want {
		t.Fatalf("dynamic operator inherited fields: %q, want %q", got, want)
	}
}

func TestDynamicNominalOperatorsReturnAndAcceptCallableValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("operator_callbacks", `
 interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
 interface Mul Rhs Result {fn mul(self:Self,rhs:Rhs)->Result}
 struct Box {value:i64}
 impl Add i64 (i64->i64) for Box {fn add(self:Self,rhs:i64)->(i64->i64) {
   offset:=self.value+rhs;return fn(value:i64)->i64 {value+offset}
 }}
 impl Mul (i64->i64) i64 for Box {fn mul(self:Self,rhs:(i64->i64))->i64 {rhs(self.value)}}
 fn make()->Box {Box {value:7_i64}}`, `
 value:=make();callback:=value+3_i64;print(callback(2_i64))
 partial:=callback();print(partial(3_i64));print(value*callback)`)
	want := "12\n13\n17\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operator_callbacks.able", source)); got != want {
		t.Fatalf("dynamic operator callbacks: %q, want %q", got, want)
	}
}
