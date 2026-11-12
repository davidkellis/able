package graal

import "testing"

func TestPolymorphicUnusedParameterKeepsExplicitAndRepeatedBindings(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"polymorphic_unused_explicit", "", `struct Holder F{call:F};fn ignore<T>(value:T)->i64{7_i64};fn make(){Holder{call:ignore}}`, "make", `print(box.call("text"));do{print(box.call<i64>("wrong"))}rescue{case _:Error=>print("rejected")};print(box.call<i64>(7_i8))`, "7\nrejected\n7\n"},
		{"polymorphic_unused_repeated", "", `struct Holder F{call:F};fn ignore<T>(a:T,b:T)->i64{7_i64};fn make(){Holder{call:ignore}}`, "make", `a:=dyn.eval("7_i8")or{nil};b:=dyn.eval("false")or{nil};do{print(box.call(a,b))}rescue{case _:Error=>print("rejected")};print(box.call(a,a))`, "rejected\n7\n"},
		{"polymorphic_unused_bound", "", `interface Mark{fn mark(self:Self)->void};struct Holder F{call:F};fn ignore<T:Mark>(value:T)->i64{7_i64};fn make(){Holder{call:ignore}}`, "make", `value:=dyn.eval("7_i8")or{nil};do{print(box.call(value))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
	})
}

func TestPolymorphicImplicitMemberUsesOriginalFirstParameter(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_implicit", "", `struct Item{n:i64};struct Holder F{call:F};fn read<T>(value:T)->i64{#n};fn make(){Holder{call:read}};fn item()->Item{Item{n:17_i64}}`, "make,item", `print(box.call(item()))`, "17\n",
	}})
}

func TestPolymorphicUnusedParameterKeepsUnobservedFutureHandle(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_unused_future", `import able.kernel.{Channel}`, `struct Holder F{call:F};fn ignore<T>(value:T)->i64{7_i64};fn make(){Holder{call:ignore}}`, "make", `gate:Channel i32:=Channel.new(1);task:Future i64:=spawn do{gate.receive();23_i64};print(box.call(task));print("unobserved");gate.send(1);print(task.value())`, "7\nunobserved\n23\n",
	}})
}
