package graal

import "testing"

// A reference local declared in a loop no longer keeps the previous
// iteration's value reachable while its next initializer runs (the JVM
// interpreter treats every slot as live). Shadowed names and an initializer
// that leaves the loop keep their meaning.
func TestLoopLocalReleasesPreviousIteration(t *testing.T) {
	source := `prelude java {
final class Held { static java.lang.ref.WeakReference<Object> last; }
}
extern java fn track(values: Array i64) -> void { Held.last = new java.lang.ref.WeakReference<>(values); }
extern java fn released() -> bool {
  for (int i = 0; i < 5 && Held.last.get() != null; i++) System.gc();
  return Held.last.get() == null;
}
fn fill(round: i32) -> Array i64 {
  if round > 0 { print(released()) }
  values: Array i64 := Array.with_capacity(1)
  values.push(round as i64)
  values
}
fn pick(i: i32) -> ?String { if i < 1 { ` + "`v${i}`" + ` } else { nil } }
fn main() {
  round := 0
  while round < 3 {
    values := fill(round)
    track(values)
    round = round + 1
  }
  s := "outer"
  i := 0
  while i < 2 { s := ` + "`inner${i}`" + `; i = i + 1 }
  print(s)
  i = 0
  loop {
    s := pick(i) or { break }
    print(s)
    i = i + 1
  }
  print(s)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "loop_local_release.able", source)); got != "true\ntrue\nouter\nv0\nouter\n" {
		t.Fatalf("loop locals: %q", got)
	}
}
