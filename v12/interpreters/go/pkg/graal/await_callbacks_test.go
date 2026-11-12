package graal

import "testing"

func TestAwaitCallbacksRetainValuesCapturesAndResults(t *testing.T) {
	source := `struct Box {value:i32}
fn main() {
 count:=2
 callback:=fn()->String {count+=3;"idle"}
 text:=spawn {await [Await.default(callback)]}
 print(text.value());print(count)
 flag:=spawn {await [Await.default(fn()->bool {true})]}
 print(flag.value())
 box:=spawn {await [Await.default(fn()->Box {Box {value:7_i32}})]}
 print(box.value()!.value)
 done:=spawn {await [Await.default(fn()->void {count+=1;void})]}
 done.value()!
 print(count)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_callback_results.able", source)); got != "idle\n5\ntrue\n7\n6\n" {
		t.Fatalf("callback values: %q", got)
	}
}

func TestAwaitReceiveCallbacksUseActualElementTypes(t *testing.T) {
	source := `fn main() {
 gate:Channel i32:=Channel.new(1)
 gate.send(7_i32)
 callback:=fn(value:?i32)->i32 {value match {case n:i32=>n+1_i32,case _=>0_i32}}
 first:=spawn {await [gate.await_receive(callback)]}
 print(first.value())
 gate.close()
 count:=0
 second:=spawn {await [gate.await_receive(fn(value) {count+=1;value==nil})]}
 print(second.value());print(count)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_callback_elements.able", source)); got != "8\ntrue\n1\n" {
		t.Fatalf("callback parameters: %q", got)
	}
}

func TestAwaitCallbackConstructionOrder(t *testing.T) {
	source := `fn channel()->Channel i32 {print("receiver");gate:Channel i32:=Channel.new(1);gate.send(3_i32);gate}
fn callback()->(?i32)->i32 {print("callback");return fn(value:?i32)->i32 {print("commit");value match {case n:i32=>n,case _=>0_i32}}}
fn main(){task:=spawn {await [channel().await_receive(callback())]};print(task.value())}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_callback_order.able", source)); got != "receiver\ncallback\ncommit\n3\n" {
		t.Fatalf("callback order: %q", got)
	}
}

func TestAwaitConditionalCallbackValue(t *testing.T) {
	source := `fn main(){a:=fn()->i32 {3_i32};b:=fn()->i32 {4_i32};task:=spawn {await [Await.default(if true {a} else {b})]};print(task.value())}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_conditional_callback.able", source)); got != "3\n" {
		t.Fatal(got)
	}
}

func TestAwaitSendPayloadContextAndCallback(t *testing.T) {
	source := `fn main(){gate:Channel f64:=Channel.new(1);task:=spawn {await [gate.await_send(1.5,fn()->String {"sent"})]};print(task.value());print(gate.receive())}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_send_payload.able", source)); got != "sent\n1.5\n" {
		t.Fatal(got)
	}
}
