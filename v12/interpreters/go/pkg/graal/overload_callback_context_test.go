package graal

import (
	"strings"
	"testing"
)

func TestOverloadCallbackBodyCompatibility(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"generic", `fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn main(){print(choose(95_i64,fn(v){v+2_i64}))}`, "97\n"},
		{"unannotated", `fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose(value:i64,cb){cb(value)};fn main(){print(choose(99_i64,fn(v){v+2_i64}))}`, "101\n"},
		{"reordered", `fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn main(){print(choose(101_i64,fn(v){v+2_i64}));print(choose(1_i64,fn(v){v>0_i64}))}`, "103\ntrue\n"},
		{"shorthand", `fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn main(){print(choose(105_i64,{v=>v+2_i64}))}`, "107\n"},
		{"native_result", `struct Box {value:i64};fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn main(){box:=choose(107_i64,fn(v){Box{value:v+2_i64}});print(box.value)}`, "109\n"},
		{"stored_result", `fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn main(){answer:=choose(129_i64,fn(v){v+2_i64});print(answer)}`, "131\n"},
	})
}

func TestOverloadCallbackContextPreservesCalls(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"effects", `fn argument()->i64{print("argument");109_i64};fn choose(value:i64,cb:fn(i64)->bool)->bool{print("wrong");cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{print("callee");cb(value)};fn main(){offset:=1_i64;f:=fn(v:i64)->i64{v+offset};offset=3_i64;print(choose(argument(),fn(v){print("callback");f(v)}))}`, "argument\ncallee\ncallback\n112\n"},
		{"void", `fn choose(cb:fn(i64)->void)->String{cb(1_i64);"void"};fn choose<R>(cb:fn(i64)->R)->String{"generic"};fn main(){print(choose(fn(v){print(v);v+2_i64}))}`, "1\nvoid\n"},
		{"result_context", `fn none<T>()->?T{nil};fn choose(cb:fn(i64)->?String)->String{cb(1_i64) or {"optional"}};fn choose<R>(cb:fn(i64)->R)->String{"generic"};fn main(){print(choose(fn(v){none()}))}`, "optional\n"},
		{"method", `struct Box {value:i64};methods Box {fn choose(self:Self,cb:fn(i64)->bool)->bool{cb(self.value)};fn choose<R>(self:Self,cb:fn(i64)->R)->R{cb(self.value)}};fn main(){print(Box{value:111_i64}.choose(fn(v){v+2_i64}))}`, "113\n"},
		{"ufcs", `fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)};fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)};fn main(){print(125_i64.choose(fn(v){v+2_i64}))}`, "127\n"},
	})
}

func TestOverloadCallbackRetainsStaticContracts(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{`fn choose(cb:fn(i64)->bool)->bool{cb(1_i64)};fn choose<R>(cb:fn(i64)->R)->R{cb(1_i64)};fn main(){print(choose(fn(v:i64)->bool{v+2_i64}))}`, "no overloads match"},
		{`fn choose(cb:fn(i64)->i32)->i32{cb(1_i64)};fn choose(cb:fn(i64)->i64)->i64{cb(1_i64)};fn main(){print(choose(fn(v){0}))}`, "Ambiguous overload"},
		{`fn choose(cb:fn(i64)->i64)->i64{cb(1_i64)};fn choose<R>(cb:fn(i64)->R)->String{"generic"};fn wants()->String{choose(fn(v){v+2_i64})};fn main(){print(wants())}`, ""},
	} {
		_, err := compileSource("callback_overload_contract.able", []byte(tc.source))
		if err == nil || strings.Contains(err.Error(), "parser:") || tc.message != "" && !strings.Contains(err.Error(), tc.message) {
			t.Fatalf("invalid callback contract: expected %q, got %v", tc.message, err)
		}
	}
}

func TestOverloadCallbackDeclarationHomes(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"helpers.able": `package helpers
private type Count = i64
private fn plus(value:Count)->Count{value+3_i64}
fn choose(value:Count,cb:fn(Count)->bool)->bool{cb(value)}
fn choose<R>(value:Count,cb:fn(Count)->R)->R{cb(value)}
fn test()->i64{choose(135_i64,fn(v){plus(v)})}`,
		"main.able": `import collisions.helpers.{choose::apply,test}
type Count = String
fn plus(value:String)->String{value}
fn choose(value:String)->String{value}
fn main(){print(test());print(apply(139_i64,fn(v){v+2_i64}))}`,
	})
	runImplementationEntry(t, entry, "138\n141\n")
}

func TestOverloadCallbackRetainsPrivateProofs(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)}
fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)}`,
		"a.able": `package a
import collisions.contracts.{Score,choose}
private impl Score for i64 {fn score(self:Self)->i64{self+100_i64}}
fn test()->i64{choose(43_i64,fn(v){v.score()})}`,
		"b.able": `package b
import collisions.contracts.{Score,choose}
private impl Score for i64 {fn score(self:Self)->i64{self+200_i64}}
fn test()->i64{choose(49_i64,fn(v){v.score()})}`,
		"main.able": `import collisions.a.{test::a}
import collisions.b.{test::b}
fn main(){print(a());print(b());print(a());print(b())}`,
	})
	runImplementationEntry(t, entry, "143\n249\n143\n249\n")
}
