package graal

import "testing"

func TestInferredFunctionAndLambdaReturns(t *testing.T) {
	source := `
fn forward(n: i32) { later(n) }
fn later(n: i32) { n + 1 }
fn early(flag: bool) { if flag { return 4 }; 8 }
fn arms(flag: bool) { if flag { return "early" } else { "tail" } }
fn all(flag: bool) { if flag { return 1 } else { return 2 } }
fn assign() { x := 3 }
fn identity<T>(item: T) { item }
fn greet() { print("hi") }
fn add(a:i32,b:i32)->i32 { a+b }
fn inner_return(flag:bool)->i32 { add(100,do { if flag { return 7 };4 }) }
fn main() {
  print(forward(9))
  print(early(true)); print(early(false))
  print(arms(true)); print(arms(false))
  print(all(true)); print(all(false))
  print(assign())
  print(identity(23))
  offset := 10
  f := fn(n: i32) { n + offset }
  print(f(2))
  offset = 20
  print(f(2))
  zero := { => 0 }
  print(zero())
  outer := fn(n:i32) { fn(x:i32) { n + x + offset } }
  plus := outer(3)
  print(plus(4))
  say := greet
  result := say()
  print(result)
  print(inner_return(true)); print(inner_return(false))
}`
	want := "10\n4\n8\nearly\ntail\n1\n2\n3\n23\n12\n22\n0\n27\nhi\nvoid\n7\n104\n"
	if got := runJar(t, graalJava(t), compileJar(t, "return_infer.able", source)); got != want {
		t.Fatalf("inferred returns output %q, want %q", got, want)
	}
}
