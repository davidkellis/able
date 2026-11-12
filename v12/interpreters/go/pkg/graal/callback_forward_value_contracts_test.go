package graal

import (
	"strings"
	"testing"
)

func TestCallbackForwardValueProtocolAndEffects(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"partial_value", `fn relay(action:fn(fn(i64)->i64,i64)->i64,cb){f:=action(cb);f(411_i64)};fn main(){print(relay(fn(cb:fn(i64)->i64,v:i64)->i64{cb(v)},fn(v){v+2_i64}))}`, "413\n"},
		{"interface", `interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(381_i64)}};fn relay(action:Apply (fn(i64)->i64) i64,cb){action(cb)};fn main(){print(relay(Handler,fn(v){v+2_i64}))}`, "383\n"},
		{"generic_value", `fn relay(action,cb){action(387_i64,cb)};fn main(){action:=fn<T,R>(v:T,cb:fn(T)->R)->R{cb(v)};print(relay(action,fn(v){v+2_i64}))}`, "389\n"},
		{"closed_value", `fn relay(action:fn(fn(i64)->i64)->i64,cb){action(cb)};fn main(){print(relay(fn(cb:fn(i64)->i64)->i64{cb(395_i64)},fn(v){v+2_i64}))}`, "397\n"},
		{"safe_effects", `struct Holder{action:fn(fn(i64)->i64)->i64};fn make(cb:fn(i64)->i64)->fn(i64)->i64{print("argument");cb};fn receiver(holder:?Holder)->?Holder{print("receiver");holder};fn relay(holder:?Holder,cb){receiver(holder)?.action(make(cb)) or {0_i64}};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{print("callee");cb(399_i64)}};print(relay(holder,fn(v){print("callback");v+2_i64}));print(relay(nil,fn(v){v+2_i64}))}`, "receiver\nargument\ncallee\ncallback\n401\nreceiver\n0\n"},
		{"handled_result", `struct Holder{action:!(fn(fn(i64)->i64)->i64)};fn relay(holder:Holder,cb){(holder.action or {err=>raise err})(cb)};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(407_i64)}};print(relay(holder,fn(v){v+2_i64}))}`, "409\n"},
	})
}

func TestCallbackForwardValueRetainsContracts(t *testing.T) {
	for _, source := range []string{
		`struct Handler;methods Handler{fn apply(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(action:Handler,cb){action(cb)};fn main(){print(relay(Handler,fn(v){v+2_i64}))}`,
		`interface Other{fn apply(self:Self,cb:fn(i64)->i64)->i64};struct Handler;impl Other for Handler{fn apply(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(action:Handler,cb){action(cb)};fn main(){print(relay(Handler,fn(v){v+2_i64}))}`,
		`struct Handler;fn apply(self:Handler,cb:fn(i64)->i64)->i64{cb(1_i64)};fn relay(action:Handler,cb){action(cb)};fn main(){print(relay(Handler,fn(v){v+2_i64}))}`,
		`struct Holder{action:?(fn(fn(i64)->i64)->i64)};fn relay(holder:Holder,cb){holder.action(cb)};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(1_i64)}};print(relay(holder,fn(v){v+2_i64}))}`,
		`interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(1_i64)}};fn relay(action:Handler,cb:fn(String)->String){action(cb)};fn main(){print(relay(Handler,fn(v){v}))}`,
		`struct Holder{action:fn(fn(i64)->i64)->i64};fn main(){holder:=Holder{action:fn(cb:fn(i64)->i64)->i64{cb(1_i64)}};f:=fn(v){v};holder.action(f);other:fn(String)->String:=f;print(other("word"))}`,
	} {
		if _, err := compileSource("value_contracts.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid callable contract accepted: %v", err)
		}
	}
}
