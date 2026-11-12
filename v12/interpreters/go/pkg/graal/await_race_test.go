package graal

import "testing"

func TestAwaitCancellationUnparksAndRetiresTask(t *testing.T) {
	source := `fn main() {
  gate:Channel String:=Channel.new(0)
  task:=spawn {await [gate.await_receive(fn(value:?String)->i64 {1_i64})]}
  future_flush()
  task.cancel()
  while future_pending_tasks()>0 {}
  print(task.status() match {case Cancelled {}=>true,case _=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_cancel.able", source)); got != "true\n" {
		t.Fatalf("await cancellation: %q", got)
	}
}

func TestAwaitCompetingReceiversCommitExactlyOnce(t *testing.T) {
	source := `fn receive(gate:Channel String)->i64 {
  await [gate.await_receive(fn(value:?String)->i64 {
    value match {case text:String=>1_i64,case _=>1000_i64}
  }), Await.default(fn()->i64 {0_i64})]
}
fn main() {
  sum:=0_i64
  i:=0_i64
  while i < 100 {
    gate:Channel String:=Channel.new(1)
    gate.send("single")
    first:=spawn receive(gate)
    second:=spawn receive(gate)
    a:i64:=first
    b:i64:=second
    sum=sum+a+b
    i=i+1
  }
  print(sum)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_competition.able", source)); got != "100\n" {
		t.Fatalf("await resource commit: %q", got)
	}
}
