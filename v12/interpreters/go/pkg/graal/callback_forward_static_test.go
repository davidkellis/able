package graal

import "testing"

func TestCallbackForwardStaticAndQualified(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"concrete", `interface Build{fn build(cb:fn(i64)->i64)->i64};struct Factory;impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(467_i64)}};fn relay(cb)->i64{Factory.build(cb)};fn main(){print(relay(fn(v){v+2_i64}))}`, "469\n"},
		{"constrained", `interface Build{fn build(cb:fn(i64)->i64)->i64};struct Factory;impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(467_i64)}};fn relay<T:Build>(cb)->i64{T.build(cb)};fn main(){print(relay<Factory>(fn(v){v+2_i64}))}`, "469\n"},
		{"named", `interface Build{fn build(cb:fn(i64)->i64)->i64};struct Factory;Named = impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(467_i64)}};fn relay(cb)->i64{Named.build(cb)};fn main(){print(relay(fn(v){v+2_i64}))}`, "469\n"},
		{"qualified", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(477_i64)}};fn relay(owner:Factory,cb)->i64{Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "479\n"},
		{"qualified_generic", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(485_i64)}};fn relay(owner:Factory,cb){Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "487\n"},
	})
}

func TestCallbackForwardStaticFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/10_03_forwarded_static_callbacks/main.able", "469\n471\n479\n")
}
