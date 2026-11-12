package graal

import "testing"

func TestBoundedTasksInstallAndRestoreContext(t *testing.T) {
	source := `fn leaf()->bool {future_yield(); future_cancelled()}
fn parent()->i64 {
  child:=spawn leaf()
  flag:bool:=child
  if flag || future_cancelled() {0_i64} else {7_i64}
}
fn main() {
  a:=spawn leaf()
  print(a.value())
  task:=spawn parent()
  print(task.value())
  print(future_cancelled() rescue {case err:FutureError=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "bounded_context.able", source)); got != "false\n7\nfalse\n" {
		t.Fatalf("bounded task context: %q", got)
	}
}

func TestUnbufferedChannelHandoffUsesIndependentTask(t *testing.T) {
	source := `fn step(n:i64)->i64 {
  gate:=Channel.new(0)
  task:=spawn {gate.send("ready"); n+1}
  gate.receive()
  task
}
fn main() {print(step(6))}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbuffered_handoff.able", source)); got != "7\n" {
		t.Fatalf("channel handoff: %q", got)
	}
}
