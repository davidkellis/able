package graal

import "testing"

func TestForPatternValuesAndCaptures(t *testing.T) {
	source := `
struct Point { x: i32, y: i32 }
union Val = i32 | String
fn take(n:i32,v:void)->i32 { n }
fn main() {
  pairs := [[1,2],[3,4]]
  sum := 0
  for [x,y] in pairs { sum = sum+x+y }
  print(sum)
  result := do { for [x,y] in [[1],[2,3]] { sum=sum+x+y } } rescue { case err: Error => err }
  print(result match {case _:Error=>"mismatch",case _=>"wrong"})
  print(sum)
  for Point {x,y} in [Point{x:5,y:6}] { print(x+y) }
  vals: Array Val := [1,2,"stop",3]
  typed := do { for value:i32 in vals { print(value) } } rescue { case err: Error => err }
  print(typed match {case _:Error=>true,case _=>false})
  print(do { for _ in [1,2] { break 7 } })
  print(do { for _ in [1,2] { break } })
  print(take(100,do { for [x,y] in pairs { if x == 3 { break 9 } } }))
  first: ()->i32 := fn()->i32 { -1 }
  second: ()->i32 := fn()->i32 { -1 }
  for n in [1,2] {
    if n == 1 { first = fn()->i32 { n } } else { second = fn()->i32 { n } }
  }
  print(first()); print(second())
  for [x,y] in pairs {
    if x == 1 { first = fn()->i32 { x+y } } else { second = fn()->i32 { x+y } }
  }
  print(first()); print(second())
  for point in [Point{x:1,y:2},Point{x:3,y:4}] {
    point match { case Point{x,y} => if x == 1 { first = fn()->i32 { x+y } } else { second = fn()->i32 { x+y } } }
  }
  print(first()); print(second())
}`
	want := "10\nmismatch\n10\n11\n1\n2\ntrue\n7\nnil\n100\n1\n2\n3\n7\n3\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "for_patterns.able", source)); got != want {
		t.Fatalf("for patterns output %q, want %q", got, want)
	}
}

func TestTypedRangeEndpoints(t *testing.T) {
	source := `
fn main() {
  sum := 0
  for n in 1..3 { sum=sum+n }
  print(sum)
  for n in 9223372036854775806_i64..9223372036854775807_i64 { print(n) }
  for n in (-9223372036854775807_i64).down_to(-9223372036854775808_i64) { print(n) }
  for n in 18446744073709551614_u64..18446744073709551615_u64 { print(n) }
  for n in 18446744073709551615_u64.down_to(18446744073709551614_u64) { print(n) }
}`
	want := "6\n9223372036854775806\n9223372036854775807\n-9223372036854775807\n-9223372036854775808\n18446744073709551614\n18446744073709551615\n18446744073709551615\n18446744073709551614\n"
	if got := runJar(t, graalJava(t), compileJar(t, "range_endpoints.able", source)); got != want {
		t.Fatalf("range output %q, want %q", got, want)
	}
}
