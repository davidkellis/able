package graal

import (
	"fmt"
	"testing"
)

// Static code converts a narrower value to the binding's declared type (spec
// 5.1.3); dynamic code may retype the binding.
var staticLinearLocalWants = map[string]string{
	"explicit_width_rebind": "64\n",
	"literal_expression":    "64\n",
	"returned_width_rebind": "64\n",
	"rhs_rebind":            "7\n2\n0\n64\n",
}

func TestLinearLocalCompoundPromotion(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const prefix = `fn width(value:i32|i64|i128|f32|f64)->i32 {value match {case _:i32=>32,case _:i64=>64,case _:i128=>128,case _:f32=>132,case _=>164}};struct Parcel {value:i32};interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result};impl Add i32 i32 for Parcel {fn add(self:Self,rhs:i32)->i32 {self.value+rhs}};`
	for _, test := range []struct{ name, body, want string }{
		{"simple", `n:=0;n+=7_i64;print(n);print(width(n))`, "7\n64\n"},
		{"value", `n:=0;r:=(n+=7_i64);print(n);print(r);print(width(n));print(width(r))`, "7\n7\n64\n64\n"},
		{"stages", `n:=1_i8;n+=2_i32;print(width(n));n*=3_i64;print(n);print(width(n));n+=4_i128;print(n);print(width(n))`, "32\n9\n64\n13\n128\n"},
		{"division", `n:=7;n/=2;print(n);print(width(n))`, "3.5\n164\n"},
		{"float", `n:=1.25_f32;n+=2.5_f64;print(n);print(width(n))`, "3.75\n164\n"},
		{"block", `n:=0;do {n+=7_i64};print(n);print(width(n))`, "7\n64\n"},
		{"nested_declaration", `do {n:=0;n+=7_i64;print(n);print(width(n))}`, "7\n64\n"},
		{"shadow", `n:=0;do {n:=1;n+=7_i64;print(width(n))};print(width(n));n+=3_i64;print(n)`, "64\n32\n3\n"},
		{"call", `fn next()->i64 {print("rhs");7_i64};n:=0;n+=next();print(n);print(width(n))`, "rhs\n7\n64\n"},
		{"expression_write", `fn next()->String {"after"};n:=0;do {n=next()};print(n)`, "after\n"},
		{"return", `fn next(){n:=0;return n+=7_i64};print(next());print(width(next()))`, "7\n64\n"},
		{"explicit_width_rebind", `n:=0_i64;n=7_i32;print(width(n))`, "32\n"},
		{"literal_expression", `n:=0_i64;n=2+3;print(width(n))`, "32\n"},
		{"returned_width_rebind", `fn read()->i32 {7};n:=0_i64;n=read();print(width(n))`, "32\n"},
		{"direct_literal", `n:=0_i64;n=7;print(width(n))`, "64\n"},
		{"wide_literal_context", `n:=0_i64;n=2147483648;print(n);print(width(n))`, "2147483648\n64\n"},
		{"promotion_boundary", `n:=2147483647;n+=1_i64;print(n);print(width(n))`, "2147483648\n64\n"},
		{"mixed_sign", `n:=1_u64;n+=(-2_i32);print(n);print(width(n))`, "-1\n128\n"},
		{"early_return", `fn choose(flag:bool){n:=0;if flag {return n};do {n+=7_i64};n};print(width(choose(true)));print(width(choose(false)))`, "32\n64\n"},
		{"nominal_alias", `original:=Parcel {value:3};current:=original;do {current="after"};print(original.value);print(current)`, "3\nafter\n"},
		{"checked_overflow", `fn overflow(){n:=2147483647;n+=1};do {overflow();print("wrong")} rescue {case _:Error=>print("overflow")}`, "overflow\n"},
		{"block_literal", `n:=0_i64;n=do {7};print(width(n))`, "64\n"},
		{"unsigned_literal", `fn tag(value:i32|u64)->i32 {value match {case _:i32=>32,case _=>64}};n:=0_u64;do {n=7};print(tag(n))`, "64\n"},
		{"float_integer_literal", `n:=0.5_f64;do {n=7};print(width(n))`, "164\n"},
		{"rhs_rebind", `n:=0;before:=n;n=do {n=7_i64;print(n);2_i32};print(n);print(before);print(width(n))`, "7\n2\n0\n32\n"},
		{"rhs_rebind_context", `n:=0_i64;n=do {n=2_i32;7};print(n);print(width(n))`, "7\n64\n"},
		{"compound_rhs_rebind", `n:=0;n+=do {n=7_i64;2_i64};print(n);print(width(n))`, "9\n64\n"},
		{"nominal_compound", `before:=Parcel {value:3};n:=before;r:=(n+=4);print(n);print(r);print(before.value)`, "7\n7\n3\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				body := prefix + "fn run(){" + test.body + ";return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("linear.locals")!;p.def(%q)!;dynimport linear.locals.{run};run()}`, body)
				}
				want := test.want
				if static, ok := staticLinearLocalWants[test.name]; ok && !dynamic {
					want = static
				}
				if got := runJar(t, graalJava(t), compileJar(t, "linear_locals.able", source)); got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func TestLinearLocalVersionsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_linear_local_versions/main.able", "7\n64\n7\n7\n64\n64\n3.5\n164\n7\n64\n7\n64\n64\n32\n3\nrhs\n7\n64\n7\n64\n64\n64\n64\n64\n2147483648\n64\n2147483648\n64\n32\n64\noverflow\n64\n64\n164\n7\n2\n0\n64\n7\n64\n9\n64\n7\n64\n7\n7\n64\n64\n32\n9\n64\n13\n128\n3.5\n164\n3.75\n164\n7\n64\n7\n64\n64\n32\n3\nrhs\n7\n64\nafter\n7\n64\n32\n32\n32\n2147483648\n64\n-1\n128\n32\n64\n3\nafter\noverflow\n7\n2\n0\n32\n9\n64\n")
}
