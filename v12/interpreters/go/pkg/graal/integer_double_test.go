package graal

import "testing"

func TestCheckedIntegerDoublePreservesWidthsOverflowAndEvaluation(t *testing.T) {
	source := `fn twice_i8(value:i8)->i8 {value*2_i8}
fn control_i8(value:i8)->i8 {factor:i8:=2;value*factor}
fn twice_u8(value:u8)->u8 {2_u8*value}
fn control_u8(value:u8)->u8 {factor:u8:=2;value*factor}
fn mark(value:i64)->i64 {print("once");value}
fn main(){
 for value in -128..127 {
  x:=value as i8
  actual:=twice_i8(x) rescue {case _:OverflowError=> -1_i8}
  expected:=control_i8(x) rescue {case _:OverflowError=> -1_i8}
  if actual!=expected {print("bad-i8")}
 }
 print("i8 checked")
 for value in 0..255 {
  x:=value as u8
  actual:=twice_u8(x) rescue {case _:OverflowError=>255_u8}
  expected:=control_u8(x) rescue {case _:OverflowError=>255_u8}
  if actual!=expected {print("bad-u8")}
 }
 print("u8 checked")
 print(2_i64*mark(3_i64));print(mark(4_i64)*2_i64)
 print(4611686018427387903_i64*2_i64)
 print((-4611686018427387904_i64)*2_i64)
 do {print(4611686018427387904_i64*2_i64)} rescue {case _:OverflowError=>print("signed overflow")}
 do {print((-4611686018427387905_i64)*2_i64)} rescue {case _:OverflowError=>print("negative overflow")}
 print(9223372036854775807_u64*2_u64)
 do {print(9223372036854775808_u64*2_u64)} rescue {case _:OverflowError=>print("unsigned overflow")}
 print(100_i8*2_i16);print(2_u8*65535_u32)
}`
	want := "i8 checked\nu8 checked\nonce\n6\nonce\n8\n9223372036854775806\n-9223372036854775808\nsigned overflow\nnegative overflow\n18446744073709551614\nunsigned overflow\n200\n131070\n"
	if got := runJar(t, graalJava(t), compileJar(t, "integer_double.able", source)); got != want {
		t.Fatalf("checked double: %q, want %q", got, want)
	}
}
