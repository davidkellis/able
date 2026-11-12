package graal

import "testing"

func TestPowerOfTwoRemainderPreservesNegativeAndErrorSemantics(t *testing.T) {
	source := `fn side()->i64 {print("operand");-9_i64}
fn main(){
 print(side()%4_i64)
 print(-9223372036854775808_i64%4_i64)
 print(-127_i8%8_i8)
 print(18446744073709551615_u64%9223372036854775808_u64)
 print(side()%1_i64)
 do {print(1_i64%0_i64)} rescue {case _:Error=>print("zero")}
 do {print(-9223372036854775808_i64%-1_i64)} rescue {case _:Error=>print("overflow")}
}`
	want := "operand\n3\n0\n1\n9223372036854775807\noperand\n0\nzero\noverflow\n"
	if got := runJar(t, graalJava(t), compileJar(t, "power_two_remainder.able", source)); got != want {
		t.Fatalf("constant remainder: %q, want %q", got, want)
	}
}
