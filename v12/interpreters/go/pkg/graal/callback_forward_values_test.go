package graal

import "testing"

func TestCallbackForwardCallableValues(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"apply_field", `interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(347_i64)}};struct Holder{action:Handler};interface Act{fn action(self:Self,cb:fn(bool)->i64)->i64};impl Act for Holder{fn action(self:Self,cb:fn(bool)->i64)->i64{cb(true)}};fn relay(holder:Holder,cb){holder.action(cb)};fn main(){print(relay(Holder{action:Handler},fn(v){v+2_i64}))}`, "349\n"},
		{"apply_value", `interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(351_i64)}};fn relay(action:Handler,cb){action(cb)};fn main(){print(relay(Handler,fn(v){v+2_i64}))}`, "353\n"},
		{"generic_field", `struct Holder F{action:F};fn relay(holder,cb){holder.action(357_i64,cb)};fn main(){holder:=Holder{action:fn<T,R>(v:T,cb:fn(T)->R)->R{cb(v)}};print(relay(holder,fn(v){v+2_i64}))}`, "359\n"},
		{"handled_field", `struct Holder{action:?(fn(fn(i64)->i64)->i64)};fn relay(holder:Holder,cb){(holder.action or {raise "missing"})(cb)};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(365_i64)}};print(relay(holder,fn(v){v+2_i64}))}`, "367\n"},
		{"safe_field", `struct Holder{action:fn(fn(i64)->i64)->i64};fn relay(holder:?Holder,cb){holder?.action(cb) or {0_i64}};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(371_i64)}};print(relay(holder,fn(v){v+2_i64}));print(relay(nil,fn(v){v+2_i64}))}`, "373\n0\n"},
	})
}
