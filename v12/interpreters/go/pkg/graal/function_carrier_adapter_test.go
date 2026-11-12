package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestEquivalentFunctionCarriers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"escaping", `fn make(seed:i64)->(()->(i64|void)){x:=void;read:=fn(){x};x=seed;read};fn main(){a:=make(71_i64);b:=make(73_i64);print(a());print(b());print(a())}`, "71\n73\n71\n"},
		{"argument_alias", `fn accept(f:()->(i64|void))->String{f() match{case void=>"unit",case n:i64=>"integer"}};fn main(){x:=void;read:=fn(){x};alias:=read;x=83_i64;print(accept(read));x=void;print(accept(alias));x=89_i64;print(accept(alias))}`, "integer\nunit\ninteger\n"},
		{"nominal_field", `struct Holder{read:()->(i64|void)};fn box()->Holder{x:=void;read:=fn(){x};x=97_i64;Holder{read:read}};fn main(){a:=box();b:=a;print(a.read());print(b.read())}`, "97\n97\n"},
		{"parameter_order", `fn invoke(f:(i64|void)->String)->String{f(101_i64)};fn main(){f:=fn(value:void|i64)->String{value match{case void=>"unit",case n:i64=>"integer"}};print(invoke(f))}`, "integer\n"},
		{"wide_parameters", `fn invoke(f:(i64,void|i64,i128,f64)->i128)->i128{f(103_i64,107_i64,109_i128,1.5_f64)};fn main(){f:=fn(a:i64,b:i64|void,c:i128,d:f64)->i128{print(a);print(b match{case n:i64=>n,case _=>0_i64});print(d);c};print(invoke(f))}`, "103\n107\n1.5\n109\n"},
		{"nested_result", `fn make(seed:i64)->(()->(()->(i64|void))){x:=void;inner:=fn(){x};outer:=fn(){inner};x=113_i64;outer};fn main(){a:=make(0_i64);print(a()());print(a()())}`, "113\n113\n"},
		{"nested_parameter", `fn invoke(f:((i64|void)->String)->String)->String{f(fn(v:i64|void)->String{v match{case void=>"unit",case n:i64=>"integer"}})};fn main(){outer:=fn(f:(void|i64)->String)->String{f(127_i64)};print(invoke(outer))}`, "integer\n"},
		{"optional_result", `fn accept(f:()->?(i64|void))->String{value:=f();value match{case nil=>"nil",case void=>"unit",case n:i64=>"integer"}};fn main(){x:?(void|i64):=131_i64;read:=fn(){x};print(accept(read));x=nil;print(accept(read));x=void;print(accept(read))}`, "integer\nnil\nunit\n"},
		{"result_error", `struct Issue{message:String};impl Error for Issue{fn message(self:Self)->String{self.message};fn cause(self:Self)->?Error{nil}};fn accept(f:()->!(i64|void))->String{f() match{case void=>"unit",case n:i64=>"integer",case e:Error=>e.message()}};fn main(){x:!(void|i64):=137_i64;read:=fn(){x};print(accept(read));x=Issue{message:"failed"};print(accept(read));x=void;print(accept(read))}`, "integer\nfailed\nunit\n"},
		{"effects_raise", `fn make(){print("factory");x:=void;count:=0_i64;read:=fn(){count+=1_i64;if count==2_i64{raise "stop"};x};x=139_i64;read};fn accept(f:()->(i64|void))->void{print(f());do{f()}rescue{case _=>print("caught")};print(f())};fn main(){accept(make())}`, "factory\n139\ncaught\n139\n"},
		{"native_payloads", `fn make(which:i64)->(()->(void|i64|f32|f64|String|bool)){x:=void;read:=fn(){x};if which==0_i64{x=149_i64}else{if which==1_i64{x=1.5_f32}else{if which==2_i64{x=2.5_f64}else{if which==3_i64{x="text"}else{if which==4_i64{x=false}}}}};read};fn main(){for i in [0_i64,1_i64,2_i64,3_i64,4_i64,5_i64]{f:=make(i);print(f() match{case void=>"unit",case n:i64=>"integer",case n:f32=>"float",case n:f64=>"double",case s:String=>s,case b:bool=>"bool"})}}`, "integer\nfloat\ndouble\ntext\nbool\nunit\n"},
		{"optional_parameters", `fn invoke(f:(i64,?(void|i64),i64)->String)->void{print(f(151_i64,153_i64,157_i64));print(f(163_i64,nil,167_i64))};fn main(){f:=fn(a:i64,b:?(i64|void),c:i64)->String{print(a);print(c);b match{case nil=>"nil",case void=>"unit",case n:i64=>"integer"}};invoke(f)}`, "151\n157\ninteger\n163\n167\nnil\n"},
		{"array_value", `fn main(){x:=void;read:=fn(){x};items:Array (()->(i64|void)):=[read];x=173_i64;f:=items[0] or {err=>raise err};print(f());x=void;print(f() match{case void=>"unit",case n:i64=>"integer"});x=179_i64;print(f())}`, "173\nunit\n179\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := tc.source
				if dynamic {
					body, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("callable.carriers")!;p.def(` + string(body) + `)!;dynimport callable.carriers.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "function_carrier.able", source)); got != tc.want {
					t.Fatalf("function carrier: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestEquivalentFunctionCarriersRemainInvariant(t *testing.T) {
	for _, source := range []string{
		`fn use(f:()->i64){};fn main(){f:=fn()->i32{1_i32};use(f)}`,
		`fn use(f:()->void){};fn main(){f:=fn()->i64{1_i64};use(f)}`,
		`fn use(f:(i64)->i64){};fn main(){f:=fn(x:i32)->i64{1_i64};use(f)}`,
		`fn use(f:(void)->i64){};fn main(){f:=fn(x:i64)->i64{x};use(f)}`,
		`fn use(f:()->(void|i64|String)){};fn main(){f:=fn()->(i64|void){1_i64};use(f)}`,
		`fn use(f:()->(void|i64)){};fn main(){f:=fn()->(void|i32){1_i32};use(f)}`,
		`fn use(f:(void|i64)->String){};fn main(){f:=fn(x:void|i64|String)->String{"x"};use(f)}`,
		`union First=i64|void;union Second=i64|void;fn use(f:()->First){};fn main(){f:=fn()->Second{1_i64};use(f)}`,
		`union Named=i64|void;fn use(f:()->Named){};fn main(){f:=fn()->(i64|void){1_i64};use(f)}`,
		`fn use(f:()->Array i64){};fn main(){f:=fn()->Array i32{[1_i32]};use(f)}`,
		`fn use(f:(i64)->i64){};fn main(){f:=fn()->i64{1_i64};use(f)}`,
		`fn use(f:(?i64)->i64){};fn main(){f:=fn(x:?i32)->i64{1_i64};use(f)}`,
		`fn use(f:(!i64)->i64){};fn main(){f:=fn(x:!i32)->i64{1_i64};use(f)}`,
	} {
		if _, err := compileSource("invalid_function_carrier.able", []byte(source)); err == nil {
			t.Fatalf("non-equivalent callable accepted: %s", source)
		}
	}
}

func TestEquivalentFunctionCarriersFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_02_equivalent_function_carriers/main.able", "71\n73\n71\ninteger\nunit\ninteger\n97\n97\ninteger\n103\n107\n1.5\n109\n113\n113\ninteger\ninteger\nnil\nunit\ninteger\nfailed\nunit\nfactory\n139\ncaught\n139\n151\n157\ninteger\n163\n167\nnil\n173\nunit\n179\n71\n73\n71\ninteger\nunit\ninteger\n97\n97\ninteger\n103\n107\n1.5\n109\n113\n113\ninteger\ninteger\nnil\nunit\ninteger\nfailed\nunit\nfactory\n139\ncaught\n139\n151\n157\ninteger\n163\n167\nnil\n173\nunit\n179\n")
}
