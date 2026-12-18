package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestIntegerWidths(t *testing.T) {
	java := graalJava(t)
	for _, row := range []struct{ typ, max, min string }{
		{"i8", "127", "-128"}, {"i16", "32767", "-32768"},
		{"i32", "2147483647", "-2147483648"},
		{"i64", "9223372036854775807", "-9223372036854775808"},
		{"u8", "255", "0"}, {"u16", "65535", "0"},
		{"u32", "4294967295", "0"}, {"u64", "18446744073709551615", "0"},
		{"i128", "170141183460469231731687303715884105727", "-170141183460469231731687303715884105728"},
		{"u128", "340282366920938463463374607431768211455", "0"},
	} {
		t.Run(row.typ, func(t *testing.T) {
			src := fmt.Sprintf(`
fn plus(a: %[1]s, b: %[1]s) -> %[1]s { a + b }
fn main() {
  max := %[2]s_%[1]s
  min := %[3]s_%[1]s
  one := 1_%[1]s
  print(max)
  print(min)
  print(plus(max, one) rescue { case OverflowError {} => 0_%[1]s })
  print(max.wrapping_add(one))
  print(max.saturating_add(one))
  print(max.checked_add(one) match { case nil => true, case _ => false })
  print(one.checked_add(one)!)
  print(plus(3, 4))
  print(max > min)
  print(max == max)
  print(max < min)
}`, row.typ, row.max, row.min)
			wrapped := row.min
			want := strings.Join([]string{row.max, row.min, "0", wrapped, row.max, "true", "2", "7", "true", "true", "false", ""}, "\n")
			if got := runJar(t, java, compileJar(t, row.typ+".able", src)); got != want {
				t.Fatalf("output %q, want %q", got, want)
			}
		})
	}
}

func TestIntegerContextsAndPromotion(t *testing.T) {
	src := `
struct Small { value: u8 }
fn small() -> i8 { -128 }
fn accept(x: i8) -> i8 { x }
fn main() {
  a := 2147483647
  print((a + 1) rescue { case OverflowError {} => -1 })
  print(small())
  print(accept(127))
  print(Small { value: 255 }.value)
  print(5_i8 + 10_u16)
  x: u8 := 250
  print(x + 5)
  xs: Array i8 := [-128, 127]
  xs[0] = 2
  print(xs[0])
  print(256_i64 as u8)
  print(-1_i64 as u64)
  print(18446744073709551615_u64 as f64)
  print(9223372036854775808.0 as u64)
  print(255.9 as u8)
}`
	want := "-1\n-128\n127\n255\n15\n255\n2\n0\n18446744073709551615\n1.8446744073709552e19\n9223372036854775808\n255\n"
	if got := runJar(t, graalJava(t), compileJar(t, "integer_context.able", src)); got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}

func TestIntegerLiteralRejections(t *testing.T) {
	for _, src := range []string{
		"fn main() { x: u8 := 256 }",
		"fn main() { x: i8 := -129 }",
		"fn main() { x := 3000000000 }",
		"fn take(x: u8) {}\nfn main() { take(1_i64) }",
		"fn take(x: u8) {}\nfn main() { take(256) }",
	} {
		if _, err := compileSource("integer_bad.able", []byte(src)); err == nil {
			t.Fatalf("accepted invalid integer program %s", src)
		}
	}
}

func TestNativeNonScalarDynamicArgumentsHaveCheckedBoundaries(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	src := `struct Item {value:i64}
fn main() {
 p:=dyn.def_package("integer.arguments")!
 p.def("struct Item {value:i64};fn make()->Item {Item{value:7_i64}};fn item(value:Item)->i64 {value.value};fn wide(values:Array i128)->i128 {values[0] or {err=>raise err}}")!
 dynimport integer.arguments.{item,make,wide}
 print(wide([1_i128]));print(item(make()))
 do {wide([1_i64])} rescue {case _:Error=>print("array type rejected")}
 do {item(Item{value:9_i64})} rescue {case _:Error=>print("nominal identity rejected")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_boundary.able", src)); got != "1\n7\narray type rejected\nnominal identity rejected\n" {
		t.Fatalf("checked non-scalar arguments: %q", got)
	}
}

func TestIntegerShiftsAndCompoundOverflow(t *testing.T) {
	src := `
fn plus(x: i8) -> i8 { x += 1_i8; x }
fn main() {
  print((plus(127)) rescue { case OverflowError {} => 0_i8 })
  print(1_i8 .<< 6_i64)
  print((-128_i8) .>> 7)
  print(255_u8 .>> 7)
  print(1_u64 .<< 63)
  print(18446744073709551615_u64 .>> 63)
  print((1_i8 .<< 8) rescue { case ShiftOutOfRangeError {} => 0_i8 })
  print((64_i8 .<< 1) rescue { case OverflowError {} => 0_i8 })
  print((128_u8 .<< 1) rescue { case OverflowError {} => 0_u8 })
  print(.~ 255_u8)
}`
	want := "0\n64\n-1\n1\n9223372036854775808\n1\n0\n-128\n0\n0\n"
	if got := runJar(t, graalJava(t), compileJar(t, "integer_shift.able", src)); got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}
