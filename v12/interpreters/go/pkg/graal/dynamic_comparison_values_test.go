package graal

import "testing"

func TestDynamicNominalComparisonsUseDeclaredProtocols(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_basic", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 struct Greater;struct Less;struct Equal
 union Ordering = Greater | Less | Equal
 interface PartialOrd Rhs {fn partial_cmp(self:Self,rhs:Rhs)->Ordering}
 struct Box {value:i64}
 impl PartialEq i64 for Box {fn eq(self:Self,rhs:i64)->bool {print("eq");self.value==rhs}}
 impl PartialOrd i64 for Box {fn partial_cmp(self:Self,rhs:i64)->Ordering {
   print("cmp");if self.value < rhs {Less} else {if self.value > rhs {Greater} else {Equal}}
 }}
 fn make()->Box {Box {value:7_i64}}`, `
 value:=make();print(value==7_i32);print(value!=7);print(value!=9)
 print(value < 8);print(value <= 7);print(value > 6);print(value >= 7)
 print(value < 7);print(value > 7);print(value <= 6);print(value >= 8)`)
	want := "eq\ntrue\neq\nfalse\neq\ntrue\ncmp\ntrue\ncmp\ntrue\ncmp\ntrue\ncmp\ntrue\ncmp\nfalse\ncmp\nfalse\ncmp\nfalse\ncmp\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_nominal_comparisons.able", source)); got != want {
		t.Fatalf("dynamic nominal comparisons: %q, want %q", got, want)
	}
}

func TestDynamicComparisonsResolveIntegerLiteralContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_literals", `
 fn make()->u8 {255_u8}
 fn big()->u128 {340282366920938463463374607431768211455_u128}
 fn large()->i64 {3000000000_i64}
 fn single()->f32 {16777216.0_f32}`, `
 value:=make();print(value==255);print(255==value)
 do {print(value==256)} rescue {case _:Error=>print("range")}
 do {print(256==value)} rescue {case _:Error=>print("left range")}
 print(value < 256_i32)
 dynimport index.compare_literals.producer.{big,large,single}
 wide:=big();print(wide==340282366920938463463374607431768211455)
 print(340282366920938463463374607431768211455==wide)
 print(3000000000==large());print(large()==3000000000)
 print(single()==16777217);print(16777217==single())`)
	want := "true\ntrue\nrange\nleft range\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_literal_context.able", source)); got != want {
		t.Fatalf("dynamic comparison literal context: %q, want %q", got, want)
	}
}

func TestDynamicComparisonsPreserveFutureArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_future", `
 import able.kernel.{Channel}
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 gate:Channel i32:=Channel.new(0)
 struct Box {value:i64}
 impl PartialEq (Future i64) for Box {fn eq(self:Self,rhs:Future i64)->bool {print("eq");gate.send(1);self.value==rhs}}
 fn make()->Box {Box {value:7_i64}}
 fn later()->Future i64 {spawn {gate.receive();7_i64}}
 fn await_value()->i64 {gate.receive();7_i64}
 fn table()->Array i64 {[0_i64]}`, `
 dynimport index.compare_future.producer.{later,await_value,table}
 value:=make();waiting:=later();print(value==waiting);print(value!=later())
 typed:Future i64:=spawn {await_value()}
 print((table()[99]+=typed) or {err=>"bounds"});print(value==typed)`)
	want := "eq\ntrue\neq\nfalse\nbounds\neq\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_future_arguments.able", source)); got != want {
		t.Fatalf("dynamic comparison Future arguments: %q, want %q", got, want)
	}
}

func TestDynamicNominalComparisonsPreferStrongerProtocols(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_strong", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 interface Eq for Self : PartialEq Self {fn eq(self:Self,rhs:Self)->bool}
 struct Equal;struct Greater;struct Less
 union Ordering = Equal | Greater | Less
 interface PartialOrd Rhs {fn partial_cmp(self:Self,rhs:Rhs)->Ordering}
 interface Ord for Self : PartialOrd Self {fn cmp(self:Self,rhs:Self)->Ordering}
 struct Box {value:i64,stamp:i64}
 impl Eq for Box {fn eq(self:Self,rhs:Self)->bool {print("eq");self.value==rhs.value}}
 impl Ord for Box {
  fn cmp(self:Self,rhs:Self)->Ordering {print("ord");if self.value < rhs.value {Less} else {if self.value > rhs.value {Greater} else {Equal}}}
  fn partial_cmp(self:Self,rhs:Self)->Ordering {print("partial");if self.value < rhs.value {Less} else {if self.value > rhs.value {Greater} else {Equal}}}
 }
 methods Box {fn eq(self:Self,rhs:Self)->bool {print("wrong");false}}
 fn make()->Box {Box {value:7_i64,stamp:1_i64}}
 fn same()->Box {Box {value:7_i64,stamp:2_i64}}
 fn greater()->Box {Box {value:9_i64,stamp:3_i64}}`, `
 dynimport index.compare_strong.producer.{same,greater}
 value:=make();other:=same();print(value==other);print(value!=other)
 print(value < greater());print(value <= other);print(greater() > value);print(value >= other)`)
	want := "eq\ntrue\neq\nfalse\nord\ntrue\nord\ntrue\nord\ntrue\nord\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_strong_protocols.able", source)); got != want {
		t.Fatalf("dynamic comparison protocol priority: %q, want %q", got, want)
	}
}

