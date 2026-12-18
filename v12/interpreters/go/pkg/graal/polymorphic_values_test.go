package graal

import "testing"

func TestPolymorphicValueReturnAndOuterType(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_outer", "",
		`fn make()->i32 {0};fn factory<T>(seed:T) {return fn<U>(value:U)->T {print(value);seed}}`,
		"make,factory", `first:=factory("first");second:=factory(false);print(first(7_i64));print(second("second"));print(first(true))`,
		"7\nfirst\nsecond\nfalse\ntrue\nfirst\n",
	}})
}

func TestPolymorphicValueStaticProducer(t *testing.T) {
	source := `struct Holder F {call:F}
fn main()->void {
 count:=0
 read:=fn<T>(value:T)->T {count+=1;print(count);value}
 h:=__able_channel_new(1)
 __able_channel_send(h,Holder {call:read})
 p:=dyn.def_package("polymorphic.static.consumer")or{e=>raise e}
 p.def("fn consume(h:i64)->void{value:=__able_channel_receive(h)or{e=>raise e};print(value.call(7_i64));print(value.call(\"text\"));void}")or{e=>raise e}
 dynimport polymorphic.static.consumer.{consume}
 consume(h);print(count)
}`
	runScopedSource(t, source, "1\n7\n2\ntext\n2\n", true)
}

func TestPolymorphicValuePrimitiveCaptureCells(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_primitives", "",
		`struct Holder F {call:F}; fn make() {n:=0_i8;f:=0.0_f32;d:=0.0;flag:=false;text:="";Holder {call:fn<T>(value:T)->T {n+=1_i8;f+=0.5_f32;d+=0.25;flag=!flag;text=text+"x";print(n);print(f);print(d);print(flag);print(text);value}}}`,
		"make", `print(box.call(7_i64));print(box.call("done"))`,
		"1\n0.5\n0.25\ntrue\nx\n7\n2\n1.0\n0.5\nfalse\nxx\ndone\n",
	}})
}

func TestPolymorphicValueNominalCaptureAliases(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_nominal", "",
		`struct State {n:i64};struct Holder F {call:F,state:State};fn make(){state:=State {n:10_i64};Holder {state,call:fn<T>(value:T)->T {state.n+=1_i64;print(state.n);value}}}`,
		"make", `print(box.call(7_i64));box.state.n=20_i64;print(box.call("text"));print(box.state.n)`,
		"11\n7\n21\ntext\n21\n",
	}})
}

func TestPolymorphicValueRetainsPrivateScopeAndGlobals(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_scope", "",
		`count:=0_i64;offset:=10_i64;private fn bump()->i64 {count+=1_i64;count+offset};struct Holder F {call:F};fn identity<T>(value:T)->T {print(bump());value};fn make(){Holder {call:identity}};fn read()->i64 {count}`,
		"make,read", `print(box.call(7_i64));print(box.call("text"));print(read())`,
		"11\n7\n12\ntext\n2\n",
	}})
}

func TestPolymorphicValueCallerPreparation(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_prepare", "",
		`count:=0_i64;struct Holder F {call:F};fn identity<T>(value:T)->T {count+=1_i64;value};fn make(){Holder {call:identity}};fn read()->i64 {count}`,
		"make,read", `do {spawn box.call<i64>(do {print("argument");"wrong"});print("wrong")} rescue {case _:Error=>print("caller")};print(read());task:=spawn box.call<i64>(7);print(task.value() or {e=>raise e});print(read())`,
		"argument\ncaller\n0\n7\n1\n",
	}})
}

func TestPolymorphicValueTransparentOutcomes(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_outcomes", "",
		"struct Holder F {call:F};fn identity<T>(value:T)->T {value};fn make(){Holder {call:identity}};struct Problem {code:i32};impl Error for Problem {fn message(self:Self)->String {`code ${self.code}`};fn cause(self:Self)->?Error {nil}};fn failure()->Problem {Problem {code:17}}",
		"make,failure", `print(box.call<void>(void) or {"wrong"});print(box.call<bool>(false) or {true});print(box.call<nil>(nil) or {"missing"});problem:=failure();result:=box.call<!void>(problem);print(result or {e=>e.message()});problem.code=19;print(result or {e=>e.message()})`,
		"void\nfalse\nmissing\ncode 17\ncode 19\n",
	}})
}
