package graal

import "testing"

func TestFutureCompositeHandleContextsDoNotWait(t *testing.T) {
	source := `fn label(s:FutureStatus)->String {s match {case Pending {}=>"pending",case _=>"terminal"}}
fn main() {
  gate:Channel String:=Channel.new(1)
  task:=spawn {gate.receive(); "ready"}
  alias:=if true {task} else {task}
  block:=do {task}
  selected:=true match {case true=>task,case _=>task}
  handles:=[alias,block,selected]
  task
  print(label(alias.status()))
  print(label(block.status()))
  print(label(selected.status()))
  print(label((handles[0] or {err=>raise err}).status()))
  gate.send("release")
  print((handles[1] or {err=>raise err}).value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_composite_contexts.able", source)); got != "pending\npending\npending\npending\nready\n" {
		t.Fatalf("composite handle contexts: %q", got)
	}
}
