package graal

import "testing"

// Spec 7.2.4: a function value is accepted where a lambda that only calls it
// would be. TestFunctionCarriersRejectOtherSignatures has what is not. In code
// compiled at run time a parameter takes a function of its own type only.
func TestFunctionValueConversions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []callbackUsageCase{
		{"result_widens", "fn use(f:()->i64){print(f())};fn main(){f:=fn()->i32{1_i32};use(f)}", "1\n"},
		{"result_dropped", "fn use(f:()->void){f();print(\"dropped\")};fn main(){f:=fn()->i64{print(\"ran\");1_i64};use(f)}", "ran\ndropped\n"},
		{"result_in_wider_union", "fn use(f:()->(void|i64|String)){f() match{case n:i64=>print(n),case _=>print(\"other\")}};fn main(){f:=fn()->(i64|void){5_i64};use(f)}", "5\n"},
		{"union_member_widens", "fn use(f:()->(void|i64)){f() match{case n:i64=>print(n),case _=>print(\"other\")}};fn main(){f:=fn()->(void|i32){6_i32};use(f)}", "6\n"},
		{"parameter_takes_more", "fn use(f:(void|i64)->String){print(f(7_i64))};fn main(){f:=fn(x:void|i64|String)->String{x match{case n:i64=>`n${n}`,case _=>\"x\"}};use(f)}", "n7\n"},
		{"named_unions", "union First=i64|void;union Second=i64|void;fn use(f:()->First){f() match{case n:i64=>print(n),case _=>print(\"other\")}};fn main(){f:=fn()->Second{8_i64};use(f)}", "8\n"},
		{"result_as_named_union", "union Named=i64|void;fn use(f:()->Named){f() match{case n:i64=>print(n),case _=>print(\"other\")}};fn main(){f:=fn()->(i64|void){9_i64};use(f)}", "9\n"},
		{"field_of_literal", "struct Box T{value:T};fn use(b:Box ((void|i64)->String)){print(b.value(2_i64))};fn main(){use(Box{value:fn(x:i64|bool|void)->String{x match{case n:i64=>`n${n}`,case _=>\"x\"}}})}", "n2\n"},
		{"field_with_named_union", "union A=i64|void;union B=i64|void;struct Box T{value:T};fn use(b:Box (A->String)){print(b.value(4_i64))};fn main(){use(Box{value:fn(x:B)->String{x match{case n:i64=>`n${n}`,case _=>\"x\"}}})}", "n4\n"},
		{"captured_variable", `fn five()->i64{print("ran");5_i64};fn main(){run:=fn()->void{print("start")};call:=fn(){run()};call();run=five;call()}`, "start\nran\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "function_conversion.able", tc.source)); got != tc.want {
				t.Fatalf("function conversion: got %q, want %q", got, tc.want)
			}
		})
	}
}

// Spec 7.7: the overload whose result type is the lambda's own is chosen; a
// lone literal is an i32.
func TestOverloadCallbackLiteralResult(t *testing.T) {
	const small, wide = `fn choose(cb:fn(i64)->i32)->String{"i32"};`, `fn choose(cb:fn(i64)->i64)->String{"i64"};`
	const calls = `fn main(){print(choose(fn(v){0}));print(choose(fn(v){0_i64}));print(choose(fn(v){v}))}`
	runCallbackUsageCases(t, []callbackUsageCase{
		{"declared", small + wide + calls, "i32\ni64\ni64\n"},
		{"reversed", wide + small + calls, "i32\ni64\ni64\n"},
	})
}
