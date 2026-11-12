package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestChannelWaiterTransitions(t *testing.T) {
	jar := compileJar(t, "channel_waiters.able", "fn main() {}")
	dir := t.TempDir()
	source := filepath.Join(dir, "ChannelWaiterCheck.java")
	if err := os.WriteFile(source, []byte(channelWaiterCheckJava), 0o600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, source)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "able.prog.ChannelWaiterCheck")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "channel waiter checks passed\n" {
		t.Fatalf("channel transitions: %v\n%s", err, output)
	}
}

const channelWaiterCheckJava = `
package able.prog;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.locks.LockSupport;

public final class ChannelWaiterCheck {
  static final java.lang.reflect.Field senders=queue("senders"), receivers=queue("receivers");
  static java.lang.reflect.Field queue(String name) {
    try {
      var field=Chan.class.getDeclaredField(name);field.setAccessible(true);return field;
    } catch (ReflectiveOperationException failure) {throw new AssertionError(failure);}
  }
  static void check(boolean value, String message) {
    if (!value) throw new AssertionError(message);
  }
  static void waiting(Chan channel, int count) throws Exception {
    long end=System.nanoTime()+TimeUnit.SECONDS.toNanos(3);
    while (System.nanoTime()<end) {
      channel.lock.lock();
      try {
        // Ordinary rendezvous waiters may park directly; buffered operations
        // still wait on the condition. Observe registration before delivery.
        int queued=channel.capacity==0
          ? ((Collection<?>)senders.get(channel)).size()+((Collection<?>)receivers.get(channel)).size()
          : channel.lock.getWaitQueueLength(channel.changed);
        if (queued==count) return;
      }
      finally {channel.lock.unlock();}
      LockSupport.parkNanos(100000);
    }
    throw new AssertionError("channel waiters did not settle: "+count);
  }
  static FutureTask<Object> receive(Chan channel) {
    FutureTask<Object> task=new FutureTask<>(channel::receive);
    Thread.startVirtualThread(task);
    return task;
  }
  static void receivers() throws Exception {
    Chan channel=Chan.create(0);
    List<FutureTask<Object>> tasks=new ArrayList<>();
    for (int i=0;i<64;i++) tasks.add(receive(channel));
    waiting(channel,64);
    for (int i=0;i<32;i++) check(channel.trySend(i),"receiver disappeared");
    channel.close();
    int received=0, sum=0;
    for (FutureTask<Object> task:tasks) {
      Object result=task.get(3,TimeUnit.SECONDS);
      if (result!=null) {received++;sum+=(int)((Chan.Received)result).value;}
    }
    check(received==32 && sum==496,"delivery/close lost or duplicated a value");
    waiting(channel,0);
  }
  static void senders(int capacity) throws Exception {
    Chan channel=Chan.create(capacity);
    if (capacity>0) channel.send(-1);
    List<FutureTask<Integer>> tasks=new ArrayList<>();
    for (int i=0;i<32;i++) {
      final int value=i;
      FutureTask<Integer> task=new FutureTask<>(()->{channel.send(value);return value;});
      tasks.add(task);Thread.startVirtualThread(task);
    }
    waiting(channel,32);
    int sum=0;
    for (int i=0;i<32+capacity;i++) sum+=(int)((Chan.Received)channel.receive()).value;
    for (FutureTask<Integer> task:tasks) task.get(3,TimeUnit.SECONDS);
    check(sum==496-capacity,"blocked senders lost or duplicated a value");
    channel.close();waiting(channel,0);
  }
  static void selectSender() throws Exception {
    Chan channel=Chan.create(0);
    Object owner=new Object();CountDownLatch notified=new CountDownLatch(1);
    Runnable retire=channel.registerAwait(owner,true,17,notified::countDown);
    FutureTask<Object> receiver=receive(channel);
    check(notified.await(3,TimeUnit.SECONDS),"new receiver did not notify select sender");
    check(channel.awaitSendReady(owner),"select sender was not ready");
    check(channel.commitAwaitSend(owner,17),"select send failed");retire.run();
    check(((Chan.Received)receiver.get(3,TimeUnit.SECONDS)).value.equals(17),"select payload");
    waiting(channel,0);
  }
  static void cancellation() throws Exception {
    Chan channel=Chan.create(0);
    FutureTask<Object> receiver=new FutureTask<>(channel::receive);
    Thread thread=Thread.startVirtualThread(receiver);waiting(channel,1);thread.interrupt();
    try {receiver.get(3,TimeUnit.SECONDS);throw new AssertionError("interruption disappeared");}
    catch (ExecutionException expected) {check(expected.getCause() instanceof KernelFailure,"wrong interruption");}
    waiting(channel,0);check(!channel.trySend(7),"cancelled receiver remained live");
    FutureTask<Object> next=receive(channel);waiting(channel,1);
    check(channel.trySend(null),"nil rendezvous failed");
    Object result=next.get(3,TimeUnit.SECONDS);
    check(result instanceof Chan.Received && ((Chan.Received)result).value==null,"nil became closed");
    channel.close();
  }
  public static void main(String[] args) throws Exception {
    receivers();senders(0);senders(1);selectSender();cancellation();
    System.out.println("channel waiter checks passed");
  }
}
`
