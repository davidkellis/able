package graal

import "testing"

func TestFutureCanonicalStatusAndNonblockingObservation(t *testing.T) {
	source := `fn label(s:FutureStatus)->String {
  s match {case Pending {}=>"pending", case Resolved {}=>"resolved", case Cancelled {}=>"cancelled", case Failed {error}=>error.message()}
}

fn fail()->i64 {raise "boom"}
fn main() {
  gate:=Channel.new(1)
  gate.send("seed"); gate.receive()
  task:=spawn {gate.receive(); "done"}
  future_flush()
  print("state:"+label(task.status()))
  gate.send("release")
  print(task.value())
  print(label(task.status()))
  broken:=spawn fail()
  future_flush()
  print(label(broken.status()))
  cancelled:=spawn {gate.receive(); 1_i64}
  cancelled.cancel()
  print(label(cancelled.status()))
}`
	want := "state:pending\ndone\nresolved\nboom\ncancelled\n"
	if got := runJar(t, graalJava(t), compileJar(t, "future_status.able", source)); got != want {
		t.Fatalf("future status %q, want %q", got, want)
	}
}

func TestStatusDoesNotInvokeUserErrorMessage(t *testing.T) {
	source := `struct Broken {}
impl Error for Broken {fn message(self:Self)->String {print("wrong"); "broken"} fn cause(self:Self)->?Error {nil}}
fn fail()->i64 {raise Broken {}}
fn main() {
  task:=spawn fail()
  future_flush()
  print(task.status() match {case Failed {error}=>true,case _=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "nonblocking_status.able", source)); got != "true\n" {
		t.Fatalf("status invoked user code: %q", got)
	}
}

func TestFutureCanonicalErrorsSurviveSourceNameShadowing(t *testing.T) {
	source := `struct FutureError {n:i64}
struct Failed {n:i64}
fn fail()->i64 {raise "boom"}
fn main() {
  local:=FutureError {n:7}
  task:=spawn fail()
  print(local.n)
  print(task.value() or {err=>print(err.message()); 9_i64})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_error_shadow.able", source)); got != "7\nFuture failed: boom\n9\n" {
		t.Fatalf("canonical Future error identity: %q", got)
	}
}
