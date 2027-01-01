package graal

import "testing"

func TestFuturePropagationHandleContexts(t *testing.T) {
	source := `import able.kernel.{Channel}
fn selected(tasks:Array (Future (i64|void)), index:i32)->!(Future (i64|void)) {tasks[index]!}
fn read(tasks:Array (Future (i64|void)), index:i32)->!(i64|void) {(tasks[index]!).value()!}
fn state(tasks:Array (Future (i64|void)))->!FutureStatus {(tasks[0]!).status()}
fn bound(tasks:Array (Future (i64|void)))->!(i64|void) {f:=(tasks[0]!).value;f()!}
fn optional(task:?(Future (i64|void)))->?(Future (i64|void)) {task!}
fn result(task:!(Future (i64|void)))->!(Future (i64|void)) {task!}
fn composite(tasks:Array (Future (i64|void)))->!(i64|void) {
  (if true {do {tasks[0]!}} else {tasks[0]!}).value()!
}
fn computed(task:Future !i64)->!i64 {task.value()!+1_i64}
fn main() {
  gate:Channel i64:=Channel.new(0)
  task:=spawn {gate.receive();value:(i64|void):=17_i64;value}
  tasks:=[task]
  print((state(tasks) or {err=>raise err}) match {case Pending {}=>"pending",case _=>"wrong"})
  alias:Future (i64|void):=selected(tasks,0) or {err=>raise err}
  opt:Future (i64|void):=optional(task) or {raise "missing"}
  res:Future (i64|void):=result(task) or {err=>raise err}
  print(alias.status() match {case Pending {}=>"pending",case _=>"wrong"})
  print(read(tasks,1) or {err=>"bounds"})
  gate.send(1)
  print(read(tasks,0));print(bound(tasks));print(composite(tasks))
  print(opt.value());print(res.value())
  answer:=spawn {value:!i64:=23_i64;value}
  print(computed(answer))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_propagation_context.able", source)); got != "pending\npending\nbounds\n17\n17\n17\n17\n17\n24\n" {
		t.Fatalf("propagated Future contexts: %q", got)
	}
}
