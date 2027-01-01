package graal

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

type callbackUsageCase struct{ name, source, want string }

// textMethod is a method of able.text.string, which loaded code imports.
var textMethod = regexp.MustCompile(`\.(len_bytes|contains|replace|substring_chars)\(`)

func runCallbackUsageCases(t *testing.T, cases []callbackUsageCase) {
	t.Helper()
	for _, tc := range cases {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				t.Setenv("ABLEGRAAL", buildAblegraal(t))
				source := tc.source
				if dynamic {
					if textMethod.MatchString(source) {
						source = "import able.text.string;" + source
					}
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("usage.callbacks")!;p.def(` + string(quoted) + `)!;dynimport usage.callbacks.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "callback_usage.able", source)); got != tc.want {
					t.Fatalf("callback usage: got %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestCallbackInputUsageForwarding(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"direct", `fn invoke(value:i64,cb){cb(value)};fn main(){print(invoke(7_i64,fn(v){v+2_i64}))}`, "9\n"},
		{"forward", `fn invoke(value:i64,cb){cb(value)};fn relay(value:i64,cb){invoke(value,cb)};fn main(){print(relay(11_i64,fn(v){v+2_i64}))}`, "13\n"},
		{"alias", `fn invoke(value:i64,cb){saved:=cb;again:=saved;again(value)};fn main(){print(invoke(13_i64,fn(v){v+2_i64}))}`, "15\n"},
		{"first_argument", `fn invoke(cb,value:i64){cb(value)};fn relay(cb,value:i64){invoke(cb,value)};fn main(){print(relay(fn(v){v+2_i64},17_i64))}`, "19\n"},
		{"generic", `fn invoke<T,R>(value:T,cb:fn(T)->R)->R{cb(value)};fn relay(value:i64,cb){invoke(value,cb)};fn main(){print(relay(19_i64,fn(v){v+2_i64}))}`, "21\n"},
		{"recursive", `fn invoke(value:i64,cb)->i64{if value>0_i64 {invoke(value-1_i64,cb)} else {cb(23_i64)}};fn main(){print(invoke(2_i64,fn(v){v+2_i64}))}`, "25\n"},
		{"effects", `fn argument()->i64{print("argument");27_i64};fn invoke(value:i64,cb){print("callee");cb(value)};fn main(){print(invoke(argument(),fn(v){print("callback");v+2_i64}))}`, "argument\ncallee\ncallback\n29\n"},
	})
}

func TestCallbackInputUsageStorage(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"stored", `fn invoke(value:i64,cb){cb(value)};fn main(){f:=fn(v){v+2_i64};print(invoke(29_i64,f))}`, "31\n"},
		{"implicit", `fn invoke(value:i64,cb){cb(value)};fn main(){f=fn(v){v+2_i64};print(invoke(31_i64,f))}`, "33\n"},
		{"stored_alias", `fn invoke(value:i64,cb){cb(value)};fn main(){f:=fn(v){v+2_i64};saved:=f;print(invoke(35_i64,saved))}`, "37\n"},
		{"capture", `fn invoke(value:i64,cb){cb(value)};fn main(){offset:=1_i64;f:=fn(v){v+offset};offset=5_i64;print(invoke(34_i64,f))}`, "39\n"},
		{"field", `struct Holder {callback:fn(i64)->i64};fn install(holder:Holder,cb)->void{holder.callback=cb};fn main(){holder:=Holder{callback:fn(v:i64)->i64{v}};install(holder,fn(v){v+2_i64});print(holder.callback(39_i64))}`, "41\n"},
		{"typed_local", `fn invoke(cb){saved:fn(i64)->i64:=cb;saved(41_i64)};fn main(){print(invoke(fn(v){v+2_i64}))}`, "43\n"},
	})
}

func TestCallbackInputUsageMethodsAndContracts(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"method", `struct Box {value:i64};methods Box {fn apply(self:Self,cb){cb(self.value)}};fn main(){print(Box{value:45_i64}.apply(fn(v){v+2_i64}))}`, "47\n"},
		{"generic_method", `struct Box T {value:T};methods Box T {fn apply(self:Self,cb){cb(self.value)}};fn main(){print(Box{value:51_i64}.apply(fn(v){v+2_i64}))}`, "53\n"},
		{"method_store", `struct Holder {callback:fn(i64)->i64};methods Holder {fn #install(cb)->void{#callback=cb}};fn main(){holder:=Holder{callback:fn(v:i64)->i64{v}};holder.install(fn(v){v+2_i64});print(holder.callback(57_i64))}`, "59\n"},
		{"alias_contract", `type Mapper A B = fn(A) -> B;fn invoke<T,R>(value:T,cb:Mapper T R)->R{cb(value)};fn main(){print(invoke(59_i64,fn(v){v+2_i64}))}`, "61\n"},
		{"optional_contract", `fn invoke<R>(value:i64,cb:?(fn(i64)->R))->R{f:=cb or {raise "missing callback"};f(value)};fn main(){print(invoke(65_i64,fn(v){v+2_i64}))}`, "67\n"},
		{"native_result", `struct Box {value:i64};fn invoke(value:i64,cb){cb(value)};fn main(){box:=invoke(69_i64,fn(v){Box{value:v+2_i64}});print(box.value)}`, "71\n"},
	})
}
