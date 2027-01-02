package graal

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func TestPrivateLoopCallbacksPreserveArithmeticPrefixes(t *testing.T) {
	var source, expected strings.Builder
	source.WriteString(strings.ReplaceAll(`fn apply<R>(value:i64,callback:fn(i64)->R)->R {callback(value)}
fn reduce(start:i64,n:i64,initial:i64,offset:i64)->String {
 i:=start;sum:=initial;calls:=0_i64
 do {while i < n {
  sum+=apply(i,fn(value:i64){calls+=1_i64;value+offset});i+=1_i64
 }} rescue {case _:OverflowError=>do {return "${sum}:${i}:${calls}:overflow"}}
 "${sum}:${i}:${calls}:ok"
}
fn main(){
`, "\"", "`"))
	minimum := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 63))
	maximum := big.NewInt(9223372036854775807)
	inside := func(n *big.Int) bool { return n.Cmp(minimum) >= 0 && n.Cmp(maximum) <= 0 }
	for _, row := range [][4]int64{
		{0, 0, 17, 9223372036854775807}, {7, 3, 17, 7}, {-2, 3, 5, 1},
		{0, 17, 0, 7}, {0, 1023, 0, 7}, {0, 1024, 0, 7}, {0, 1025, 0, 7},
		{3, 2052, -17, -7}, {0, 2, 4611686018427387903, 2305843009213693952},
		{0, 2, 4611686018427387903, 2305843009213693953},
		{0, 2, -4611686018427387904, -2305843009213693953},
		{1, 2, 17, 9223372036854775807}, {1, 2, 17, -9223372036854775808},
		{0, 2, 9223372036854775806, 0}, {0, 2, -9223372036854775808, -1},
		{1073741823, 1073741824, 17, 7}, {1073741824, 1073741825, 17, 7},
	} {
		sum, index, calls, state := big.NewInt(row[2]), row[0], 0, "ok"
		for ; index < row[1]; index++ {
			calls++
			term := new(big.Int).Add(big.NewInt(index), big.NewInt(row[3]))
			next := new(big.Int).Add(sum, term)
			if !inside(term) || !inside(next) {
				state = "overflow"
				break
			}
			sum = next
		}
		fmt.Fprintf(&source, "print(reduce(%d_i64,%d_i64,%d_i64,%d_i64))\n", row[0], row[1], row[2], row[3])
		fmt.Fprintf(&expected, "%s:%d:%d:%s\n", sum.String(), index, calls, state)
	}
	source.WriteString("void\n}")
	if got := runJar(t, graalJava(t), compileJar(t, "private_callback_prefixes.able", source.String())); got != expected.String() {
		t.Fatalf("callback prefixes: got\n%s\nwant\n%s", got, expected.String())
	}
}

func TestPrivateLoopCallbacksKeepCapturedWritesChecked(t *testing.T) {
	source := strings.ReplaceAll(`fn counter()->String {
 i:=0_i64;sum:=0_i64
 do {while i < 1_i64 {
  change:=fn(){i=9223372036854775807_i64};change();sum+=1_i64;i+=1_i64
 }} rescue {case _:OverflowError=>do {return "${sum}:${i}:overflow"}}
 "wrong"
}
fn accumulator()->String {
 i:=0_i64;sum:=0_i64
 do {while i < 1_i64 {
  change:=fn(){sum=9223372036854775807_i64};change();sum+=1_i64;i+=1_i64
 }} rescue {case _:OverflowError=>do {return "${sum}:${i}:overflow"}}
 "wrong"
}
fn bound()->i64 {
 i:=0_i64;sum:=0_i64;n:=3_i64
 while i < n {change:=fn(){n=0_i64};change();sum+=1_i64;i+=1_i64};sum
}
fn rhs()->String {
 i:=0_i64;sum:=0_i64
 do {while i < 1_i64 {
  change:=fn()->i64{sum=9223372036854775807_i64;1_i64}
  sum+=change();i+=1_i64
 }} rescue {case _:OverflowError=>do {return "${sum}:${i}:overflow"}}
 "${sum}:${i}"
}
fn main(){print(counter());print(accumulator());print(bound());print(rhs())}
`, "\"", "`")
	// `sum+=change()` reads sum before the call that sets it.
	want := "1:9223372036854775807:overflow\n9223372036854775807:0:overflow\n1\n1:1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "private_callback_captures.able", source)); got != want {
		t.Fatalf("captured loop state: got %q, want %q", got, want)
	}
}
