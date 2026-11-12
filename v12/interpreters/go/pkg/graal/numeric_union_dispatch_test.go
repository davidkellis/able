package graal

import (
	"fmt"
	"testing"
)

func TestNumericUnionDispatch(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const prefix = `fn tag(v:i8|i32|i64|i128|f32|f64)->String {v match {case _:i8=>"i8",case _:i32=>"i32",case _:i64=>"i64",case _:i128=>"i128",case _:f32=>"f32",case _=>"f64"}};fn pick(flag:bool)->i8|i64 {if flag {7_i8}else{9_i64}};`
	for _, test := range []struct{ name, body, want string }{
		{"add", `print(pick(true)+1_i8);print(tag(pick(true)+1_i8));print(tag(pick(false)+1_i8))`, "8\ni8\ni64\n"},
		{"literal_rhs", `print(tag(pick(true)+1));print(tag(pick(false)+1))`, "i32\ni64\n"},
		{"literal_lhs", `print(tag(1+pick(true)));print(tag(1+pick(false)))`, "i32\ni64\n"},
		{"subtract", `print(pick(true)-3_i8);print(tag(pick(true)-3_i8));print(tag(pick(false)-3_i8))`, "4\ni8\ni64\n"},
		{"multiply_overflow", `fn n(flag:bool)->i8|i64 {if flag {100_i8}else{100_i64}};do {print(n(true)*2_i8)} rescue {case _:Error=>print("overflow")};print(n(false)*2_i8)`, "overflow\n200\n"},
		{"division", `print(pick(true)/2_i8);print(pick(false)/2_i8);print(tag(pick(true)/2_i8))`, "3.5\n4.5\nf64\n"},
		{"euclid", `fn n(flag:bool)->i8|i64 {if flag {-5_i8}else{-5_i64}};print(n(true)//3_i8);print(n(false)%3_i8);print(tag(n(true)//3_i8));print(tag(n(false)%3_i8))`, "-2\n1\ni8\ni64\n"},
		{"power", `print(pick(true)^2_i8);print(tag(pick(true)^2_i8));print(tag(pick(false)^2_i8))`, "49\ni8\ni64\n"},
		{"bitwise", `print(pick(true) .& 3_i8);print(pick(false) .| 2_i8);print(pick(true) .^ 3_i8);print(tag(pick(true) .& 3_i8));print(tag(pick(false) .| 2_i8))`, "3\n11\n4\ni8\ni64\n"},
		{"shift", `print(pick(true) .<< 1_i32);print(tag(pick(true) .<< 1_i32));print(tag(pick(false) .>> 1_i32))`, "14\ni8\ni64\n"},
		{"shift_error", `do {print(pick(true) .<< 8_i32)} rescue {case _:Error=>print("shift")};print(pick(false) .<< 8_i32)`, "shift\n2304\n"},
		{"wide_count", `fn count(flag:bool)->i32|i128 {if flag {1_i32}else{1_i128}};print(7_i8 .<< count(true));print(7_i8 .<< count(false))`, "14\n14\n"},
		{"comparison", `print(pick(true) < 8_i32);print(pick(false) > 8_i32);print(pick(true) <= 7_i8);print(pick(false) >= 9_i64);print(pick(true)==7_i8);print(pick(false)!=7_i8)`, "true\ntrue\ntrue\ntrue\ntrue\ntrue\n"},
		{"nan", `fn n()->i32|f64 {(-1.0_f64)^0.5_f64};v:=n();print(v==v);print(v!=v);print(v < 1_i32);print(v >= 1_i32)`, "false\ntrue\nfalse\nfalse\n"},
		{"mixed_float", `fn n(flag:bool)->i32|f64 {if flag {7_i32}else{2.5_f64}};print(n(true)+1_i32);print(n(false)+1_i32);print(tag(n(true)+1_i32));print(tag(n(false)+1_i32))`, "8\n3.5\ni32\nf64\n"},
		{"float_width", `fn n(flag:bool)->f32|f64 {if flag {1.5_f32}else{2.5_f64}};print(tag(n(true)+1_i32));print(tag(n(false)+1_i32))`, "f32\nf64\n"},
		{"both", `fn q(flag:bool)->i32|i64 {if flag {1_i32}else{2_i64}};for a in [true,false] {for b in [true,false] {print(tag(pick(a)+q(b)))}}`, "i32\ni64\ni64\ni64\n"},
		{"uniform_loop", `for a in [true,false] {print(pick(a)+3_i64)};empty:Array bool:=[];for a in empty {print(pick(a)+3_i64)}`, "10\n12\n"},
		{"order", `fn left()->i8|i64 {print("left");7_i8};fn right()->i8|i64 {print("right");2_i8};print(left()+right())`, "left\nright\n9\n"},
		{"source_identity", `v:i8|i64:=7_i8;print(tag(v));print(v+1_i8);print(tag(v))`, "i8\n8\ni8\n"},
		{"zero", `fn zero(flag:bool)->i8|i64 {if flag {0_i8}else{0_i64}};do {print(pick(true)//zero(false))} rescue {case _:Error=>print("zero")}`, "zero\n"},
		{"negative_power", `fn n(flag:bool)->i8|i64 {if flag {-1_i8}else{2_i64}};do {print(2_i8^n(true))} rescue {case _:Error=>print("power")};print(2_i8^n(false))`, "power\n4\n"},
		{"divmod", `r:=pick(true) /% 3_i8;r match {case v:DivMod i8=>print(tag(v.quotient)),case v:DivMod i64=>print(tag(v.quotient))};s:=pick(false) /% 3_i8;s match {case v:DivMod i8=>print(v.remainder),case v:DivMod i64=>print(v.remainder)}`, "i8\n0\n"},
		{"divmod_uniform", `r:=pick(true) /% 3_i64;print(r.quotient);print(tag(r.quotient));print(r.remainder)`, "2\ni64\n1\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				body := prefix + "fn run(){" + test.body + ";return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("numeric.unions")!;p.def(%q)!;dynimport numeric.unions.{run};run()}`, body)
				}
				if got := runJar(t, graalJava(t), compileJar(t, "numeric_unions.able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestNumericUnionDispatchSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_03_numeric_union_dispatch/main.able", "8\ni8\ni64\ni32\ni64\ni32\ni64\n4\ni8\ni64\noverflow\n200\n3.5\n4.5\nf64\n-2\n1\ni8\ni64\n49\ni8\ni64\n3\n11\n4\ni8\ni64\n14\ni8\ni64\nshift\n2304\n14\n14\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\nfalse\ntrue\nfalse\nfalse\n8\n3.5\ni32\nf64\nf32\nf64\ni32\ni64\ni64\ni64\n10\n12\nleft\nright\n9\ni8\n8\ni8\nzero\npower\n4\ni8\n0\n2\ni64\n1\n8\ni8\ni64\ni32\ni64\ni32\ni64\n4\ni8\ni64\noverflow\n200\n3.5\n4.5\nf64\n-2\n1\ni8\ni64\n49\ni8\ni64\n3\n11\n4\ni8\ni64\n14\ni8\ni64\nshift\n2304\n14\n14\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\nfalse\ntrue\nfalse\nfalse\n8\n3.5\ni32\nf64\nf32\nf64\ni32\ni64\ni64\ni64\n10\n12\nleft\nright\n9\ni8\n8\ni8\nzero\npower\n4\ni8\n0\n2\ni64\n1\n")
}
