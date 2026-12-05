package graal

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func testFIFO(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("native POSIX FIFO capability is Linux-specific")
	}
	path := filepath.Join(t.TempDir(), "pipe")
	if output, err := exec.Command("mkfifo", "-m", "600", path).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v: %s", err, output)
	}
	return path
}

func runSingleCarrier(t *testing.T, name, source, expected string) {
	t.Helper()
	jar := compileJar(t, name+".able", source)
	runSingleCarrierJar(t, name, jar, expected)
}

func runSingleCarrierJar(t *testing.T, name, jar, expected string) {
	t.Helper()
	env := testCompilerEnvironment(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, graalJava(t), "-Djdk.virtualThreadScheduler.parallelism=1",
		"-Djdk.virtualThreadScheduler.maxPoolSize=1", "-XX:ActiveProcessorCount=1", "-Xms64m", "-Xmx256m", "-jar", jar)
	command.Env = env
	if output, err := command.CombinedOutput(); err != nil || string(output) != expected {
		t.Fatalf("single-carrier %s: %v (context %v)\n%s", name, err, ctx.Err(), output)
	}
}

func TestNativeFilesystemBlockingSuspendsOnlyItsVirtualTask(t *testing.T) {
	for _, operation := range []struct{ name, reader, writer, setup, expected string }{
		{"open", `try(var file=FileSystem.open(path,true,false,false,false,false,0600)){return 7L;}`,
			`try(var file=FileSystem.open(path,false,true,false,false,false,0600)){return 9L;}`, "", "7\n9\n"},
		{"read", `return Gate.input.read(Gate.buffer)>0 ? (long)(Gate.buffer.get(0)&255) : -1L;`,
			`Gate.output.write(java.nio.ByteBuffer.wrap(new byte[]{65}));return 9L;`,
			`Gate.input=FileSystem.open(path,true,true,false,false,false,0600);Gate.output=FileSystem.open(path,true,true,false,false,false,0600);Gate.input.read(java.nio.ByteBuffer.allocate(0));`, "65\n9\n"},
		{"bytes", `return FileSystem.readBytes(path).length;`, fifoTextWriter, "", "6\n9\n"},
		{"text", `return FileSystem.readText(path).length();`, fifoTextWriter, "", "6\n9\n"},
		{"lines", `return FileSystem.readLines(path).length;`, fifoTextWriter, "", "1\n9\n"},
		{"prefix", `return FileSystem.readPrefix(path,1).length();`, fifoTextWriter, "", "6\n9\n"},
	} {
		t.Run(operation.name, func(t *testing.T) {
			path := testFIFO(t)
			// Setup and both workers must refer to exactly the same capability.
			source := fmt.Sprintf(`prelude java {import java.util.concurrent.*;
final class Gate {
 static final CountDownLatch entered=new CountDownLatch(1);
 static FileHandle input,output;
 static final java.nio.ByteBuffer buffer=java.nio.ByteBuffer.allocate(1);
}}
extern java fn setup(path:String)->void {%s}
extern java fn reader(path:String)->i64 {
 Thread caller=Thread.currentThread();if(!caller.isVirtual())throw new AssertionError("reader is not virtual");
 Gate.entered.countDown();try {%s} finally {
  if(Thread.currentThread()!=caller)throw new AssertionError("extern caller changed");
 }
}
extern java fn writer(path:String)->i64 {%s}
extern java fn entered()->void {Gate.entered.await();}
extern java fn cleanup()->void {if(Gate.input!=null)Gate.input.close();if(Gate.output!=null)Gate.output.close();}
fn main(){setup(%q);r:=spawn reader(%q);entered();w:=spawn writer(%q);print(r.value());print(w.value());cleanup()}
`, operation.setup, operation.reader, operation.writer, path, path, path)
			runSingleCarrier(t, "fifo_"+operation.name, source, operation.expected)
		})
	}
}

const fifoTextWriter = `try(var file=FileSystem.open(path,false,true,false,false,false,0600)){
 file.write(java.nio.ByteBuffer.wrap("ready\n".getBytes(java.nio.charset.StandardCharsets.UTF_8)));return 9L;
}`

