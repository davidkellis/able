package graal

import "testing"

func TestRescueAwaitTemporariesPreservePrefixesAndBothPaths(t *testing.T) {
	source := `import able.kernel.{__able_channel_await_try_send}
fn choose(fail:bool)->i64 {
 channel:=__able_channel_new(1)
 if fail {__able_channel_close(channel)}
 10_i64+(do {await([__able_channel_await_try_send(channel,2_i64,fn()->i64 {7_i64})])}
  rescue {case _:ChannelSendOnClosed=>9_i64})
}
fn nested()->String {
 do {choose(true);raise "again";"wrong"} rescue {case _=>"nested"}
}
fn main() {
 first:=spawn {choose(false)};print(first.value())
 second:=spawn {choose(true)};print(second.value())
 third:=spawn {do {nested()} ensure {print("cleanup")}};print(third.value())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "17\n19\ncleanup\nnested\n" {
		t.Fatalf("rescue temporaries: %q", got)
	}
}

func TestEnsureAwaitTemporariesPreserveCleanupAndReturn(t *testing.T) {
	source := `import able.kernel.{__able_channel_await_try_send}
fn choose(fail:bool)->i64 {
 channel:=__able_channel_new(1)
 if fail {__able_channel_close(channel)}
 do {10_i64+(do {await([__able_channel_await_try_send(channel,2_i64,fn()->i64 {7_i64})])} ensure {print("cleanup")})}
 rescue {case _:ChannelSendOnClosed=>29_i64}
}
fn early()->i64 {
 channel:=__able_channel_new(1)
 do {await([__able_channel_await_try_send(channel,2_i64,fn()->i64 {7_i64})]);return 31_i64} ensure {print("return cleanup")}
}
fn main() {
 first:=spawn {choose(false)};print(first.value())
 second:=spawn {choose(true)};print(second.value())
 third:=spawn {early()};print(third.value())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "cleanup\n17\ncleanup\n29\nreturn cleanup\n31\n" {
		t.Fatalf("ensure temporaries: %q", got)
	}
}
