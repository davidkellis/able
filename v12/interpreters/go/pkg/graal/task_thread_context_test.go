package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTaskThreadContextAcrossScheduledAndBorrowedRuns(t *testing.T) {
	jar := compileJar(t, "task_context.able", `fn main(){task:=spawn {7_i64};print(task.value()!)}`)
	root := t.TempDir()
	source := `import able.prog.Futures;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
public final class TaskContext {
 public static void main(String[] args) throws Throwable {
  AtomicReference<FutureTask<Integer>> parent = new AtomicReference<>();
  AtomicReference<Throwable> failure = new AtomicReference<>();
  CountDownLatch ready = new CountDownLatch(1), finished = new CountDownLatch(1);
  AtomicInteger bodies = new AtomicInteger(), borrowed = new AtomicInteger(), wakes = new AtomicInteger();
  FutureTask<Integer> task = Futures.start(()->{
   try {
    ready.await();parent.get().cancel(false);
    if(Futures.cancelled()!=1)throw new AssertionError("parent cancellation");
    for(int i=0;i<64;i++) {
     Thread caller=Thread.currentThread();
     FutureTask<Integer> child=Futures.start(()->{
      bodies.incrementAndGet();if(Thread.currentThread()==caller)borrowed.incrementAndGet();
      if(Futures.cancelled()!=0)throw new AssertionError("child inherited cancellation");
      return 7;
     }, Void.class, 0);
     Futures.register(child,wakes::incrementAndGet);
     child.run();child.run();
     if(!Futures.value(child).equals(7))throw new AssertionError("child result");
     if(Futures.cancelled()!=1)throw new AssertionError("borrowed context lost");
    }
    FutureTask<Integer> scheduled=Futures.start(()->{
     if(Futures.cancelled()!=0)throw new AssertionError("scheduled child context");
     return 17;
    }, Void.class, 0);
    if(!Futures.value(scheduled).equals(17))throw new AssertionError("scheduled result");
    FutureTask<Integer> bounded=Futures.startBounded(()->Futures.cancelled(), Void.class, 0);
    if(!Futures.value(bounded).equals(0))throw new AssertionError("bounded context");
    if(Futures.cancelled()!=1)throw new AssertionError("parent context lost");
   } catch(Throwable error) {failure.set(error);}
   finally {finished.countDown();}
   return 0;
  }, Void.class, 0);
  parent.set(task);ready.countDown();
  if(!finished.await(10,TimeUnit.SECONDS))throw new AssertionError("task progress");
  if(failure.get()!=null)throw failure.get();
  Futures.flush();
  if(bodies.get()!=64||borrowed.get()==0||wakes.get()!=64)throw new AssertionError("execution/waker counts");
  if(!task.isCancelled())throw new AssertionError("cancelled future changed state");
  if(Futures.cancelled()!=-1)throw new AssertionError("entry acquired task context");
  System.out.println("ok");
 }
}`
	path := filepath.Join(root, "TaskContext.java")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, path)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile runtime context control: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-XX:ActiveProcessorCount=1", "-cp", jar+string(os.PathListSeparator)+root, "TaskContext")
	if out, err := run.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("task context control: %v\n%s", err, out)
	}
}
