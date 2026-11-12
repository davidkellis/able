package graal

import (
	"fmt"
	"testing"
)

func TestRegionLocalVersions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const prefix = `fn width(value:i32|i64)->i32 {value match {case _:i32=>32,case _=>64}};struct Box {value:i32};`
	for _, test := range []struct{ name, body, want string }{
		{"if", `if true {n:=0;n+=7_i64;print(n);print(width(n))}`, "7\n64\n"},
		{"else", `if false {} else {n:=0;n+=7_i64;print(n);print(width(n))}`, "7\n64\n"},
		{"elsif", `if false {} elsif true {n:=0;n+=7_i64;print(n);print(width(n))}`, "7\n64\n"},
		{"if_value", `v:=if true {n:=0;n+=7_i64;n} else {9_i64};print(v);print(width(v))`, "7\n64\n"},
		{"block_value", `n:=0;v:=do {n+=7_i64;n};print(width(v));print(width(n))`, "64\n64\n"},
		{"while", `index:=0;while index < 3 {n:=index;n+=7_i64;print(n);print(width(n));index+=1}`, "7\n64\n8\n64\n9\n64\n"},
		{"continue", `index:=0;while index < 3 {n:=index;n+=7_i64;index+=1;if index==2 {continue};print(n)}`, "7\n9\n"},
		{"for", `for item in 0...3 {n:=item as i32;n+=7_i64;print(n);print(width(n))}`, "7\n64\n8\n64\n9\n64\n"},
		{"loop", `index:=0;loop {n:=index;n+=7_i64;print(n);index+=1;if index==3 {break}}`, "7\n8\n9\n"},
		{"nested", `if true {for item in 0...2 {n:=item as i32;do {n+=7_i64};print(n);print(width(n))}}`, "7\n64\n8\n64\n"},
		{"return", `fn choose(flag:bool){if flag {n:=0;n+=7_i64;return n};1};print(width(choose(true)));print(width(choose(false)))`, "64\n32\n"},
		{"shadow", `n:=0;for item in 0...2 {n:=item as i32;n+=7_i64;print(width(n))};print(width(n))`, "64\n64\n32\n"},
		{"rhs_rebind", `v:=if true {n:=0;r:=(n+=do {n=7_i64;2_i64});print(r);n} else {0_i64};print(v)`, "9\n9\n"},
		{"nominal", `if true {n:=Box {value:3};alias:=n;n="after";print(alias.value);print(n)}`, "3\nafter\n"},
		{"match", `v:=true match {case true=>do {n:=0;n+=7_i64;n},case false=>9_i64};print(v);print(width(v))`, "7\n64\n"},
		{"nested_if", `for item in 0...2 {if item==1 {n:=0;n+=7_i64;print(n);print(width(n))}}`, "7\n64\n"},
		{"empty_loop", `n:=0;for item in 0...0 {n:=0;n+=7_i64;print(n)};print(width(n))`, "32\n"},
		{"break_value", `v:=loop {n:=0;n+=7_i64;break n};print(v);print(width(v))`, "7\n64\n"},
		{"early_break", `fn choose(flag:bool){loop {n:=0;if flag {break n};n+=7_i64;break n}};print(width(choose(true)));print(width(choose(false)))`, "32\n64\n"},
		{"numeric_array", `values:=[7_i32,9_i64];print(width(values[0]!));print(width(values[1]!))`, "32\n64\n"},
		{"numeric_or", `fn choose(flag:bool){value:?i64:=if flag {7_i64} else {nil};value or {9_i32}};print(width(choose(true)));print(width(choose(false)))`, "64\n32\n"},
		{"numeric_rescue", `fn choose(flag:bool){do {if flag {raise "stop"};7_i64} rescue {case _=>9_i32}};print(width(choose(true)));print(width(choose(false)))`, "32\n64\n"},
		{"outer_ordinary", `n:=0;if true {n+=7};print(n);print(width(n))`, "7\n32\n"},
		{"outer_typed", `n:i64:=0;if true {n+=7_i32};print(n);print(width(n))`, "7\n64\n"},
		{"captured", `if true {n:=0;read:=fn()->i32 {n};n+=7;print(read());print(width(n))}`, "7\n32\n"},
		{"numeric_union_rhs", `fn value(flag:bool){if flag {7_i32} else {9_i64}};print(3_i64+value(true));print(3_i64+value(false))`, "10\n12\n"},
		{"numeric_union_lhs", `fn value(flag:bool){if flag {7_i32} else {9_i64}};print(value(true)*3_i64);print(value(false)*3_i64)`, "21\n27\n"},
		{"numeric_union_wide", `print(7_i128+((1_i128//0) rescue {case _=>2_i32}));print(7_i128+((1_i128//0) rescue {case _=>2}))`, "9\n9\n"},
		{"numeric_union_order", `fn left()->i32|i64 {print("left");7_i32};fn right()->i64 {print("right");3_i64};print(left()+right())`, "left\nright\n10\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				body := prefix + "fn run(){" + test.body + ";return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("region.locals")!;p.def(%q)!;dynimport region.locals.{run};run()}`, body)
				}
				if got := runJar(t, graalJava(t), compileJar(t, "region_locals.able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestRegionLocalVersionsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_region_local_versions/main.able", "7\n64\n7\n64\n7\n64\n7\n64\n64\n64\n7\n64\n8\n64\n9\n64\n7\n9\n7\n64\n8\n64\n9\n64\n7\n8\n9\n7\n64\n8\n64\n64\n32\n64\n64\n32\n9\n9\n3\nafter\n7\n64\n7\n64\n32\n7\n64\n32\n64\n32\n64\n64\n32\n32\n64\n7\n32\n7\n64\n7\n32\n10\n12\n21\n27\n9\n9\nleft\nright\n10\n7\n64\n7\n64\n7\n64\n7\n64\n64\n64\n7\n64\n8\n64\n9\n64\n7\n9\n7\n64\n8\n64\n9\n64\n7\n8\n9\n7\n64\n8\n64\n64\n32\n64\n64\n32\n9\n9\n3\nafter\n7\n64\n7\n64\n32\n7\n64\n32\n64\n32\n64\n64\n32\n32\n64\n7\n32\n7\n64\n7\n32\n10\n12\n21\n27\n9\n9\nleft\nright\n10\n")
}
