package graal

import (
	"encoding/json"
	"testing"
)

func TestCallbackForwardDynamicWrappedValues(t *testing.T) {
	for _, tc := range []callbackUsageCase{
		{"function", `struct Holder{action:?(fn(fn(i64)->i64)->i64)};fn relay(holder:Holder,cb){holder.action(cb)};fn run(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(417_i64)}};print(relay(holder,fn(v){v+2_i64}))}`, "419\n"},
		{"apply", `interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(429_i64)}};struct Holder{action:?Handler};interface Act{fn action(self:Self,cb:fn(i64)->i64)->i64};impl Act for Holder{fn action(self:Self,cb:fn(i64)->i64)->i64{cb(431_i64)}};fn relay(holder:Holder,cb){holder.action(cb)};fn run(){print(relay(Holder{action:Handler},fn(v){v+2_i64}));print(relay(Holder{action:nil},fn(v){v+2_i64}))}`, "431\n433\n"},
		{"generic", `struct Holder F{action:?F};fn relay(holder,cb){holder.action(441_i64,cb)};fn run(){holder:=Holder{action:fn<T,R>(v:T,cb:fn(T)->R)->R{cb(v)}};print(relay(holder,fn(v){v+2_i64}))}`, "443\n"},
		{"snapshot", `struct Holder{action:?(fn(fn(i64)->i64)->i64)};fn make(holder:Holder,cb:fn(i64)->i64)->fn(i64)->i64{print("argument");holder.action=fn(cb:fn(i64)->i64)->i64{cb(999_i64)};cb};fn relay(holder:Holder,cb){holder.action(make(holder,cb))};fn run(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{print("original");cb(447_i64)}};print(relay(holder,fn(v){v+2_i64}))}`, "argument\noriginal\n449\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			quoted, _ := json.Marshal(tc.source)
			source := `fn main(){p:=dyn.def_package("usage.values")!;p.def(` + string(quoted) + `)!;dynimport usage.values.{run};run()}`
			if got := runJar(t, graalJava(t), compileJar(t, "wrapped_values.able", source)); got != tc.want {
				t.Fatalf("wrapped values: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCallbackForwardCallableFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_07_forwarded_callable_values/main.able", "349\n353\n359\n367\n373\n0\n379\n")
}
