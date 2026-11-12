package graal

import "testing"

func TestIntegerPowerPreservesOperandPrefixes(t *testing.T) {
	source := `struct Box {value:i64}
fn sum(left:i64,right:i64)->i64 {left+right}
fn main(){
 print(2 ^ 3 ^ 2);print(1+(2^3));print(sum(4_i64,3_i64^2_i64))
 print(1_i64+(2_i64 ^ (-1_i64) rescue {case _:NegativeExponentError=>7_i64}))
 print(1_i64+(9223372036854775807_i64 ^ 2_i64 rescue {case _:OverflowError=>9_i64}))
 values:Array i64:=[1_i64+(2_i64^3_i64),3_i64^2_i64];print(values[0]);print(values[1])
 box:=Box {value:2_i64 ^ 4_i64};print(box.value)
}`
	want := "512\n9\n13\n8\n10\n9\n9\n16\n"
	if got := runJar(t, graalJava(t), compileJar(t, "power_prefix.able", source)); got != want {
		t.Fatalf("power prefixes: %q, want %q", got, want)
	}
}