func TestThousandsOfFutureTasksParkOnOneVirtualCarrier(t *testing.T) {
	source := `prelude java {import java.util.concurrent.*;import java.util.concurrent.atomic.*;
final class Gate {
 static final CountDownLatch entered=new CountDownLatch(4096),release=new CountDownLatch(1);
 static final AtomicInteger nativeThreads=new AtomicInteger();
}}
extern java fn park()->i64 {
 if(!Thread.currentThread().isVirtual())Gate.nativeThreads.incrementAndGet();
 Gate.entered.countDown();Gate.release.await();return 1L;
}
extern java fn ready()->void {Gate.entered.await();}
extern java fn release()->void {Gate.release.countDown();}
extern java fn threads()->i64 {return java.lang.management.ManagementFactory.getThreadMXBean().getThreadCount();}
extern java fn all_virtual()->bool {return Gate.nativeThreads.get()==0;}
fn main(){
 before:=threads();tasks:Array (Future i64):=[]
 index:=0_i64;while index < 4096_i64 {tasks.push(spawn park());index+=1_i64}
 ready();print(all_virtual());print(threads()-before < 64_i64);release()
 sum:=0_i64;for task in tasks {sum+=(task.value() or {err=>raise err})};print(sum)
}`
	runSingleCarrier(t, "parked_fibers", source, "true\ntrue\n4096\n")
}

func TestCancelledNativeOpenStillClosesItsAcquiredDescriptor(t *testing.T) {
	path := testFIFO(t)
	source := fmt.Sprintf(`prelude java {import java.util.concurrent.*;
final class Gate {
 static final CountDownLatch entered=new CountDownLatch(1),closed=new CountDownLatch(1);
 static volatile boolean interrupted;
 static volatile FileHandle acquired;
}}
extern java fn reader(path:String)->i64 {
 Gate.entered.countDown();
 try(var file=FileSystem.open(path,true,false,false,false,false,0600)){Gate.acquired=file;return 7L;}
 finally {Gate.interrupted=Thread.currentThread().isInterrupted();Gate.closed.countDown();}
}
extern java fn writer(path:String)->i64 {try(var file=FileSystem.open(path,false,true,false,false,false,0600)){return 9L;}}
extern java fn entered()->void {Gate.entered.await();}
extern java fn closed()->bool {Gate.closed.await();return Gate.interrupted && !Gate.acquired.isOpen();}
fn main(){
 r:=spawn reader(%q);entered();r.cancel();w:=spawn writer(%q)
 print(r.status() match {case Cancelled {}=>true,case _=>false})
 print(w.value());print(closed());print(r.value() match {case _:Error=>true,case _=>false})
}`, path, path)
	runSingleCarrier(t, "cancel_native_open", source, "true\n9\ntrue\ntrue\n")
}

func TestVirtualFilesystemErrorsPreserveNativeKindAndCaller(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")
	source := fmt.Sprintf(`extern java fn check(path:String)->bool {
 Thread caller=Thread.currentThread();
 if(!caller.isVirtual())throw new AssertionError("caller is not virtual");
 try(var file=FileSystem.open(path,true,false,false,false,false,0600)){return false;}
 catch(NativeOS.Failure error){return error.kind.equals("NotFound") && caller==Thread.currentThread();}
}
fn main(){task:=spawn check(%q);print(task.value())}`, path)
	runSingleCarrier(t, "virtual_io_error", source, "true\n")
}

func TestBlockingIOWorkersPreserveCallerAndDoNotInheritItsContext(t *testing.T) {
	source := `extern java fn check()->bool {
 Thread caller=Thread.currentThread();ClassLoader previous=caller.getContextClassLoader();
 ClassLoader marker=new ClassLoader(previous){};
 InheritableThreadLocal<String> local=new InheritableThreadLocal<>();local.set("caller");
 caller.setContextClassLoader(marker);
 try {
  boolean isolated=BlockingIO.call(()->Thread.currentThread()!=caller && !Thread.currentThread().isVirtual()
   && local.get()==null && Thread.currentThread().getContextClassLoader()==BlockingIO.class.getClassLoader());
  java.io.IOException original=new java.io.IOException("identity");boolean preserved=false;
  try {BlockingIO.call(()->{throw original;});}catch(java.io.IOException error){preserved=error==original;}
  return isolated && preserved && caller.isVirtual() && Thread.currentThread()==caller
   && local.get().equals("caller") && caller.getContextClassLoader()==marker;
 } finally {caller.setContextClassLoader(previous);local.remove();}
}
fn main(){task:=spawn check();print(task.value())}`
	runSingleCarrier(t, "io_worker_context", source, "true\n")
}
