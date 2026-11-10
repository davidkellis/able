package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKernelImportsPreserveNativeMemberContracts(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"bound", `import able.kernel.{Channel}
fn send(channel:Channel i32)->void{}
fn main(){channel:Channel i32:=Channel.new(1);held:(i32)->void:=channel.send;held(9);print(channel.receive() or{err=>raise err})}`, "9\n"},
		{"spawn", `import able.kernel.{Channel}
fn send(channel:Channel i32)->void{}
fn main()->void{channel:Channel i32:=Channel.new(0);task:=spawn channel.send(7);print(channel.receive() or{err=>raise err});task.value() or{err=>raise err}}`, "7\n"},
		{"safe", `import able.kernel.{Channel}
fn send(channel:Channel i32)->void{}
fn argument()->i32{print("wrong");1}
fn main(){base:Channel i32:=Channel.new(1);channel:?Channel i32:=base;channel?.send(5);absent:?Channel i32:=nil;absent?.send(argument());print((channel or{raise "missing"}).receive() or{err=>raise err})}`, "5\n"},

		{"alias", `import able.kernel.{Channel::Queue}
fn send(queue:Queue i32)->void{queue.send(9)}
fn main(){queue:Queue i32:=Queue.new(1);send(queue);print(queue.receive() or{err=>raise err})}`, "9\n"},
		{"channel", `import able.kernel.{Channel}
fn send(channel:Channel i32)->void{channel.send(1)}
fn main(){channel:Channel i32:=Channel.new(1);send(channel);print(channel.receive() or{err=>raise err})}`, "1\n"},
		{"receive", `import able.kernel.{Channel}
fn receive(channel:Channel i32,ignored:i32)->?i32{nil}
fn main(){channel:Channel i32:=Channel.new(1);channel.send(3);print(channel.receive() or{err=>raise err})}`, "3\n"},
		{"array", `import able.kernel.{Array}
fn push(values:Array i32)->void{values.push(7)}
fn main(){values:Array i32:=[];push(values);print(values.size())}`, "1\n"},
		{"mutex", `import able.kernel.{Mutex}
fn lock(mutex:Mutex,ignored:i32)->void{}
fn main(){mutex:=Mutex.new();mutex.lock();mutex.unlock();print("ok")}`, "ok\n"},
		{"viable", `fn push(values:Array i32,value:i32)->void{print("custom")}
fn main(){values:Array i32:=[];values.push(7);print(values.size())}`, "custom\n0\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), hashKernelJar(t, tc.source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestKernelImportsRejectInvalidMemberCalls(t *testing.T) {
	for _, source := range []string{
		`fn push(values:Array i32)->void{};fn main(){values:Array i32:=[];values.push("bad")}`,
		`fn send(channel:Channel i32)->void{};fn main(){channel:Channel i32:=Channel.new(1);channel.send(1,2)}`,
		`fn send(channel:Channel i32)->void{};fn main(){channel:Channel i32:=Channel.new(1);channel.send<String>(1)}`,
		`struct Box;fn missing(value:Box,other:i32)->void{};fn main(){box:=Box;box.missing(1,2)}`,
		`struct Box;methods Box{fn name(self:Self)->i32{1}};fn name(value:Box)->i32{2};fn main(){box:=Box;print(box.name())}`,
	} {
		entry := filepath.Join(t.TempDir(), "main.able")
		if err := os.WriteFile(entry, []byte("import able.kernel.{Array,Channel}\n"+source), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := compileFile(entry); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid call %s: %v", source, err)
		}
	}
}

func TestKernelImportsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/09_04_kernel_import_contracts/main.able", "7\n9\nok\n")
}
