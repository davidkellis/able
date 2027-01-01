package graal

import "testing"

func TestDynamicNumericCastsUsePrimitiveConversions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("numeric_cast", `
 fn make()->f64 {254.75_f64}
 fn integer()->i64 {300_i64}
 fn wide()->u128 {340282366920938463463374607431768211455_u128}
 fn later()->Future i64 {spawn {9_i64}}`, `
 dynimport index.numeric_cast.producer.{integer,wide,later}
 value:=make();print(value as i64);print(value as u8);print(value as f32)
 whole:=integer();print(whole as u8);print(whole as i128)
 large:=wide();print(large as u64);print(large as i128)
 task:=later();print(task.value()!! as i64)`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_numeric_cast.able", source)); got != "254\n254\n254.75\n44\n300\n18446744073709551615\n-1\n9\n" {
		t.Fatalf("dynamic numeric conversions: %q", got)
	}
}

func TestDynamicNumericCastsCheckOnceAndPreserveFailures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("numeric_cast_checks", `
 fn make()->f64 {print("once");9223372036854775808.0_f64}
 fn text()->String {"invalid"}
 fn negative()->f64 {-1.0_f64}`, `
 dynimport index.numeric_cast_checks.producer.{text,negative}
 print(do {make() as i64} rescue {case _:OverflowError=>"overflow"})
 value:=text();print(do {value as i64} rescue {case _:Error=>"rejected"})
 other:=negative();print(do {other as u64} rescue {case _:OverflowError=>"negative"})`)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_numeric_cast_checks.able", source)); got != "once\noverflow\nrejected\nnegative\n" {
		t.Fatalf("dynamic cast checks: %q", got)
	}
}