func TestDynamicNominalComparisonsCheckArgumentsAfterEffects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_arguments", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 struct Box {value:u8}
 impl PartialEq u8 for Box {fn eq(self:Self,rhs:u8)->bool {print("eq");self.value==rhs}}
 fn make()->Box {Box {value:2_u8}}`, `
 value:=make()
 fn left(){print("left");value}
 fn right()->i32 {print("right");2_i32}
 do {print(left()==right())} rescue {case _:Error=>print("no narrowing")}
 do {print(value==300)} rescue {case _:Error=>print("range")}
 do {print(value==false)} rescue {case _:Error=>print("type")}
 print(value==2)`)
	want := "left\nright\nno narrowing\nrange\ntype\neq\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_argument_checks.able", source)); got != want {
		t.Fatalf("dynamic comparison argument checks: %q, want %q", got, want)
	}
}

func TestDynamicNominalComparisonsSupportNilContractsAndPresence(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_nil", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 struct Box {}
 impl PartialEq nil for Box {fn eq(self:Self,rhs:nil)->bool {print("nil eq");false}}
 fn make()->Box {Box {}}
 fn maybe()->?Box {Box {}}`, `
 dynimport index.compare_nil.producer.{maybe}
 value:=make();print(value==nil);print(value!=nil)
 optional:=maybe();print(optional==nil);print(optional!=nil)
 print((optional or {err=>raise err})==nil)`)
	want := "nil eq\nfalse\nnil eq\ntrue\nfalse\ntrue\nnil eq\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_nil_contracts.able", source)); got != want {
		t.Fatalf("dynamic comparison nil contracts: %q, want %q", got, want)
	}
}

func TestDynamicComparisonsKeepPrimitiveSemantics(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_primitives", `
 fn make()->f64 {(-1.0)^0.5}
 fn zero()->f32 {-0.0_f32}
 fn text()->String {"\u{E000}"}
 fn wide()->u128 {340282366920938463463374607431768211455_u128}
 fn negative()->i128 {-1_i128}
 fn empty()->?i64 {nil}
 fn letter()->char {'a'}`, `
 dynimport index.compare_primitives.producer.{zero,text,wide,negative,empty,letter}
 value:=make();print(value==value);print(value!=value)
 print(value < value);print(value <= value);print(value > value);print(value >= value)
 print(zero()==0);print(0==zero());print(text() < "\u{1F600}")
 print(wide() > negative());print(negative() < wide())
 print(empty()==nil);print(nil!=empty());print(value==nil)
 print(letter()=='a');print(letter() < 'z')`)
	want := "false\ntrue\nfalse\nfalse\nfalse\nfalse\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\nfalse\nfalse\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_primitives.able", source)); got != want {
		t.Fatalf("dynamic comparison primitives: %q, want %q", got, want)
	}
}

func TestDynamicNominalComparisonsFollowInheritedGenericFields(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_fields", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 interface Eq for Self : PartialEq Self {fn eq(self:Self,rhs:Self)->bool}
 interface Comparable for Self : Eq {}
 struct Box T {value:T}
 impl Comparable for Box i64 {fn eq(self:Self,rhs:Self)->bool {print("eq");self.value==rhs.value}}
 left:=Box {value:7_i64};right:=Box {value:7_i64}
 struct Pair {left:Box i64,right:Box i64}
 fn make()->Pair {Pair {left,right}}
 fn mutate()->void {right.value=9_i64}`, `
 dynimport index.compare_fields.producer.{mutate}
 pair:=make();left:=pair.left;right:=pair.right
 print(left==right);mutate();print(left==right);print(left!=right)
 print(left==left)`)
	// Spec 14.1.5: for an Eq type, identical operands are equal without eq.
	want := "eq\ntrue\neq\nfalse\neq\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_generic_fields.able", source)); got != want {
		t.Fatalf("dynamic comparison inherited fields: %q, want %q", got, want)
	}
}

func TestDynamicNominalComparisonsPreserveErrorsAndRequireProofs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("compare_errors", `
 interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
 struct Missing {code:i64}
 impl Error for Missing {fn message(self:Self)->String {`+"`"+`stop ${self.code}`+"`"+`};fn cause(self:Self)->?Error {nil}}
 problem:=Missing {code:41_i64}
 struct Box {}
 impl PartialEq i64 for Box {fn eq(self:Self,rhs:i64)->bool {raise problem}}
 struct Silent {}
 methods Silent {fn eq(self:Self,rhs:i64)->bool {print("wrong");true};fn cmp(self:Self,rhs:i64)->i64 {print("wrong order");0_i64}}
 Hidden=impl PartialEq i64 for Silent {fn eq(self:Self,rhs:i64)->bool {print("wrong named");true}}
 fn make()->Box {Box {}}
 fn silent()->Silent {Silent {}}
 fn bump()->void {problem.code+=1_i64}`, `
 dynimport index.compare_errors.producer.{bump,silent}
 value:=make()
 fn capture()->!bool {do {value==1_i64} rescue {case err:Error=>err}}
 result:=capture();print(result or {err=>err.message()});bump();print(result or {err=>err.message()})
 quiet:=silent();fn right()->i64 {print("rhs");1_i64}
 do {print(quiet==right())} rescue {case _:Error=>print("no Eq")}
 do {print(quiet < 1_i64)} rescue {case _:Error=>print("no Ord")}`)
	want := "stop 41\nstop 42\nrhs\nno Eq\nno Ord\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_comparison_errors_and_proofs.able", source)); got != want {
		t.Fatalf("dynamic comparison errors and proofs: %q, want %q", got, want)
	}
}
