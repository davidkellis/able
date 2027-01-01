package graal

import "testing"

func TestRawSyncAwaitValuesAndRendezvous(t *testing.T) {
	source := `import able.kernel.{__able_channel_await_try_recv,__able_channel_await_try_send,__able_mutex_await_lock}
fn main() {
 a:=__able_channel_new(2);b:=__able_channel_new(2)
 __able_channel_send(a,"A");__able_channel_send(b,"B")
 task:=spawn {
  trace:=""
  trace=trace+await([__able_channel_await_try_recv(a,fn(v){v}),__able_channel_await_try_recv(b,fn(v){v})])
  trace=trace+await([__able_channel_await_try_recv(a,fn(v){v}),__able_channel_await_try_recv(b,fn(v){v})])
  trace
 }
 print(task.value())
 __able_channel_send(a,7_i8)
 print(await([__able_channel_await_try_recv(a,fn(value:?i16)->i16 {value match {case n:i16=>n+1_i16,case _=>0_i16}})]))
 __able_channel_close(a)
 print(await([__able_channel_await_try_recv(a,fn(value){value==nil})]))
 rendezvous:=__able_channel_new(0)
 sender:=spawn {await([__able_channel_await_try_send(rendezvous,42_i32,fn()->String {"sent"})])}
 receiver:=spawn {await([__able_channel_await_try_recv(rendezvous,fn(value){value})])}
 print(sender.value());print(receiver.value())
 m:=__able_mutex_new();__able_mutex_lock(m)
 waiter:=spawn {await([__able_mutex_await_lock(m,fn()->String {"locked"})])}
 release:=spawn {__able_mutex_unlock(m)}
 release.value()!;print(waiter.value());__able_mutex_unlock(m)
}`
	want := "AB\n8\ntrue\nsent\n42\nlocked\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("raw await: %q", got)
	}
}

func TestRawSyncNilCancellationAndNoPairing(t *testing.T) {
	source := `import able.kernel.{__able_channel_await_try_recv}
fn label(value)->String {value match {case Cancelled {}=>"cancelled",case _=>"wrong"}}
fn main() {
 sent:=spawn {__able_channel_send(0,3)}
 received:=spawn {__able_channel_receive(0)}
 hits:=0
 awaited:=spawn {await([__able_channel_await_try_recv(0,fn(value){hits+=1;value})])}
 future_flush()
 sent.cancel();received.cancel();awaited.cancel();future_flush()
 print(label(sent.status()));print(label(received.status()));print(label(awaited.status()));print(hits)
 print(__able_channel_try_send(0,3));print(__able_channel_try_receive(0)==nil)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "cancelled\ncancelled\ncancelled\n0\nfalse\ntrue\n" {
		t.Fatalf("nil: %q", got)
	}
}

func TestRawSyncDynamicRegistryAndErrorIdentity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 h:=__able_channel_new(1)
 pkg:=dyn.def_package("sync.raw")!
 pkg.def("fn read(h:i64)->String {__able_channel_receive(h) match {case value:String=>value,case _=>\"wrong\"}}\nfn fail()->i64 {__able_channel_close(0);0_i64}")!
 dynimport sync.raw.{read,fail}
 __able_channel_send(h,"shared");print(read(h))
 do {fail()} rescue {case error=>{error.value match {case _:ChannelNil=>print("nil"),case _=>print("wrong")};0_i64}}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_dynamic.able", source)); got != "shared\nnil\n" {
		t.Fatalf("dynamic: %q", got)
	}
}

func TestRawSyncCheckedContextProjection(t *testing.T) {
	source := `fn main() {
 h:=__able_channel_new(3)
 __able_channel_send(h,7_i8)
 wide:?i16:=__able_channel_receive(h);print(wide)
 __able_channel_send(h,"abc")
 text:String:=__able_channel_receive(h);print(text)
 __able_channel_send(h,42_i32)
 do {print("text"+__able_channel_receive(h))} rescue {case _=>print("rejected")}
 __able_channel_close(h)
 missing:?i16:=__able_channel_receive(h);print(missing==nil)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_projection.able", source)); got != "7\nabc\nrejected\ntrue\n" {
		t.Fatalf("projection: %q", got)
	}
}

func TestRawSyncCheckedWidthsAndOutcomes(t *testing.T) {
	source := `fn main() {
 h:=__able_channel_new(1)
 __able_channel_send(h,7_i64)
 do {small:i8:=__able_channel_receive(h);print(small)} rescue {case _=>print("width checked")}
 __able_channel_send(h,'A')
 __able_channel_receive(h) match {case _:i64=>print("wrong"),case value:char=>print(value),case _=>print("missing")}
 __able_channel_send(h,DivisionByZeroError {})
 result:!i64:=__able_channel_receive(h)
 result match {case _:Error=>print("error"),case _=>print("wrong")}
 __able_channel_send(h,9_i64)
 success:!i64:=__able_channel_receive(h);print(success)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_checked_widths.able", source)); got != "width checked\nA\nerror\n9\n" {
		t.Fatalf("widths/outcomes: %q", got)
	}
}
