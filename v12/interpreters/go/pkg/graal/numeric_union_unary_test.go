package graal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNumericUnaryUnions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const prefix = `fn pick(b:bool)->i8|i64 {if b {7_i8}else{9_i64}};
fn tag(v:i8|i64)->String {v match {case _:i8=>"i8",case _=>"i64"}};`
	for _, row := range []struct{ name, body, want string }{
		{"signed", `print(-pick(true));print(-pick(false));print(tag(-pick(true)));print(tag(-pick(false)))`, "-7\n-9\ni8\ni64\n"},
		{"complement", `print(.~pick(true));print(.~pick(false));print(tag(.~pick(true)));print(tag(.~pick(false)))`, "-8\n-10\ni8\ni64\n"},
		{"nested", `print(-(-pick(true)));print(.~(.~pick(false)));print(tag(-(.~pick(true))))`, "7\n9\ni8\n"},
		{"mixed", `fn p(b:bool)->i32|f64 {if b {7_i32}else{2.5_f64}};print(-p(true));print(-p(false))`, "-7\n-2.5\n"},
		{"float_width", `fn p(b:bool)->f32|f64 {if b {1.5_f32}else{2.5_f64}};fn t(v:f32|f64)->String {v match {case _:f32=>"f32",case _=>"f64"}};print(t(-p(true)));print(t(-p(false)))`, "f32\nf64\n"},
		{"zero", `fn p(b:bool)->f32|f64 {if b {0.0_f32}else{0.0_f64}};print((-p(true))^(-1.0_f64) < 0.0_f64);print((-p(false))^(-1.0_f64) < 0.0_f64)`, "true\ntrue\n"},
		{"nan", `fn p()->i32|f64 {(-1.0_f64)^0.5_f64};n:=-p();print(n==n);print(n!=n)`, "false\ntrue\n"},
		{"unsigned", `fn p(b:bool)->u8|u64 {if b {7_u8}else{9_u64}};print(.~p(true));print(.~p(false))`, "248\n18446744073709551606\n"},
		{"wide", `fn p(b:bool)->i64|i128 {if b {7_i64}else{9223372036854775808_i128}};print(-p(true));print(-p(false));print(.~p(false))`, "-7\n-9223372036854775808\n-9223372036854775809\n"},
		{"unsigned_wide", `fn p(b:bool)->u8|u128 {if b {0_u8}else{0_u128}};print(-p(true));print(-p(false));print(.~p(false))`, "0\n0\n340282366920938463463374607431768211455\n"},
		{"overflow", `fn p(b:bool)->i8|i64 {if b {-128_i8}else{-9223372036854775808_i64}};for b in [true,false] {do {print(-p(b))} rescue {case _:Error=>print("overflow")}}`, "overflow\noverflow\n"},
		{"overflow_wide", `fn p()->i64|i128 {n:i128:=-170141183460469231731687303715884105728_i128;n};do {print(-p())} rescue {case _:Error=>print("overflow")}`, "overflow\n"},
		{"unsigned_overflow", `fn p(b:bool)->u8|u128 {if b {1_u8}else{1_u128}};for b in [true,false] {do {print(-p(b))} rescue {case _:Error=>print("overflow")}}`, "overflow\noverflow\n"},
		{"order", `fn p()->i8|i64 {print("operand");7_i8};print(-p());print(.~p())`, "operand\n-7\noperand\n-8\n"},
		{"raise", `fn p()->i8|i64 {print("before");raise "stop"};do {print(-p())} rescue {case _:Error=>print("caught")}`, "before\ncaught\n"},
		{"loop", `for b in [true,false] {print(-pick(b))};empty:Array bool:=[];for b in empty {print(.~pick(b))}`, "-7\n-9\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", row.name, dynamic), func(t *testing.T) {
				body := prefix + "fn run(){" + row.body + ";return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("numeric.unary")!;p.def(%q)!;dynimport numeric.unary.{run};run()}`, body)
				}
				if got := runJar(t, graalJava(t), compileJar(t, "numeric_unary.able", source)); got != row.want {
					t.Fatalf("got %q, want %q", got, row.want)
				}
			})
		}
	}
}

func TestNumericUnaryUnionSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_04_numeric_unary_unions", "main.able")
	manifest, err := os.ReadFile(filepath.Join(filepath.Dir(entry), "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		Expect struct {
			Stdout []string `json:"stdout"`
		} `json:"expect"`
	}
	if err := json.Unmarshal(manifest, &expected); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, strings.Join(expected.Expect.Stdout, "\n")+"\n")
}
