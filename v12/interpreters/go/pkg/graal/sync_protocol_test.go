package graal

import "testing"

func TestUnbufferedTryOperationsAndCloseWakeWaiters(t *testing.T) {
	source := `fn main() {
  ch:=Channel.new(0)
  if false {ch.send("type")}
  receiver:=spawn {ch.receive() or {"missing"}}
  future_flush()
  print(ch.try_send("first"))
  print(receiver.value())
  sender:=spawn {ch.send("second"); 8_i64}
  future_flush()
  print(ch.try_receive() or {"missing"})
  print(sender.value())
  blocked:=spawn {ch.receive() or {"closed"}}
  future_flush()
  ch.close()
  print(blocked.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "channel_rendezvous.able", source)); got != "true\nfirst\nsecond\n8\nclosed\n" {
		t.Fatalf("rendezvous and close: %q", got)
	}
}

func TestSynchronizationErrorsAreCanonicalAbleValues(t *testing.T) {
	source := `fn main() {
  ch:=Channel.new(1)
  ch.send("queued")
  sender:=spawn {ch.send("blocked"); 1_i64}
  future_flush()
  ch.close()
  print(sender.value() match {case err:ChannelSendOnClosed=>5_i64,case n:i64=>n,case _:Error=>0_i64})
  print(ch.receive() or {"missing"})
  print(ch.receive() or {"drained"})
  print(ch.try_send("x") rescue {case err:ChannelSendOnClosed=>false})
  ch.close() rescue {case err:ChannelClosed=>print(err.message())}
  mu:=Mutex.new()
  mu.unlock() rescue {case err:MutexUnlocked=>print(err.message())}
  mu.lock()
  task:=spawn {mu.unlock(); 7_i64}
  print(task.value())
  mu.lock(); mu.unlock()
}`
	want := "5\nqueued\ndrained\nfalse\nclose of closed channel\nunlock of unlocked mutex\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "sync_errors.able", source)); got != want {
		t.Fatalf("synchronization errors %q, want %q", got, want)
	}
}

func TestChannelPayloadCanBeNil(t *testing.T) {
	source := `fn main() {
  ch:=Channel.new(1)
  ch.send(nil)
  print(ch.receive())
  ch.close()
  print(ch.receive())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "channel_nil_payload.able", source)); got != "nil\nnil\n" {
		t.Fatalf("nil payload: %q", got)
	}
}
