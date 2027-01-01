package graal

import "testing"

func TestSpawnFunctionValuesAndCallerArgumentOrder(t *testing.T) {
	source := `fn mark(n:i64)->i64 {print(n);n}
fn main() {
  offset:=5_i64
  callable:i64->i64:=fn(n:i64)->i64 {n+offset}
  task:=spawn callable(mark(3))
  print(task.value())
  direct:=spawn (fn(n:i64)->i64 {n*2})(mark(4))
  print(direct.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "spawn_callable.able", source)); got != "3\n8\n4\n8\n" {
		t.Fatalf("spawn callable: %q", got)
	}
}

func TestExplicitGenericParameterChoosesValueView(t *testing.T) {
	source := `fn identity<T>(value:T)->T {value}
fn main() {
  task:=spawn {7_i64}
  print(identity<i64>(task.value()!!))
  alias:=identity<Future i64>(task)
  print(alias)
  print(alias.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_generic_views.able", source)); got != "7\n[future]\n7\n" {
		t.Fatalf("explicit parameter context: %q", got)
	}
}
