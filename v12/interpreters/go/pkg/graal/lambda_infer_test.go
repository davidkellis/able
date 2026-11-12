package graal

import (
	"strings"
	"testing"
)

func TestForwardCallableContext(t *testing.T) {
	source := `fn main() { print(apply({ x => x+1 })) }
fn apply(f:(i32)->i32)->i32 { f(4) }`
	if got := runJar(t, graalJava(t), compileJar(t, "forward_callable.able", source)); got != "5\n" {
		t.Fatalf("forward callable: %q", got)
	}
}

func TestMonomorphicLocalLambdaConstraints(t *testing.T) {
	source := `
struct Box { value: i32 }
fn apply(f:(i32)->i32)->i32 { f(5) }
fn main() {
  offset := 10
  inc := { x => x + offset }
  print(inc(2)); print(inc(3))
  double = { x => x * 2 }
  print(apply(double))
  typed: (i64)->i64 := { value => value + 1 }
  print(typed(8))
  id := { value => value }
  box := Box { value: 7 }
  alias := id(box)
  alias.value = 9
  print(box.value)
  make := fn() { Box { value: 11 } }
  print(make().value)
}`
	want := "12\n13\n10\n9\n9\n11\n"
	if got := runJar(t, graalJava(t), compileJar(t, "lambda_constraints.able", source)); got != want {
		t.Fatalf("local lambda output %q, want %q", got, want)
	}
}

func TestLocalLambdaConflictingSignaturesRejected(t *testing.T) {
	for _, source := range []string{
		`fn main() { id := { x => x }; id(1); id(2_i64) }`,
		`fn a(f:(i32)->i32)->i32 { f(1) }
         fn b(f:(i64)->i64)->i64 { f(1) }
         fn main() { id := { x => x }; a(id); b(id) }`,
	} {
		_, err := compileSource("lambda_conflict.able", []byte(source))
		if err == nil || !strings.Contains(err.Error(), "conflicting callable constraints") {
			t.Fatalf("conflicting lambda signatures: %v", err)
		}
	}
}
