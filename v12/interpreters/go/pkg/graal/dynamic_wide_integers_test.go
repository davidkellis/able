package graal

import "testing"

func TestDynamicWideIntegerWideningAndNestedCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn signed(n:i64)->i128 {dynimport wide.exchange.{small};small(n)}
fn unsigned(n:u64)->u128 {dynimport wide.exchange.{unsigned_value};unsigned_value(n)}
fn unsigned_to_signed(n:u64)->i128 {dynimport wide.exchange.{signed_value};signed_value(n)}
fn returned_unsigned()->i128 {dynimport wide.exchange.{unsigned_result};unsigned_result()}
fn relay(n:u128)->u128 {dynimport wide.exchange.{relay_value};relay_value(n)}
fn main() {
 pkg:=dyn.def_package("wide.exchange")!
 pkg.def("fn small(n:i128)->i64 {n as i64}\nfn unsigned_value(n:u128)->u128 {n}\nfn signed_value(n:i128)->i128 {n}\nfn unsigned_result()->u64 {18446744073709551615_u64}\nfn relay_value(n:u128)->u128 {dynimport wide.exchange.{unsigned_value};unsigned_value(n)}")!
 print(signed(-9223372036854775808_i64))
 print(unsigned(18446744073709551615_u64))
 print(unsigned_to_signed(18446744073709551615_u64))
 print(returned_unsigned())
 print(relay(340282366920938463463374607431768211455_u128))
 dynimport wide.exchange.{small,unsigned_value}
 print(small(-128_i8));print(unsigned_value(255_u8));unsigned_value(65535_u16)
}`
	want := "-9223372036854775808\n18446744073709551615\n18446744073709551615\n18446744073709551615\n340282366920938463463374607431768211455\n-128\n255\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_wide_widening.able", source)); got != want {
		t.Fatalf("wide dynamic widening: got %q, want %q", got, want)
	}
}

func TestDynamicWideIntegerConversionsRejectBeforeBody(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn narrow()->i64 {dynimport wide.boundary.{signed_result};signed_result()}
fn signed()->i128 {dynimport wide.boundary.{unsigned_result};unsigned_result()}
fn unsigned()->u128 {dynimport wide.boundary.{signed_result};signed_result()}
fn argument()->i128 {print("argument");7_i128}
fn main() {
 pkg:=dyn.def_package("wide.boundary")!
 pkg.def("fn signed_result()->i128 {7_i128}\nfn unsigned_result()->u128 {7_u128}\nfn narrow(n:i64)->void {print(\"wrong\")}\nfn signed_arg(n:i128)->void {print(\"wrong\")}\nfn unsigned_arg(n:u128)->void {print(\"wrong\")}")!
 dynimport wide.boundary.{narrow::limited,signed_arg,unsigned_arg}
 print(narrow() rescue {case _:Error=>99_i64})
 print(signed() rescue {case _:Error=>99_i128})
 print(unsigned() rescue {case _:Error=>99_u128})
 do {limited(argument())} rescue {case _:Error=>print("narrow rejected")}
 do {signed_arg(7_u128)} rescue {case _:Error=>print("unsigned rejected")}
 do {unsigned_arg(7_i128)} rescue {case _:Error=>print("signed rejected")}
 do {signed_arg('A')} rescue {case _:Error=>print("char rejected")}
}`
	want := "99\n99\n99\nargument\nnarrow rejected\nunsigned rejected\nsigned rejected\nchar rejected\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_wide_boundary.able", source)); got != want {
		t.Fatalf("wide dynamic conversion guards: %q", got)
	}
}

func TestDynamicWideSameCarrierRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn signed()->i128 {dynimport wide.redefine.{value};value(7_i128)}
fn unsigned()->u128 {dynimport wide.redefine.{value};value(7_u128)}
fn main() {
 pkg:=dyn.def_package("wide.redefine")!
 pkg.def("fn value(n:i128)->i128 {-170141183460469231731687303715884105728_i128}")!
 print(signed());print(unsigned() rescue {case _:Error=>99_u128})
 pkg.def("fn value(n:u128)->u128 {340282366920938463463374607431768211455_u128}")!
 print(unsigned());print(signed() rescue {case _:Error=>99_i128})
 pkg.def("fn value(n:i128)->i128 {170141183460469231731687303715884105727_i128}")!
 print(signed())
}`
	want := "-170141183460469231731687303715884105728\n99\n340282366920938463463374607431768211455\n99\n170141183460469231731687303715884105727\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_wide_redefinition.able", source)); got != want {
		t.Fatalf("wide same-carrier publication: %q", got)
	}
}
