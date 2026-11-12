package graal

import "testing"

func TestFutureExplicitValueErrorsAndMemoization(t *testing.T) {
	source := `fn fail()->i64 {raise "boom"}
fn main() {
  task:=spawn fail()
  first:=task.value()
  print(first match {case n:i64=>"wrong",case e:Error=>e.message()})
  print(first.message())
  print(do {task.value()!; "wrong"} rescue {case err=>err.message()})
  print(task.value() or {err=>print(err.message()); 9_i64})
  print(task.status() match {case Failed {error}=>error.message(),case _=>"wrong"})
  gate:=Channel.new(0)
  blocked:=spawn {gate.send("blocked"); 1_i64}
  blocked.cancel()
  print(blocked.value() match {case e:Error=>e.message(),case _=>"wrong"})
  good:=spawn {"ok"}
  print("prefix:"+(good.value() or {"wrong"}))
  print("again:"+good.value()!)
}`
	want := "Future failed: boom\nFuture failed: boom\nFuture failed: boom\nFuture failed: boom\n9\nboom\nFuture cancelled\nprefix:ok\nagain:ok\n"
	if got := runJar(t, graalJava(t), compileJar(t, "future_explicit_errors.able", source)); got != want {
		t.Fatalf("explicit Future result %q, want %q", got, want)
	}
}

func TestFutureReturningResultIsNotWrappedAgain(t *testing.T) {
	source := `struct Broken {text:String}
impl Error for Broken {fn message(self:Self)->String {self.text} fn cause(self:Self)->?Error {nil}}
fn result(good:bool)->!String {if good {"ready"} else {Broken {text:"returned"}}}
fn main() {
  good:=spawn result(true)
  bad:=spawn result(false)
  print(good.value() or {"wrong"})
  print(bad.value() or {err=>print(err.message()); "fallback"})
  print(bad.status() match {case Resolved {}=>"resolved",case _=>"wrong"})
  print(bad or {err=>print(err.message()); "implicit"})
}`
	want := "ready\nreturned\nfallback\nresolved\nreturned\nimplicit\n"
	if got := runJar(t, graalJava(t), compileJar(t, "future_result_payload.able", source)); got != want {
		t.Fatalf("flattened Future result %q, want %q", got, want)
	}
}
