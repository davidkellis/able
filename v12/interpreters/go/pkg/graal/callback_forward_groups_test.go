package graal

import (
	"strings"
	"testing"
)

const callbackForwardChoices = `fn choose(v:i64,cb:fn(i64)->i64)->i64{cb(v)}
fn choose(v:String,cb:fn(String)->String)->String{cb(v)};`

func TestCallbackForwardGroupsKnownArguments(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"integer", callbackForwardChoices + `fn relay(v:i64,cb){choose(v,cb)};fn main(){print(relay(157_i64,fn(v){v+2_i64}))}`, "159\n"},
		{"text", callbackForwardChoices + `fn relay(v:String,cb){choose(v,cb)};fn main(){print(relay("word",fn(v){v+"!"}))}`, "word!\n"},
		{"first", `fn choose(cb:fn(i64)->i64,v:i64)->i64{cb(v)};fn choose(cb:fn(String)->String,v:String)->String{cb(v)};fn relay(cb,v:i64){choose(cb,v)};fn main(){print(relay(fn(v){v+2_i64},167_i64))}`, "169\n"},
		{"nullable", `fn choose(v:i64,cb:fn(i64)->i64,tag:?String)->i64{cb(v)};fn choose(v:String,cb:fn(String)->String,tag:?String)->String{cb(v)};fn relay(v:i64,cb){choose(v,cb)};fn main(){print(relay(171_i64,fn(v){v+2_i64}))}`, "173\n"},
		{"explicit", `fn choose<T>(v:T,cb:fn(i64)->i64)->i64{cb(177_i64)};fn choose(v:String,cb:fn(String)->String)->String{cb(v)};fn relay(v:i64,cb){choose<i64>(v,cb)};fn main(){print(relay(1_i64,fn(v){v+2_i64}))}`, "179\n"},
		{"future", callbackForwardChoices + `fn relay(v:Future i64,cb){choose(v.value()!!,cb)};fn main(){task:=spawn{179_i64};print(relay(task,fn(v){v+2_i64}))}`, "181\n"},
	})
}

func TestCallbackForwardGroupsStorageAndResults(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"stored", callbackForwardChoices + `fn main(){f:=fn(v){v+2_i64};print(choose(161_i64,f))}`, "163\n"},
		{"alias", callbackForwardChoices + `fn main(){offset:=1_i64;f:=fn(v){v+offset};saved:=f;offset=5_i64;print(choose(176_i64,saved))}`, "181\n"},
		{"result", `fn choose(v:i64,cb:fn(i64)->bool)->bool{cb(v)};fn choose<R>(v:i64,cb:fn(i64)->R)->R{cb(v)};fn relay(v:i64,cb){choose(v,cb)};fn main(){print(relay(151_i64,fn(v){v+2_i64}))}`, "153\n"},
		{"chain", callbackForwardChoices + `fn relay(v:i64,cb){saved:=cb;choose(v,saved)};fn again(v:i64,cb){relay(v,cb)};fn main(){print(again(189_i64,fn(v){v+2_i64}))}`, "191\n"},
		{"nominal", `struct Box{value:i64};fn choose(v:i64,cb:fn(i64)->bool)->bool{cb(v)};fn choose<R>(v:i64,cb:fn(i64)->R)->R{cb(v)};fn relay(v:i64,cb){choose(v,cb)};fn main(){box:=relay(191_i64,fn(v){Box{value:v+2_i64}});print(box.value)}`, "193\n"},
	})
}

func TestCallbackForwardGroupsAvailableBounds(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"ordinary", `interface Mark{fn mark(self:Self)->i64};fn choose<T:Mark>(v:T,cb:fn(bool)->i64)->i64{cb(true)};fn choose(v:i64,cb:fn(i64)->i64)->i64{cb(v)};fn relay(v:i64,cb){choose(v,cb)};fn main(){print(relay(195_i64,fn(v){v+2_i64}))}`, "197\n"},
		{"dependent", `interface Mark U{fn mark(self:Self,hint:U)->i64};fn choose<T,U>(v:T,hint:U,cb:fn(bool)->i64)->i64 where T:Mark U{cb(true)};fn choose(v:i64,hint:String,cb:fn(i64)->i64)->i64{cb(v)};fn relay(v:i64,cb){choose(v,"hint",cb)};fn main(){print(relay(197_i64,fn(v){v+2_i64}))}`, "199\n"},
		{"valid", `interface Mark U{fn mark(self:Self,hint:U)->i64};struct Token;impl Mark String for Token{fn mark(self:Self,hint:String)->i64{1_i64}};fn choose<T,U>(v:T,hint:U,cb:fn(bool)->i64)->i64 where T:Mark U{cb(true)};fn choose(v:i64,hint:String,cb:fn(i64)->i64)->i64{cb(v)};fn relay(v:Token,cb){choose(v,"hint",cb)};fn main(){print(relay(Token,fn(v){if v{211_i64}else{0_i64}}))}`, "211\n"},
		{"other_lambda", `fn choose(maker:fn(i64)->bool,cb:fn(bool)->i64)->i64{cb(maker(1_i64))};fn choose<R>(maker:fn(i64)->R,cb:fn(R)->i64)->i64{cb(maker(1_i64))};fn relay(cb){choose(fn(v){v+2_i64},cb)};fn main(){print(relay(fn(v){v+2_i64}))}`, "5\n"},
		{"recursive_contract", `fn choose(make:fn()->i64,cb:fn(i64)->i64)->i64{cb(make())};fn choose(make:fn()->bool,cb:fn(bool)->i64)->i64{cb(make())};fn relay(cb)->i64{choose(fn()->i64{relay(fn(v){v})},cb)};fn check(enabled:bool){if enabled{print(relay(fn(v){v}))}};fn main(){check(false);print("ready")}`, "ready\n"},
	})
}

func TestCallbackForwardGroupsKeepMonomorphicInputs(t *testing.T) {
	for _, source := range []string{
		callbackForwardChoices + `fn main(){f:=fn(v){v};choose(1_i64,f);choose("word",f)}`,
		`fn choose(v:i64,cb:fn(i32)->i32)->i32{cb(1_i32)};fn choose(v:i64,cb:fn(i64)->i64)->i64{cb(v)};fn relay(v:i64,cb){choose(v,cb)};fn main(){print(relay(1_i64,fn(v){v}))}`,
	} {
		if _, err := compileSource("conflicting_forwarded_inputs.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("incompatible callback inputs were guessed: %v", err)
		}
	}
}
