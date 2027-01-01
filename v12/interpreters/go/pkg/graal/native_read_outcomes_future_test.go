package graal

import "testing"

func TestNativeReadOutcomeFutureReceiversKeepPendingHandles(t *testing.T) {
	source := `fn selected(values:Array (Future i64),key:i64)->!(Future i64) {values[key]}
fn main(){
 gate:Channel i64:=Channel.new(1)
 task:Future i64:=spawn {gate.receive() or {raise "receive failed"}}
 fallback_gate:Channel i64:=Channel.new(1)
 fallback:Future i64:=spawn {fallback_gate.receive() or {raise "receive failed"}}
 values:=[task]
 future_flush()
 print((values[0] or {err=>raise err}).status() match {case Pending {}=>true,case _=>false})
 print((values[99] or {fallback}).status() match {case Pending {}=>true,case _=>false})
 print((selected(values,0) or {err=>raise err}).status() match {case Pending {}=>true,case _=>false})
 print((if true {values[0] or {err=>raise err}} else {fallback}).status() match {case Pending {}=>true,case _=>false})
 print((do {values[0] or {err=>raise err}}).status() match {case Pending {}=>true,case _=>false})
 status := (values[0] or {err=>raise err}).status
 print(status() match {case Pending {}=>true,case _=>false})
 gate.send(23_i64)
 print((values[0] or {err=>raise err}).value() or {-1_i64})
 fallback.cancel()
 future_flush()
 print(fallback.status() match {case Cancelled {}=>true,case _=>false})
}`
	want := "true\ntrue\ntrue\ntrue\ntrue\ntrue\n23\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_future_outcome_handles.able", source)); got != want {
		t.Fatalf("handled indexed Future receivers %q, want %q", got, want)
	}
}

func TestNativeReadOutcomesOfTaskResults(t *testing.T) {
	source := `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn failed()->!i64 {Problem {message:"returned"}}
fn main(){
 task:=spawn failed()
 print(task.value() or {err=>print(err.message());41_i64})
 values:=[task]
 print(values[0]!!.value() or {err=>print(err.message());42_i64})
 print(values[99]?.value() or {err=>err.message()})
 print(task.status() match {case Resolved {}=>true,case _=>false})
}`
	want := "returned\n41\nreturned\n42\nindex 99 out of bounds for length 1\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_future_outcome_values.able", source)); got != want {
		t.Fatalf("ordinary indexed Future value handling %q, want %q", got, want)
	}
}

func TestNativeReadOutcomeBoundFutureMethodsCaptureOnce(t *testing.T) {
	source := `fn receiver(task:Future i64)->Future i64 {print("receiver");task}
fn main(){
 gate:Channel i64:=Channel.new(1)
 task:Future i64:=spawn {gate.receive() or {raise "receive failed"}}
 other_gate:Channel i64:=Channel.new(1)
 other:Future i64:=spawn {other_gate.receive() or {raise "receive failed"}}
 status:=receiver(task).status
 value:=receiver(task).value
 cancel:=receiver(other).cancel
 future_flush()
 print(status() match {case Pending {}=>true,case _=>false})
 task=spawn {99_i64}
 gate.send(23_i64)
 print(value() or {-1_i64})
 print(value() or {-1_i64})
 cancel()
 future_flush()
 print(other.status() match {case Cancelled {}=>true,case _=>false})
}`
	want := "receiver\nreceiver\nreceiver\ntrue\n23\n23\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_future_bound_captures.able", source)); got != want {
		t.Fatalf("bound Future receiver capture %q, want %q", got, want)
	}
}

func TestNativeReadOutcomeBoundFutureMethodsKeepCallablePool(t *testing.T) {
	source := `fn status(task:Future i64)->String {"scoped"}
fn main(){task:=spawn {7_i64};print(task.status());bound:=task.status;print(bound())}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_future_bound_pool.able", source)); got != "scoped\nscoped\n" {
		t.Fatalf("bound Future callable lookup %q", got)
	}
}
