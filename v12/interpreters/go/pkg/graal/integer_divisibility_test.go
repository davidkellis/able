package graal

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestDivisibilityInverseInterval(t *testing.T) {
	check := func(value, divisor uint64, unsigned bool) {
		t.Helper()
		inverse, bias, limit := divisibilityConstants(divisor, unsigned)
		got := value*inverse+bias <= limit
		want := value%divisor == 0
		if !unsigned {
			want = int64(value)%int64(divisor) == 0
		}
		if got != want {
			t.Fatalf("value=%x divisor=%d unsigned=%v: got %v want %v", value, divisor, unsigned, got, want)
		}
	}
	for divisor := uint64(3); divisor < 128; divisor += 2 {
		for value := int64(-128); value < 256; value++ {
			check(uint64(value), divisor, false)
			if value >= 0 {
				check(uint64(value), divisor, true)
			}
		}
	}
	divisors := []uint64{3, 5, 7, 9, 127, 255, 257, 65535, 2147483647, 4294967295, 9223372036854775807}
	for _, divisor := range divisors {
		for value := int64(-32768); value <= 32767; value++ {
			check(uint64(value), divisor, false)
		}
	}
	random := rand.New(rand.NewSource(314159))
	for i := 0; i < 20000; i++ {
		divisor := random.Uint64() | 3
		check(random.Uint64(), divisor, true)
		multiple := (random.Uint64() / divisor) * divisor
		check(multiple, divisor, true)
		check(multiple+1, divisor, true)
		divisor &= 0x7fffffffffffffff
		check(random.Uint64(), divisor, false)
		multiple = ((random.Uint64() & 0x7fffffffffffffff) / divisor) * divisor
		check(multiple, divisor, false)
		check(-multiple, divisor, false)
		check(-multiple-1, divisor, false)
	}
	for _, divisor := range divisors {
		for _, value := range []uint64{0, 1, 1<<63 - 1, 1 << 63, 1<<63 + 1, ^uint64(0), divisor, -divisor} {
			check(value, divisor, false)
			check(value, divisor, true)
		}
	}
}

func TestConstantDivisibilityPreservesRuntimeSemantics(t *testing.T) {
	var source, want strings.Builder
	source.WriteString("fn side(n:i64)->i64 { print(\"operand\"); n }\nfn main(){\n")
	for _, divisor := range []int64{3, 5, 7, 127, 257, 2147483647, 9223372036854775807} {
		for _, value := range []int64{-9223372036854775808, -9223372036854775807, -divisor, -divisor + 1, -1, 0, 1, divisor - 1, divisor, 9223372036854775807} {
			fmt.Fprintf(&source, "print(%d_i64 %% %d_i64 == 0)\nprint(0 != %d_i64 %% %d_i64)\n", value, divisor, value, divisor)
			fmt.Fprintf(&want, "%v\n%v\n", value%divisor == 0, value%divisor != 0)
		}
	}
	for _, divisor := range []uint64{3, 5, 7, 4294967295, 9223372036854775809, 18446744073709551615} {
		for _, value := range []uint64{0, 1, divisor - 1, divisor, 9223372036854775807, 9223372036854775808, 18446744073709551615} {
			fmt.Fprintf(&source, "print(%d_u64 %% %d_u64 == 0_u64)\n", value, divisor)
			fmt.Fprintf(&want, "%v\n", value%divisor == 0)
		}
	}
	source.WriteString(`print(side(-9_i64)%3_i64==0)
print(0==side(-8_i64)%3_i64)
print((side(10_i64)%5_i64==0) && (side(6_i64)%3_i64!=0))
print(-128_i8%3_i8==0_i8)
print(-32768_i16%7_i16!=0_i16)
print(4294967295_u32%5_u32==0_u32)
print(4_i64 + (if side(21_i64)%7_i64==0 {9_i64} else {2_i64}))
do { print(1_i64%0_i64==0) } rescue {case _:Error=>print("zero")}
do { print(-9223372036854775808_i64%-1_i64==0) } rescue {case _:Error=>print("overflow")}
}`)
	want.WriteString("operand\ntrue\noperand\nfalse\noperand\noperand\nfalse\nfalse\ntrue\ntrue\noperand\n13\nzero\noverflow\n")
	if got := runJar(t, graalJava(t), compileJar(t, "constant_divisibility.able", source.String())); got != want.String() {
		t.Fatalf("constant divisibility: %q, want %q", got, want.String())
	}
}

func TestConstantDivisibilityPreservesLiteralDiagnostics(t *testing.T) {
	for _, expression := range []string{
		"1_i8 % 129_i8 == 0", "0 == 1_i8 % 129_i8",
		"1_i64 % 18446744073709551615_i64 != 0",
	} {
		if _, err := compileSource("invalid_divisibility.able", []byte("fn main(){print("+expression+")}")); err == nil || !strings.Contains(err.Error(), "does not fit") {
			t.Fatalf("%s lost literal diagnostic: %v", expression, err)
		}
	}
}
