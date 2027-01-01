package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAwaitProtocolRuntime(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "await_protocol_runtime.able", "fn main() {}")
	dir := t.TempDir()
	source := filepath.Join(dir, "AwaitProtocolCheck.java")
	if err := os.WriteFile(source, []byte(awaitProtocolCheckJava), 0o600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, source).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "AwaitProtocolCheck").CombinedOutput()
	if err != nil || string(output) != "await(protocol) checks passed\n" {
		t.Fatalf("protocol: %v\n%s", err, output)
	}
}

const awaitProtocolCheckJava = `
import able.prog.AwaitProtocol;
import able.prog.Futures;
import able.prog.KernelFailure;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;

public final class AwaitProtocolCheck {
  static class Arm implements AwaitProtocol.Arm {
    volatile boolean ready;
    boolean fallback;
    int value;
    final AtomicInteger commits=new AtomicInteger(), registrations=new AtomicInteger(), cancellations=new AtomicInteger();
    final CountDownLatch registered=new CountDownLatch(1);
    volatile Runnable wake;
    Arm(boolean ready, boolean fallback, int value) {this.ready=ready;this.fallback=fallback;this.value=value;}
    public boolean isReady() {return ready;}
    public boolean isDefault() {return fallback;}
    public Runnable register(Runnable waker) {
      wake=waker;registrations.incrementAndGet();registered.countDown();
      return ()->cancellations.incrementAndGet();
    }
    public Object commit() {commits.incrementAndGet();return value;}
  }
  static Object choose(AwaitProtocol.Arm... arms) {
    try {return AwaitProtocol.choose(arms);}
    catch (RuntimeException|Error error) {throw error;}
    catch (Throwable error) {throw new AssertionError(error);}
  }
  static void check(boolean condition, String message) {
    if (!condition) throw new AssertionError(message);
  }
  static void waitFor(CountDownLatch latch) throws Exception {
    check(latch.await(3,TimeUnit.SECONDS),"wait timed out");
  }
  public static void main(String[] args) throws Exception {
    Arm a=new Arm(true,false,1), b=new Arm(true,false,2), fallback=new Arm(true,true,1000);
    int sum=0;
    for (int i=0;i<20;i++) sum+=(int)choose(a,b,fallback);
    check(sum==30 && a.commits.get()==10 && b.commits.get()==10,"ready arms starved");
    check(fallback.commits.get()==0 && a.registrations.get()==0,"ready path registered or selected default");
    a.ready=b.ready=false;
    check((int)choose(a,b,fallback)==1000 && a.registrations.get()==0,"default path blocked");
    try {choose(fallback,fallback);throw new AssertionError("duplicate default accepted");}
    catch (KernelFailure expected) {check(expected.getMessage().contains("at most one"),"default diagnostic");}

    Arm pending=new Arm(false,false,7), loser=new Arm(false,false,9);
    AwaitProtocol.Arm[] inputs={pending,loser};
    FutureTask<Object> waited=new FutureTask<>(()->choose(inputs));
    Thread.startVirtualThread(waited);
    waitFor(loser.registered);
    inputs[0]=new Arm(true,false,999); // The iterable was already collected.
    pending.ready=true;pending.wake.run();
    check(waited.get(3,TimeUnit.SECONDS).equals(7),"iterable snapshot or wake lost");
    check(pending.commits.get()==1 && loser.commits.get()==0,"operation committed twice");
    check(pending.registrations.get()==pending.cancellations.get() && loser.registrations.get()==loser.cancellations.get(),"wake registrations leaked");

    Arm stolen=new Arm(false,false,11) {
      public Runnable register(Runnable waker) {
        Runnable cancel=super.register(waker);
        if (registrations.get()==1) waker.run();
        else ready=true; // Transition before park without another wake.
        return cancel;
      }
    };
    check((int)choose(stolen)==11 && stolen.registrations.get()==2 && stolen.cancellations.get()==2,"stale registration or pre-park transition");

    CountDownLatch retired=new CountDownLatch(1);
    Arm blocked=new Arm(false,false,0) {
      public Runnable register(Runnable waker) {
        Runnable cancel=super.register(waker);
        return ()->{cancel.run();retired.countDown();};
      }
    };
    FutureTask<Object> task=Futures.start(()->choose(blocked), Void.class, 0);
    waitFor(blocked.registered);task.cancel(true);waitFor(retired);
    check(blocked.commits.get()==0 && blocked.cancellations.get()==1,"cancelled operation committed or leaked");

    RuntimeException original=new RuntimeException("registration failed");
    Arm earlier=new Arm(false,false,0) {
      public Runnable register(Runnable waker) {super.register(waker);return ()->{cancellations.incrementAndGet();throw new RuntimeException("cleanup failed");};}
    };
    Arm failing=new Arm(false,false,0) {public Runnable register(Runnable waker) {throw original;}};
    try {choose(earlier,failing);throw new AssertionError("registration failure disappeared");}
    catch (RuntimeException error) {check(error==original && earlier.cancellations.get()==1,"cleanup hid original failure");}
    System.out.println("await(protocol) checks passed");
  }
}
`
