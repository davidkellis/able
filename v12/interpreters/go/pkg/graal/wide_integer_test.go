package graal

import "testing"

func TestWideIntegerValuesAcrossLanguageBoundaries(t *testing.T) {
	source := `struct Box T {value:T}
interface Value for T {fn value(self:Self)->Self}
impl Value for i128 {fn value(self:Self)->Self {self}}
fn identity<T>(value:T)->T {value}
fn widened(value:i64)->i128 {value}
fn doubled(value:i128)->i128 {value+value}
fn main() {
  a:i128:=18446744073709551616
  print(a);print(doubled(a));print(widened(-1_i64))
  print(18446744073709551615_u64+(-1_i32))
  print(identity(a));print(Box {value:a}.value)
  values:Array i128:=[a,-1_i128]
  values[1]=values[0]!+7
  print(values[1]!)
  view:Value:=a
  print(view.value() match {case value:i128=>value,case _=>0_i128})
  task:=spawn {a+3}
  print(task.value() or {0_i128})
  read:()->i128:=fn()->i128 {a}
  a=a+4
  print(read())
  value:i128|String:=a
  print(value match {case x:i128=>x,case _=>0_i128})
}`
	want := "18446744073709551616\n36893488147419103232\n-1\n18446744073709551614\n18446744073709551616\n18446744073709551616\n18446744073709551623\n18446744073709551616\n18446744073709551619\n18446744073709551620\n18446744073709551620\n"
	if got := runJar(t, graalJava(t), compileJar(t, "wide_boundaries.able", source)); got != want {
		t.Fatalf("wide value boundaries: %q, want %q", got, want)
	}
}

func TestWideIntegerDivisionPowerAndShifts(t *testing.T) {
	source := `fn pair(a:i128,b:i128)->DivMod i128 {a /% b}
fn main() {
  print(-5_i128//3);print(-5_i128%3)
  print(5_i128//(-3));print(-5_i128//(-3))
  result:=pair(-18446744073709551617_i128,3_i128)
  print(result.quotient);print(result.remainder)
  small:=(-5_i8) /% 3_i8
  print(small.quotient);print(small.remainder)
  print(18446744073709551615_u64//3_u64)
  print(18446744073709551615_u64%3_u64)
  print(3_u64^40_u64)
  print(2_i128^100)
  print(1_u128 .<< 127);print((.~ 0_u128) .>> 127)
  print((-1_i128) .>> 127);print(1_i64 .<< 3_i128)
  print((1_i128 .<< 128) rescue {case ShiftOutOfRangeError{}=>0_i128})
  print((1_i128//0) rescue {case DivisionByZeroError{}=>0_i128})
  print((2_i128^(-1_i128)) rescue {case NegativeExponentError{}=>0_i128})
  print(((-170141183460469231731687303715884105728_i128)//(-1)) rescue {case OverflowError{}=>0_i128})
  print(((-128_i8)%(-1_i8)) rescue {case OverflowError{}=>0_i8})
  print(7_i128+((1_i128//0) rescue {case DivisionByZeroError{}=>2}))
}`
	want := "-2\n1\n-1\n2\n-6148914691236517206\n1\n-2\n1\n6148914691236517205\n0\n12157665459056928801\n1267650600228229401496703205376\n170141183460469231731687303715884105728\n1\n-1\n8\n0\n0\n0\n0\n0\n9\n"
	if got := runJar(t, graalJava(t), compileJar(t, "wide_operations.able", source)); got != want {
		t.Fatalf("wide operations: %q, want %q", got, want)
	}
}

func TestWideIntegerCastsAndNarrowing(t *testing.T) {
	source := `fn main() {
  print(-1_i64 as u128)
  print(18446744073709551615_u64 as i128)
  print(340282366920938463463374607431768211455_u128 as i128)
  print(340282366920938463463374607431768211455_u128 as u8)
  print(255_i128 as i8)
  print(-1_i128 as f64);print(-1_i128 as f32)
  print(18446744073709551616_i128 as f64)
  print(18446744073709551616.0 as i128)
  print(-0.9 as u128)
  print((170141183460469231731687303715884105728.0 as i128) rescue {case OverflowError{}=>0_i128})
  print((340282366920938463463374607431768211456.0 as u128) rescue {case OverflowError{}=>0_u128})
}`
	want := "340282366920938463463374607431768211455\n18446744073709551615\n-1\n255\n-1\n-1.0\n-1.0\n1.8446744073709552e19\n18446744073709551616\n0\n0\n0\n"
	if got := runJar(t, graalJava(t), compileJar(t, "wide_casts.able", source)); got != want {
		t.Fatalf("wide casts: %q, want %q", got, want)
	}
}
