package graal

import "testing"

func TestAwaitCallbacksRetainValuesCapturesAndResults(t *testing.T) {
	source := `struct Box {value:i32}
fn main() {
 count:=2
 callback:=fn()->String {count+=3;"idle"}
 text:=spawn {await([Await.default(callback)])}
 print(text.value());print(count)
 flag:=spawn {await([Await.default(fn()->bool {true})])}
 print(flag.value())
 box:=spawn {await([Await.default(fn()->Box {Box {value:7_i32}})])}
 print(box.value()!.value)
 done:=spawn {await([Await.default(fn()->void {count+=1;void})])}
 done.value()!
 print(count)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_callback_results.able", source)); got != "idle\n5\ntrue\n7\n6\n" {
		t.Fatalf("callback values: %q", got)
	}
}

func TestAwaitConditionalCallbackValue(t *testing.T) {
	source := `fn main(){a:=fn()->i32 {3_i32};b:=fn()->i32 {4_i32};task:=spawn {await([Await.default(if true {a} else {b})])};print(task.value())}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_conditional_callback.able", source)); got != "3\n" {
		t.Fatal(got)
	}
}
