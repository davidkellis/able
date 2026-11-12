package graal

import "testing"

func TestAwaitNativeAndSourceArmsShareSelection(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration,__able_await_default}
struct Await {}
methods Await {fn default<R>(callback:fn()->R)->Awaitable R {__able_await_default(callback)}}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}
fn main() {
 gate:Channel String:=Channel.new(1)
 gate.send("payload")
 task:=spawn {await [gate.await_receive(fn(value:?String)->String {value match {case text:String=>text,case _=>"closed"}}),Await.default(fn()->String {"idle"})]}
 print(task.value())
 next:=spawn {await [gate.await_receive(fn(value:?String)->String {"unexpected"}),Await.default(fn()->String {"idle"})]}
 print(next.value())
 handle:=spawn {"future"}
 mixed:=spawn {await [handle,Ready {value:"source"}]}
 print(mixed.value() match {case "future"=>true,case "source"=>true,case _=>false})
}`})
	runImplementationEntry(t, entry, "payload\nidle\ntrue\n")
}

func TestAwaitFutureArraysAndResultJoins(t *testing.T) {
	source := `fn main() {
 a:=spawn {1_i32};b:=spawn {2_i32}
 values:Array (Future i32):=[a,b]
 task:=spawn {await values}
 print(task.value() match {case 1_i32=>true,case 2_i32=>true,case _=>false})
 gate:Channel String:=Channel.new(1)
 gate.send("present")
 first:=spawn {await [gate.await_receive(fn(value:?String)->String {"present"}),Await.default(fn()->nil {nil})]}
 first_value:?String:=first
 print(first_value match {case text:String=>text,case _=>"absent"})
 second:=spawn {await [gate.await_receive(fn(value:?String)->String {"unexpected"}),Await.default(fn()->nil {nil})]}
 second_value:?String:=second
 print(second_value match {case text:String=>text,case _=>"absent"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_join.able", source)); got != "true\npresent\nabsent\n" {
		t.Fatalf("await array/result join: %q", got)
	}
}

func TestAwaitUnbufferedNativeArmsRendezvous(t *testing.T) {
	source := `fn main() {
 gate:Channel i32:=Channel.new(0)
 receiver:=spawn {await [gate.await_receive(fn(value:?i32)->String {value match {case 42_i32=>"received",case _=>"wrong"}})]}
 sender:=spawn {await [gate.await_send(42_i32,fn()->String {"sent"})]}
 print(sender.value());print(receiver.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_rendezvous.able", source)); got != "sent\nreceived\n" {
		t.Fatalf("await rendezvous: %q", got)
	}
}

func TestAwaitFirstClassNativeArmsUseCanonicalProtocol(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
fn main() {
 gate:Channel i32:=Channel.new(0)
 receive:Awaitable String:=gate.await_receive(fn(value:?i32)->String {value match {case 42_i32=>"received",case _=>"wrong"}})
 send:Awaitable String:=gate.await_send(42_i32,fn()->String {"sent"})
 receivers:Array (Awaitable String):=[receive]
 senders:Array (Awaitable String):=[send]
 receiver:=spawn {await receivers}
 sender:=spawn {await senders}
 print(sender.value());print(receiver.value())
 mutex:=Mutex.new()
 lock:Awaitable String:=mutex.await_lock(fn()->String {"locked"})
 locker:=spawn {await [lock]}
 print(locker.value());mutex.unlock()
}`})
	runImplementationEntry(t, entry, "sent\nreceived\nlocked\n")
}

func TestAwaitSourceWrapperCanWrapNativeWaker(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct State {wakes:i32,cancelled:i32}
struct Wrapped {arm:Awaitable String,state:State}
impl Awaitable String for Wrapped {
 fn is_ready(self:Self)->bool {self.arm.is_ready()}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {
  registration:=self.arm.register(AwaitWaker {wake:fn()->void {self.state.wakes+=1_i32;waker.wake();void}})
  AwaitRegistration {cancel:fn()->void {self.state.cancelled+=1_i32;registration.cancel();void}}
 }
 fn commit(self:Self)->String {self.arm.commit()}
}
fn main() {
 channel:Channel i32:=Channel.new(0)
 state:=State {wakes:0_i32,cancelled:0_i32}
 receive:=channel.await_receive(fn(value:?i32)->String {value match {case 7_i32=>"wrapped",case _=>"wrong"}})
 wrapped:=Wrapped {arm:receive,state:state}
 receiver:=spawn {await [wrapped]}
 future_flush()
 sender:=spawn {await [channel.await_send(7_i32,fn()->String {"sent"})]}
 print(sender.value());print(receiver.value());print(state.cancelled)
}`})
	runImplementationEntry(t, entry, "sent\nwrapped\n1\n")
}
