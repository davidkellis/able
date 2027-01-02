package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestFutureHelpers(t *testing.T) {
	source := `fn work()->i64 {future_yield(); if future_cancelled() {1_i64} else {7_i64}}
fn main() {
  future_flush()
  print(future_pending_tasks())
  task:=spawn work()
  future_flush()
  print(task.value()); print(task.value())
  print(future_cancelled())
  future_yield()
}`
	want := "0\n7\n7\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "future_helpers.able", source)); got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}

func TestFutureHelpersRespectBindings(t *testing.T) {
	source := `fn future_pending_tasks()->i64 {77}
fn main() {future_flush:()->i64:=fn()->i64 {88}; print(future_pending_tasks()); print(future_flush())}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_helper_bindings.able", source)); got != "77\n88\n" {
		t.Fatalf("output %q", got)
	}
}

func TestFutureCancelAndFlush(t *testing.T) {
	source := `fn work()->i64 {
  while !future_cancelled() {future_yield()}
  9
}


fn main() {
  task:=spawn work()
  task.cancel(); task.cancel()
  future_flush()
  print(future_pending_tasks())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_cancel.able", source)); got != "0\n" {
		t.Fatalf("cancel and flush: %q", got)
	}
}

func TestFutureMemoizedFailureAndCancellation(t *testing.T) {
	source := `struct Broken {}
impl Error for Broken {fn message(self:Self)->String {"broken"} fn cause(self:Self)->?Error {nil}}
fn fail()->i64 {raise Broken {}}
fn work()->i64 {while !future_cancelled() {future_yield()}; 1}
fn main() {
  failed:=spawn fail()
  print(failed.value()!! rescue {case err:Broken=>11_i64})
  print(failed.value()!! rescue {case err:Broken=>12_i64})
  cancelled:=spawn work()
  cancelled.cancel()
  print(cancelled.value()!! rescue {case err:FutureError=>13_i64})
  future_flush()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_error_values.able", source)); got != "11\n12\n13\n" {
		t.Fatalf("future failures: %q", got)
	}
}

func TestDynamicFutureContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn invoke(n:i64)->i64 {dynimport task.context.{inside}; inside(n)}
fn main() {
  pkg:=dyn.def_package("task.context")!
  pkg.def("fn inside(n:i64)->i64 {future_yield(); if future_cancelled() {0_i64} else {n+1}}")!
  task:=spawn invoke(5)
  print(task.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_future_context.able", source)); got != "6\n" {
		t.Fatalf("dynamic task context: %q", got)
	}
}

func TestFutureRuntimeScheduling(t *testing.T) {
	jar := compileJar(t, "future_runtime.able", "fn slow() -> i64 { future_yield(); 1 }\nfn main() { spawn slow() }")
	dir := t.TempDir()
	file := filepath.Join(dir, "FutureRuntimeCheck.java")
	if err := os.WriteFile(file, []byte(futureRuntimeCheckJava), 0o644); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, file).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "FutureRuntimeCheck").CombinedOutput()
	if err != nil || string(output) != "future runtime checks passed\n" {
		t.Fatalf("scheduler: %v\n%s", err, output)
	}
}

const futureRuntimeCheckJava = `
import able.prog.Futures;
import java.lang.invoke.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;
public class FutureRuntimeCheck {
  static void await(CountDownLatch latch) throws Exception {
    if (!latch.await(3,TimeUnit.SECONDS)) throw new AssertionError("task made no progress");
  }
  public static void main(String[] args) throws Throwable {
    if (Futures.cancelled()!=-1) throw new AssertionError("outside task context");
    MethodHandle poll=Futures.bootstrapPoll(MethodHandles.lookup(),"pollingEnabled",MethodType.methodType(boolean.class)).dynamicInvoker();
    for (int i=0;i<100_000;i++) if ((boolean)poll.invokeExact()) throw new AssertionError("polling before spawn");
    CountDownLatch entered=new CountDownLatch(1), release=new CountDownLatch(1);
    FutureTask<Long> blocked=Futures.start(()->{entered.countDown(); release.await(); return 7L;}, Void.class, 0);
    if (!(boolean)poll.invokeExact()) throw new AssertionError("spawn did not invalidate polling assumption");
    MethodHandle latePoll=Futures.bootstrapPoll(MethodHandles.lookup(),"pollingEnabled",MethodType.methodType(boolean.class)).dynamicInvoker();
    if (!(boolean)latePoll.invokeExact()) throw new AssertionError("late-linked polling assumption");
    await(entered);
    Futures.flush();
    if (blocked.isDone()) throw new AssertionError("blocked task unexpectedly finished");
    release.countDown();
    if (blocked.get(3,TimeUnit.SECONDS)!=7 || blocked.get()!=7) throw new AssertionError("memoization");

    CountDownLatch running=new CountDownLatch(1), finished=new CountDownLatch(1);
    AtomicInteger observed=new AtomicInteger();
    FutureTask<Long> cancellable=Futures.start(()->{
      running.countDown();
      while (Futures.cancelled()==0) Futures.yield();
      observed.set(1); finished.countDown(); return 0L;
    }, Void.class, 0);
    await(running); cancellable.cancel(true); await(finished);
    if (observed.get()!=1 || !cancellable.isCancelled()) throw new AssertionError("cancellation");
    Futures.flush();

    FutureTask<Long> runnable=Futures.start(()->{
      long sum=0;
      for (long i=0;i<100_000;i++) {sum+=i; if (i%100==0) Futures.yield();}
      return sum;
    }, Void.class, 0);
    Futures.flush();
    if (!runnable.isDone() || runnable.get()!=4_999_950_000L) throw new AssertionError("runnable drain");
    FutureTask<Long> nested=Futures.start(()->Futures.start(()->41L, Void.class, 0).get()+1, Void.class, 0);
    if (nested.get(3,TimeUnit.SECONDS)!=42) throw new AssertionError("reentrant wait");
    CountDownLatch unawaited=new CountDownLatch(1);
    Futures.startInline(()->{unawaited.countDown();return 0L;}, Void.class, 0);
    await(unawaited);
    RuntimeException original=new RuntimeException("original failure");
    FutureTask<Long> failed=Futures.start(()->{throw original;}, Void.class, 0);
    while (!failed.isDone()) Thread.onSpinWait(); // it fails before anybody asks
    for (int i=0;i<2;i++) {
      try { Futures.value(failed); throw new AssertionError("failure disappeared"); }
      catch (Throwable error) { if (error!=original) throw new AssertionError("memoized failure was replaced",error); }
    }
    if (Futures.cancelled()!=-1) throw new AssertionError("leaked task context");
    System.out.println("future runtime checks passed");
  }
}`
