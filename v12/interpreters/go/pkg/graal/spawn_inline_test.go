package graal

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpawnInliningRejectsExpandingCallGraph(t *testing.T) {
	var source strings.Builder
	source.WriteString("fn deep_0()->i64 {1}\n")
	for depth := 1; depth <= 12; depth++ {
		fmt.Fprintf(&source, "fn deep_%d()->i64 {deep_%d()+deep_%d()}\n", depth, depth-1, depth-1)
	}
	source.WriteString("fn main() {task:=spawn deep_12(); print(task)}")
	java := graalJava(t)
	jar := compileJar(t, "expanding_spawn.able", source.String())
	output, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil || strings.Contains(string(output), "Futures.startInline:") || !strings.Contains(string(output), "Futures.start:") {
		t.Fatalf("expanding task proof: %v\n%s", err, output)
	}
}

func TestSpawnInliningRequiresClosedBoundedBody(t *testing.T) {
	source := `fn leaf(n:i64)->i64 {n+1}
fn cpu_work(n:i64)->i64 {leaf(n)*2}
fn yielding_work(n:i64)->i64 {future_yield(); n}
fn recursive_work(n:i64)->i64 {if n == 0_i64 {0_i64} else {recursive_work(n - 1)}}
fn count_steps(n:i64)->i64 {i:=0_i64; while i < n {i=i+1}; i}
fn printing(n:i64)->i64 {print(n);n}
primitive_global:=7
fn primitive_read()->i64 {primitive_global}
gate:=spawn yielding_work(7)
fn global_read()->i64 {gate.value()!!}
fn main() {
  a:=spawn cpu_work(3)
  b:=spawn yielding_work(4)
  c:=spawn recursive_work(2)
  d:=spawn count_steps(5)
  e:=spawn printing(6)
  f:=spawn global_read()
  g:=spawn primitive_read()
  n:=8
  h:=spawn {n+1}
  print(a); print(b); print(c); print(d); print(e); print(f); print(g); print(h)
}`
	java := graalJava(t)
	jar := compileJar(t, "bounded_spawn.able", source)
	output, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, output)
	}
	dump := string(output)
	if strings.Count(dump, "Futures.startInline:") != 1 || strings.Count(dump, "Futures.start:") != 6 || strings.Count(dump, "Futures.startBounded:") != 2 {
		t.Fatalf("unsafe task selection:\n%s", dump)
	}
}

func TestEagerPureFutureKeepsFailureAndCancellationSemantics(t *testing.T) {
	source := `fn divide(n:i64)->i64 {7 // n}
fn leaf(n:i64)->i64 {n+1}
fn main() {
  failed:=spawn divide(0)
  print("created")
  print(failed.value()!! rescue {case err:DivisionByZeroError=>11_i64})
  print(failed.value()!! rescue {case err:DivisionByZeroError=>12_i64})
  finished:=spawn leaf(4)
  finished.cancel()
  print(finished.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "eager_future_failure.able", source)); got != "created\n11\n12\n5\n" {
		t.Fatalf("eager future: %q", got)
	}
}

func TestInlineFutureRestoresParentContext(t *testing.T) {
	source := `fn leaf(n:i64)->i64 {n+1}
fn parent()->i64 {
  child:=spawn leaf(4)
  x:i64:=child.value()!!
  if future_cancelled() {0_i64} else {x}
}
fn main() {
  task:=spawn parent()
  print(task.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "bounded_spawn_context.able", source)); got != "5\n" {
		t.Fatalf("inline context: %q", got)
	}
}
