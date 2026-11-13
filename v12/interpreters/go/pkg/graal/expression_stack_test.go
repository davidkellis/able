package graal

import "testing"

const euclidNestedSource = `
fn add(a: i64, b: i64) -> i64 { a + b }
fn pick(n: i64) -> i64 {
  xs := [n, n + 1, n + 2, n + 3]
  ;(xs[n % 4] or {err=>raise err})
}
fn main() {
  print(pick(6))
  print(add(100, 17 % 5))
  print(add(100, -17 // 5))
  xs := [17 % 5, -17 // 5]
  print((xs[0] or {err=>raise err}))
  print((xs[1] or {err=>raise err}))
  print(100 + 17 % 5)
}
`

func TestNestedEuclideanOperands(t *testing.T) {
	jar := compileJar(t, "nested_euclid.able", euclidNestedSource)
	if got := runJar(t, graalJava(t), jar); got != "8\n102\n96\n2\n-4\n102\n" {
		t.Fatalf("nested Euclidean operands: %q", got)
	}
}

func TestNestedEuclideanMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping interpreter parity in short mode")
	}
	jar := compileJar(t, "nested_euclid.able", euclidNestedSource)
	got := runJar(t, graalJava(t), jar)
	if want := runReferenceInterpreter(t, euclidNestedSource); got != want {
		t.Fatalf("Graal %q, interpreter %q", got, want)
	}
}
