package graal

import (
	"strings"
	"testing"
)

func TestCallbackForwardStaticAndQualifiedContracts(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"declared_priority", `interface Build{fn build(cb:fn(bool)->i64)->i64};struct Factory;impl Build for Factory{fn build(cb:fn(bool)->i64)->i64{cb(true)}};methods Factory{fn build(cb:fn(i64)->i64)->i64{cb(489_i64)}};fn relay(cb){Factory.build(cb)};fn main(){print(relay(fn(v){v+2_i64}))}`, "491\n"},
		{"named_priority", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;Chosen=impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(497_i64)}};methods Factory{fn feed(self:Self,cb:fn(bool)->i64)->i64{cb(true)}};fn relay(owner:Factory,cb){Chosen.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "499\n"},
		{"view", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(501_i64)}};fn relay(owner:Feed,cb){Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "503\n"},
		{"generic_view", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(507_i64)}};fn relay(owner:Feed,cb){Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "509\n"},
		{"explicit", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(519_i64)}};fn relay(owner:Factory,cb){Feed.feed<i64>(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, "521\n"},
		{"native_result", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;struct Result{value:i64};impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(521_i64)}};fn relay(owner:Factory,cb){Feed.feed(owner,cb)};fn main(){value:=relay(Factory,fn(v){Result{value:v+2_i64}});print(value.value)}`, "523\n"},
	})
}

func TestCallbackForwardStaticRetainsContracts(t *testing.T) {
	for _, source := range []string{
		`interface Build{fn build(cb:fn(bool)->i64)->i64};struct Factory;impl Build for Factory{fn build(cb:fn(bool)->i64)->i64{cb(true)}};methods Factory{fn build(cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(cb:fn(bool)->i64){Factory.build(cb)};fn main(){print(relay(fn(v){1_i64}))}`,
		`interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(owner:Factory,cb:fn(String)->String){Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v}))}`,
		`interface Build{fn build(cb:fn(i64)->i64)->i64};struct Factory;impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(1_i64)}};fn main(){f:=fn(v){v};Factory.build(f);other:fn(String)->String:=f;print(other("word"))}`,
	} {
		if _, err := compileSource("static_contracts.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid static contract accepted: %v", err)
		}
	}
}
