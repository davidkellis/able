package graal

import "testing"

func TestDynamicComparisonResultsRetainActualTypes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn same()->bool {
 dynimport results.actual.{left,right}
 left()==right()
}
fn main() {
 p:=dyn.def_package("results.actual")!
 p.def("fn left()->String {\"initial\"};fn right()->String {\"initial\"}")!
 print(same())
 dynimport results.actual.{left,right}
 print(left() != "changed");print("initial" == right())
 print(left() < "z");print("a" <= left());print(left() > "a");print("z" >= right())
 p.def("fn left()->bool {true};fn right()->bool {true}")!
 print(same())
 p.def("fn left()->i64 {7_i64};fn right()->u8 {7_u8}")!
 print(same());print(left()>6_i32)
 p.def("fn left()->f32 {7.0_f32};fn right()->f64 {7.0_f64}")!
 print(same())
 p.def("fn left()->i128 {18446744073709551615_i128};fn right()->u64 {18446744073709551615_u64}")!
 print(same());print(left()>9223372036854775807_i64)
 p.def("fn left()->void {};fn right()->void {}")!
 print(same());print(left()==void)
 p.def("fn left()->nil {nil};fn right()->nil {nil}")!
 print(same());print(left()==nil)
}`
	want := ""
	for i := 0; i < 17; i++ {
		want += "true\n"
	}
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_result_types.able", source)); got != want {
		t.Fatalf("actual result types: %q", got)
	}
}

func TestDynamicComparisonResultEvaluationOrder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("results.order")!
 p.def("fn mark(n:i64)->i64 {print(n);n};fn text(n:i64)->String {print(n);\"same\"}")!
 dynimport results.order.{mark,text}
 print(text(mark(1_i64))==text(mark(2_i64)))
 print("same"==text(mark(3_i64)))
 print(text(mark(4_i64))!="other")
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_result_order.able", source)); got != "1\n1\n2\n2\ntrue\n3\n3\ntrue\n4\n4\ntrue\n" {
		t.Fatalf("result evaluation order: %q", got)
	}
}

func TestDynamicComparisonFutureAndIEEEValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("results.numeric")!
 p.def("fn value()->Future f32 {spawn {7.0_f32}};fn nan()->f64 {(-1.0_f64)^0.5_f64};fn wide()->u128 {340282366920938463463374607431768211455_u128}")!
 dynimport results.numeric.{value,nan,wide}
 print(value().value()!!==7.0_f32);print(7_i8==value().value()!!)
 print(nan()==nan());print(nan() != nan());print(nan() < 0.0_f64);print(nan() >= 0.0_f64)
 print(wide() > -1_i128);print(wide() != 340282366920938463463374607431768211454_u128)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_result_numeric.able", source)); got != "true\ntrue\nfalse\ntrue\nfalse\nfalse\ntrue\ntrue\n" {
		t.Fatalf("future/IEEE results: %q", got)
	}
}

func TestUnicodeScalarOrderingAcrossStaticAndDynamicCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn compare(a:String,b:String)->bool {a < b}
fn main() {
 print(compare("\u{10000}","\u{E000}"));print(compare("\u{E000}","\u{10000}"))
 p:=dyn.def_package("results.unicode")!
 p.def("fn text()->String {\"\\u{10000}\"}")!
 dynimport results.unicode.{text}
 print(text() < "\u{E000}");print("\u{E000}" < text());print(text() > "\u{FFFF}")
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_result_unicode.able", source)); got != "false\ntrue\nfalse\ntrue\ntrue\n" {
		t.Fatalf("scalar ordering: %q", got)
	}
}

func TestDynamicComparisonResultRelinkingPreservesParameterChecks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn check()->bool {
 dynimport results.checked.{read}
 read(7_u8)=="valid"
}
fn main() {
 p:=dyn.def_package("results.checked")!
 p.def("fn read(n:u8)->String {\"valid\"}")!
 print(check())
 p.def("fn read(n:char)->String {\"valid\"}")!
 do {print(check())} rescue {case _:Error=>print("parameter mismatch")}
 p.def("fn read(n:u8)->String {\"changed\"}")!
 print(check())
 p.def("private fn read(n:u8)->String {\"hidden\"}")!
 do {print(check())} rescue {case _:Error=>print("private unavailable")}
 p.def("fn read(n:u8)->String {\"valid\"}")!
 print(check())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_result_relink.able", source)); got != "true\nparameter mismatch\nfalse\nprivate unavailable\ntrue\n" {
		t.Fatalf("result relinking: %q", got)
	}
}
