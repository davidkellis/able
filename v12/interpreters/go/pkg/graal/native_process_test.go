package graal

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const nativeProcessCore = `extern java fn start(command:String,args:Array String)->!ProcHandle {
 try {return NativeProcess.spawn(command,args,null,null,null,null,null);}
 catch(Exception error){throw host_error(ProcessState.encodeFailure(error));}
}
extern java fn state(handle:ProcHandle)->!Array i32 {
 try {return NativeProcess.handle(handle).waitStatus();}
 catch(Exception error){throw host_error(ProcessState.encodeFailure(error));}
}
extern java fn signal_child(handle:ProcHandle,name:String)->!void {
 try {NativeProcess.handle(handle).signal(name);}
 catch(Exception error){throw host_error(ProcessState.encodeFailure(error));}
}
extern java fn input(handle:ProcHandle)->IoHandle {return NativeProcess.handle(handle).stdin;}
extern java fn output(handle:ProcHandle)->IoHandle {return NativeProcess.handle(handle).stdout;}
extern java fn read(handle:IoHandle,n:i32)->!(?Array u8) {return ProcessIO.read(handle,n);}
extern java fn write(handle:IoHandle,data:Array u8)->!i32 {return ProcessIO.write(handle,data);}
extern java fn close(handle:IoHandle)->!void {ProcessIO.close(handle);}
fn launch(command:String,args:Array String)->ProcHandle {start(command,args) or {error=>raise error}}
fn status(handle:ProcHandle)->Array i32 {state(handle) or {error=>raise error}}
`

func TestNativeProcessKeepsExitCodeDistinctFromSignal(t *testing.T) {
	source := nativeProcessCore + `fn main() {
 normal:=launch("/bin/sh",["-c","exit 143"])
 first:=status(normal);print((first[0] or {err=>raise err}));print((first[1] or {err=>raise err}));first[0]=7;print(status(normal)[0])
 child:=launch("/bin/sleep",["10"]);signal_child(child,"TERM") or {error=>raise error}
 killed:=status(child);print((killed[0] or {err=>raise err}));print((killed[1] or {err=>raise err}))
 signal_child(child,"KILL") match {case _:Error=>print("finished"),case _=>print("wrong")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_process_status.able", source)); got != "143\n0\n143\n-1\n15\nfinished\n" {
		t.Fatalf("native status: %q", got)
	}
}

func TestNativeProcessPipeReadSuspendsSingleWorker(t *testing.T) {
	source := nativeProcessCore + `fn first_byte(handle:IoHandle)->i64 {
 read(handle,16) match {case data:Array u8=>(data[0] or {err=>raise err}) as i64,case _=>-1_i64}
}
fn main() {
 child:=launch("/bin/sh",["-c","read line; printf answer"])
 waiting:=spawn {first_byte(output(child))}
 sending:=spawn {write(input(child),[120_u8,10_u8]);close(input(child));7}
 print(waiting.value());print(sending.value());print(status(child)[0])
}`
	jar := compileJar(t, "native_process_pipe.able", source)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-Djdk.virtualThreadScheduler.parallelism=1", "-Djdk.virtualThreadScheduler.maxPoolSize=1", "-jar", jar).CombinedOutput()
	if err != nil || string(output) != "97\n7\n0\n" {
		t.Fatalf("native pipe fairness: %v: %s", err, output)
	}
}

// A kept process and what it has started end with the program.
func TestNativeProcessKeptEndsWithProgram(t *testing.T) {
	source := `extern java fn start()->String {
 var child=NativeProcess.spawn("/bin/sh",new String[]{"-c","sleep 60 & echo $$ $!; exec sleep 60"},null,null,null,null,null);
 child.keep(1_000_000_000L);
 return new java.io.BufferedReader(new java.io.InputStreamReader((java.io.InputStream)child.stdout)).readLine();
}
fn main() -> i32 {print(start());4}`
	output, err := exec.Command(graalJava(t), "-jar", compileJar(t, "native_process_kept.able", source)).Output()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 4 {
		t.Fatalf("exit: %v: %s", err, output)
	}
	ids := strings.Fields(string(output))
	if len(ids) != 2 {
		t.Fatalf("two ids: %q", output)
	}
	for _, id := range ids {
		if state, err := os.ReadFile("/proc/" + id + "/stat"); err == nil && !strings.Contains(string(state), ") Z ") {
			t.Errorf("process %s is left: %s", id, state)
		}
	}
}
