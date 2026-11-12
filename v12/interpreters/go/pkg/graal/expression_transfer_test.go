package graal

import (
	"strconv"
	"strings"
	"testing"
)

func TestEagerOperatorTransfers(t *testing.T) {
	for _, tc := range []struct{ name, op string }{{"add", "+"}, {"subtract", "-"}, {"multiply", "*"}, {"divide", "/"}, {"euclidean_divide", "//"}, {"remainder", "%"}, {"divmod", "/%"}, {"power", "^"}, {"bit_and", ".&"}, {"bit_or", ".|"}, {"bit_xor", ".^"}, {"shift_left", ".<<"}, {"shift_right", ".>>"}, {"equal", "=="}, {"not_equal", "!="}, {"less", "<"}, {"less_equal", "<="}, {"greater", ">"}, {"greater_equal", ">="}} {
		t.Run(tc.name, func(t *testing.T) {
			source := `fn main(){print((do{print("first");7_i64} ` + tc.op + ` do{print("second");raise "stop"})rescue{case e:Error=>e.message()})}`
			if got := runJar(t, graalJava(t), compileJar(t, "operator_transfer.able", source)); got != "first\nsecond\nstop\n" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestEagerExpressionTransfers(t *testing.T) {
	for _, tc := range []struct{ name, prefix, body, want string }{
		{"left", ``, `print((do{print("first");raise "stop"}+do{print("wrong");8_i64})rescue{case e:Error=>e.message()})`, "first\nstop\n"},
		{"both", ``, `print((do{print("first");raise "stop"}+do{print("wrong");raise "later"})rescue{case e:Error=>e.message()})`, "first\nstop\n"},
		{"unary_negate", ``, `print((-do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"unary_bit_not", ``, `print((.~do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"unary_not", ``, `print((!do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"cast", ``, `print((do{raise "stop"}as i64)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"wide", ``, `print((7_i128+do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"float", ``, `print((7.0_f32+do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"return", `fn run()->i64{7_i64+do{return 44_i64};99_i64}`, `print(run())`, "44\n"},
		{"inferred_return", `fn run(){7_i64+do{return 44_i64};false}`, `print(run())`, "44\n"},
		{"break", ``, `result:=breakpoint 'done{7_i64+do{break 'done 45_i64};false};print(result)`, "45\n"},
		{"continue", ``, `n:=0;while n < 2{n+=1;7_i64+do{continue};print("wrong")};print(n)`, "2\n"},
		{"ensure", `fn run()->i64{do{7_i64+do{return 46_i64}}ensure{print("cleanup")};99_i64}`, `print(run())`, "cleanup\n46\n"},
		{"condition", ``, `print((if 7_i64 < do{raise "stop"}{false}else{true})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"logic", ``, `print(false&&(7_i64+do{raise "wrong"}));print(true||(7_i64+do{raise "wrong"}));print((true&&(7_i64+do{raise "stop"}))rescue{case e:Error=>e.message()})`, "false\ntrue\nstop\n"},
		{"array", ``, `do{items:Array i64:=[do{print("first");7_i64},8_i64+do{raise "stop"}];print("wrong")}rescue{case e:Error=>print(e.message())}`, "first\nstop\n"},
		{"placeholder", ``, `f:i64->i64:=(@+do{print("operand");raise "stop"});print("constructed");print(f(1_i64)rescue{case e:Error=>e.message()})`, "constructed\noperand\nstop\n"},
		{"safe_argument", `struct Box;methods Box{fn take(self:Self,value:i64)->i64{print("wrong");value}}`, `for box:?Box in [nil,Box]{print(box?.take(7_i64+do{raise "stop"})rescue{case e:Error=>e.message()})}`, "nil\nstop\n"},
		{"spawn_argument", `fn work(n:i64)->i64{print("wrong");n}`, `do{task:=spawn work(7_i64+do{raise "caller"});print("wrong")}rescue{case e:Error=>print(e.message())}`, "caller\n"},
		{"prefix_failure", `fn before()->i64{raise "first"}`, `print((before()+do{raise "second"})rescue{case e:Error=>e.message()})`, "first\n"},
		{"ordinary_values", `fn result()->!void{return void}`, `print(!false);print(!nil);print(!void);result()or{print("wrong")};print("done")`, "true\ntrue\nfalse\ndone\n"},
		{"nominal", `interface Add Rhs Result{fn add(self:Self,rhs:Rhs)->Result};struct Box;impl Add i64 i64 for Box{fn add(self:Self,rhs:i64)->i64{print("wrong operator");rhs}};fn make()->Box{print("receiver");Box}`, `print((make()+do{raise "stop"})rescue{case e:Error=>e.message()})`, "receiver\nstop\n"},
		{"error_identity", `struct Failure{code:i64};impl Error for Failure{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}`, `error:=Failure{code:7_i64};do{7_i64+do{raise error}}rescue{case caught:Failure=>caught.code=9_i64};print(error.code)`, "9\n"},
		{"scoped_sibling", `fn work(n:i64)->i64{n};fn run()->i64{do{return 47_i64}+do{work:String->i64:=fn(text:String)->i64{1_i64};work("valid")}}`, `print(run())`, "47\n"},
		{"minimum_literal", `fn run()->i64{do{return 48_i64}+do{-128_i8;1_i64}}`, `print(run())`, "48\n"},
		{"loop_operand", ``, `print((7_i64+loop{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"unary_loop", ``, `print((-loop{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"cast_loop", ``, `print((loop{raise "stop"}as i64)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"local_loop_break", ``, `print(7_i64+loop{break 2_i64})`, "9\n"},
		{"nominal_equality", `interface Eq Rhs{fn eq(self:Self,rhs:Rhs)->bool};struct Box;impl Eq i64 for Box{fn eq(self:Self,rhs:i64)->bool{print("wrong");true}}`, `print((Box==do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"optional_equality", `fn run(value:?i64)->bool{value==do{raise "stop"}}`, `print(run(nil)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"joined_numeric", `fn run(value:i32|i64)->i64{value+do{raise "stop"}}`, `print(run(7_i32)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"nominal_union", `interface Add Rhs Result{fn add(self:Self,rhs:Rhs)->Result};union Number=i32|i64;impl Add i64 i64 for Number{fn add(self:Self,rhs:i64)->i64{print("wrong");rhs}};fn run(value:Number)->i64{value+do{raise "stop"}}`, `value:Number:=7_i64;print(run(value)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"nominal_ordering", `struct Less;struct Equal;struct Greater;union Ordering=Less|Equal|Greater;interface Ord Rhs{fn cmp(self:Self,rhs:Rhs)->Ordering};struct Box;impl Ord i64 for Box{fn cmp(self:Self,rhs:i64)->Ordering{print("wrong");Equal}}`, `print((Box < do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + `;fn main(){` + tc.body + `}`
			if got := runJar(t, graalJava(t), compileJar(t, "expression_transfer_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEagerExpressionTransferDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"unknown_sibling", `fn main(){do{raise "stop"}+missing}`},
		{"unknown_call", `fn main(){do{raise "stop"}+missing()}`},
		{"invalid_return", `fn run()->i64{7_i64+do{return "wrong"}};fn main(){}`},
		{"invalid_cast", `fn main(){do{raise "stop"}as Missing}`},
		{"invalid_later_call", `fn work(n:i64)->i64{n};fn run()->i64{do{return 1_i64}+work("wrong")};fn main(){}`},
		{"invalid_nested_call", `fn work(n:i64)->i64{n};fn run()->i64{do{return 1_i64}+do{work("wrong");2_i64}};fn main(){}`},
		{"invalid_earlier_call", `fn work(n:i64)->i64{n};fn run()->i64{do{work("wrong");2_i64}+do{return 1_i64}};fn main(){}`},
		{"invalid_suffixed_literal", `fn main(){do{raise "stop"}+256_i8}`},
		{"invalid_negative_literal", `fn main(){do{raise "stop"}+(-129_i8)}`},
		{"missing_add", `struct Box;fn main(){Box+do{raise "stop"}}`},
		{"inherent_only", `struct Box;methods Box{fn add(self:Self,n:i64)->i64{n}};fn main(){Box+do{raise "stop"}}`},
		{"missing_equality", `struct Box;fn main(){Box==do{raise "stop"}}`},
		{"missing_ordering", `struct Box;fn main(){Box < do{raise "stop"}}`},
		{"invalid_primitive", `fn main(){false+do{raise "stop"}}`},
		{"float_bitwise", `fn main(){1.0 .& do{raise "stop"}}`},
		{"ambiguous_add", `interface Add Rhs Result{fn add(self:Self,rhs:Rhs)->Result};struct Box;impl Add i64 i64 for Box{fn add(self:Self,rhs:i64)->i64{rhs}};impl Add String String for Box{fn add(self:Self,rhs:String)->String{rhs}};fn main(){Box+do{raise "stop"}}`},
		{"missing_union_add", `union Number=i32|i64;fn run(value:Number)->i64{value+do{raise "stop"}};fn main(){}`},
		{"optional_arithmetic", `fn run(value:?i64)->i64{value+do{raise "stop"}};fn main(){}`},
		{"named_only", `interface Add Rhs Result{fn add(self:Self,rhs:Rhs)->Result};struct Box;Named=impl Add i64 i64 for Box{fn add(self:Self,rhs:i64)->i64{rhs}};fn main(){Box+do{raise "stop"}}`},
		{"invalid_equality_result", `interface Eq Rhs{fn eq(self:Self,rhs:Rhs)->String};struct Box;impl Eq i64 for Box{fn eq(self:Self,rhs:i64)->String{"wrong"}};fn main(){Box==do{raise "stop"}}`},
		{"invalid_ordering_result", `interface Ord Rhs{fn cmp(self:Self,rhs:Rhs)->i64};struct Box;impl Ord i64 for Box{fn cmp(self:Self,rhs:i64)->i64{0_i64}};fn main(){Box < do{raise "stop"}}`},
		{"opaque_ordering", `fn run(value:IoHandle)->bool{value < do{raise "stop"}};fn main(){}`},
		{"ordinary_nil", `fn main(){nil+7_i64}`},
		{"ordinary_void", `fn main(){void+7_i64}`},
		{"ordinary_error", `fn main(){err:Error:="failure";err+7_i64}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compileSource("expression_transfer_diag_"+tc.name+".able", []byte(tc.source))
			if err == nil {
				t.Fatal("invalid expression accepted")
			}
			if strings.Contains(err.Error(), transferredOperand.Error()) {
				t.Fatalf("internal notification escaped: %v", err)
			}
		})
	}
}

func TestDynamicEagerExpressionTransfers(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"operator", `fn run()->i64{7_i64+do{raise "stop"}}`, "stop\n"},
		{"deferred_check", `fn work(n:i64)->i64{n};fn run()->i64{do{raise "stop"}+do{work("wrong");2_i64}}`, "stop\n"},
		{"deferred_literal", `fn run()->i64{do{raise "stop"}+256_i8}`, "stop\n"},
		{"deferred_operator", `fn run()->bool{false+do{raise "stop"}}`, "stop\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			pkg := "expression." + tc.name
			result := "i64"
			if tc.name == "deferred_operator" {
				result = "bool"
			}
			source := `fn observed()->` + result + `{dynimport ` + pkg + `.{run};run()};fn main()->void{p:=dyn.def_package(` + strconv.Quote(pkg) + `)or{e=>raise e};p.def(` + strconv.Quote(tc.source) + `)or{e=>raise e};print(observed()rescue{case e:Error=>e.message()})}`
			if got := runJar(t, graalJava(t), compileJar(t, "dynamic_expression_transfer_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEagerExpressionTransfersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_13_eager_expression_transfers/main.able", "first\nsecond\nstop\nunary\ncast\ncleanup\n41\n42\n2\nfalse\ntrue\nnil\nsafe\n9\ndynamic\n")
}
