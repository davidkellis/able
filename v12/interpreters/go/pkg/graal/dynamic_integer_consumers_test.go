package graal

import "testing"

func TestDynamicIntegerResultFormattingPreservesShapeOnRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn typed()->i64 {dynimport result.width.{value};value()}
fn show()->void {dynimport result.width.{value};print(value());print(` + "`" + `value ${value()}` + "`" + `);value()}
fn main() {
 pkg:=dyn.def_package("result.width")!
 pkg.def("fn value()->i8 {-128_i8}")!;show()
 pkg.def("fn value()->i16 {-32768_i16}")!;show()
 pkg.def("fn value()->i32 {-2147483648_i32}")!;show()
 print(typed() rescue {case _:Error=>99_i64})
 pkg.def("fn value()->u8 {255_u8}")!;show()
 pkg.def("fn value()->u16 {65535_u16}")!;show()
 pkg.def("fn value()->u32 {4294967295_u32}")!;show()
 pkg.def("fn value()->u64 {18446744073709551615_u64}")!;show()
 pkg.def("fn value()->char {'😀'}")!;show()
 pkg.def("fn value()->i64 {7_i64}")!;show();print(typed())
 pkg.def("fn value()->String {\"text\"}")!;show()
}`
	want := "-128\nvalue -128\n-32768\nvalue -32768\n-2147483648\nvalue -2147483648\n-2147483648\n255\nvalue 255\n65535\nvalue 65535\n4294967295\nvalue 4294967295\n18446744073709551615\nvalue 18446744073709551615\n😀\nvalue 😀\n7\nvalue 7\n7\ntext\nvalue text\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_integer_consumers.able", source)); got != want {
		t.Fatalf("dynamic integer consumers: %q", got)
	}
}

func TestDynamicResultConsumersDoNotSilentlyNarrowArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn argument()->i64 {print("argument");300_i64}
fn word()->String {print("word");"core"}
fn main() {
 pkg:=dyn.def_package("result.arguments")!
 pkg.def("fn limited(value:i8)->i32 {print(\"wrong\");value as i32}\nfn safe(value:i64)->i32 {value as i32}\nfn mixed(word:String,flag:bool,single:f32,double:f64,number:i64)->u8 {print(word);7_u8}")!
 dynimport result.arguments.{limited,safe,mixed}
 do {print(limited(argument()))} rescue {case _:Error=>print("format rejected")}
 do {limited(2_i64);print("wrong")} rescue {case _:Error=>print("discard rejected")}
 print(safe(7_i16));safe(9_i64)
 print(mixed(word(),true,1.5_f32,2.5,7_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_consumer_arguments.able", source)); got != "argument\nformat rejected\ndiscard rejected\n7\nword\ncore\n7\n" {
		t.Fatalf("consumer argument validation: %q", got)
	}
}
