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
	openJars(t)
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
  /** Parked senders and receivers of either kind of channel. */
  static int parked(Chan channel) {
    try {
      var field=Chan.class.getDeclaredField("buffered");field.setAccessible(true);
      Object owner=field.get(channel)==null ? channel : field.get(channel);
      int count=0;
      for (String name:new String[]{"senders","receivers"}) {
        var queue=owner.getClass().getDeclaredField(name);queue.setAccessible(true);
        Object waiting=queue.get(owner);
        if (!(waiting instanceof Collection<?>)) {
          var tasks=waiting.getClass().getDeclaredField("queue");tasks.setAccessible(true);waiting=tasks.get(waiting);
        }
        count+=((Collection<?>)waiting).size();
      }
      return count;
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
        if (parked(channel)==count) return;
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
  static void receivers(int capacity) throws Exception {
    Chan channel=Chan.create(capacity);
    List<FutureTask<Object>> tasks=new ArrayList<>();
    for (int i=0;i<64;i++) tasks.add(receive(channel));
    waiting(channel,64);
    for (int i=0;i<32;i++) {
      if (capacity==0) check(channel.trySend(i),"receiver disappeared");
      else channel.send(i);
    }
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
    for (int i=-capacity;i<0;i++) channel.send(i);
    List<FutureTask<Integer>> tasks=new ArrayList<>();
    for (int i=0;i<32;i++) {
      final int value=i;
      FutureTask<Integer> task=new FutureTask<>(()->{channel.send(value);return value;});
      tasks.add(task);Thread.startVirtualThread(task);
      waiting(channel,i+1);
    }
    for (int i=-capacity;i<0;i++)
      check(((Chan.Received)channel.receive()).value.equals(i),"buffered FIFO order");
    Set<Integer> received=new HashSet<>();
    for (int i=0;i<32;i++) received.add((int)((Chan.Received)channel.receive()).value);
    for (FutureTask<Integer> task:tasks) task.get(3,TimeUnit.SECONDS);
    for (int i=0;i<32;i++) check(received.contains(i),"blocked send lost "+i);
    channel.close();waiting(channel,0);
  }
  static void selectSender(int capacity) throws Exception {
    Chan channel=Chan.create(capacity);
    Object owner=new Object();CountDownLatch notified=new CountDownLatch(1);
    Runnable retire=channel.registerAwait(owner,true,17,notified::countDown);
    FutureTask<Object> receiver=receive(channel);
    waiting(channel,1);
    check(notified.await(3,TimeUnit.SECONDS),"new receiver did not notify select sender");
    check(channel.awaitSendReady(owner),"select sender was not ready");
    check(channel.commitAwaitSend(owner,17),"select send failed");retire.run();
    check(((Chan.Received)receiver.get(3,TimeUnit.SECONDS)).value.equals(17),"select payload");
    waiting(channel,0);
  }
  static void cancellation(int capacity) throws Exception {
    Chan channel=Chan.create(capacity);
    FutureTask<Object> receiver=new FutureTask<>(channel::receive);
    Thread thread=Thread.startVirtualThread(receiver);waiting(channel,1);thread.interrupt();
    try {receiver.get(3,TimeUnit.SECONDS);throw new AssertionError("interruption disappeared");}
    catch (ExecutionException expected) {check(expected.getCause() instanceof KernelFailure,"wrong interruption");}
    waiting(channel,0);
    FutureTask<Object> next=receive(channel);waiting(channel,1);
    check(channel.trySend(null),"nil handoff failed");
    Object result=next.get(3,TimeUnit.SECONDS);
    check(result instanceof Chan.Received && ((Chan.Received)result).value==null,"nil became closed");
    channel.close();
  }
  static void checkFailedSend(FutureTask<Void> task, String errorKind) throws Exception {
    try {
      task.get(3,TimeUnit.SECONDS);
      throw new AssertionError("blocked send succeeded");
    } catch (ExecutionException expected) {
      check(expected.getCause() instanceof KernelFailure failure && failure.type.equals(errorKind),
            "wrong send failure: "+expected.getCause());
    }
  }
  static void bufferedCloseAndCancel() throws Exception {
    Chan channel=Chan.createLong(1);
    channel.send(11L);
    FutureTask<Void> interrupted=new FutureTask<>(()->channel.send(22L),null);
    Thread thread=Thread.startVirtualThread(interrupted);
    waiting(channel,1);
    FutureTask<Void> survivor=new FutureTask<>(()->channel.send(44L),null);
    Thread.startVirtualThread(survivor);
    waiting(channel,2);
    thread.interrupt();
    checkFailedSend(interrupted,"FutureError");
    check(((Chan.Received)channel.receive()).value.equals(11L),"cancel changed buffered value");
    survivor.get(3,TimeUnit.SECONDS);

    FutureTask<Void> closed=new FutureTask<>(()->channel.send(33L),null);
    Thread.startVirtualThread(closed);
    waiting(channel,1);
    channel.close();
    checkFailedSend(closed,"ChannelSendOnClosed");
    check(((Chan.Received)channel.receive()).value.equals(44L),"close lost buffered value");
    check(channel.receive()==null,"uncommitted send survived close");
    waiting(channel,0);
  }
  static void bufferedSelectReceive() throws Exception {
    Chan channel=Chan.createLong(1);
    Object owner=new Object();
    channel.send(11L);
    FutureTask<Void> sender=new FutureTask<>(()->channel.send(22L),null);
    Thread.startVirtualThread(sender);
    waiting(channel,1);
    check(channel.awaitRecvReady(owner),"buffered receive probe");
    check(!channel.awaitSendReady(owner),"full buffer reported writable");
    check(((Chan.Received)channel.commitAwaitReceive(owner)).value.equals(11L),"select receive order");
    sender.get(3,TimeUnit.SECONDS);
    check(!channel.trySend(33L),"trySend overtook queued sender");
    check(((Chan.Received)channel.tryReceive()).value.equals(22L),"queued sender was lost");
    check(channel.awaitSendReady(owner),"drained buffer reported full");
    channel.close();
  }
  static void bufferedReadinessAfterFirstSendProbe() {
    Chan channel = Chan.createLong(2);
    Object owner = new Object();
    channel.send(11L);
    channel.send(22L);
    check(!channel.awaitSendReady(owner), "first probe saw a full channel as writable");
    check(channel.awaitRecvReady(owner), "first receive probe missed buffered values");
    check(((Chan.Received) channel.receive()).value.equals(11L), "readiness probe changed FIFO order");
    check(channel.awaitSendReady(owner), "draining a slot did not publish writability");
    check(((Chan.Received) channel.tryReceive()).value.equals(22L), "readiness probe lost the second value");
    check(!channel.awaitRecvReady(owner), "drained channel reported a value");
    check(channel.trySend(33L), "drained channel was not writable");
    check(channel.awaitRecvReady(owner), "refilling the channel did not publish readability");
    channel.close();
    check(((Chan.Received) channel.receive()).value.equals(33L), "close lost the buffered value");
    check(channel.awaitRecvReady(owner) && channel.receive() == null, "closed channel did not report EOF");
  }
  static void bufferedBurstWakesTwoWaiters() throws Exception {
    Chan channel=Chan.create(2);
    channel.send(11);channel.send(22);
    FutureTask<Void> first=new FutureTask<>(()->channel.send(33),null);
    FutureTask<Void> second=new FutureTask<>(()->channel.send(44),null);
    Thread.startVirtualThread(first);Thread.startVirtualThread(second);
    waiting(channel,2);
    channel.lock.lock();
    try {
      check(((Chan.Received)channel.tryReceive()).value.equals(11),"first buffered value");
      check(((Chan.Received)channel.tryReceive()).value.equals(22),"second buffered value");
    } finally {channel.lock.unlock();}
    first.get(3,TimeUnit.SECONDS);second.get(3,TimeUnit.SECONDS);
    check(Set.of(((Chan.Received)channel.receive()).value,((Chan.Received)channel.receive()).value)
      .equals(Set.of(33,44)),"both freed slots must be filled");

    FutureTask<Object> left=receive(channel), right=receive(channel);
    waiting(channel,2);
    channel.lock.lock();
    try {
      check(channel.trySend(55),"first burst send");
      check(channel.trySend(66),"second burst send");
    } finally {channel.lock.unlock();}
    check(Set.of(((Chan.Received)left.get(3,TimeUnit.SECONDS)).value,
                 ((Chan.Received)right.get(3,TimeUnit.SECONDS)).value)
      .equals(Set.of(55,66)),"both values must reach a waiting receiver");
    channel.close();
  }
  // Cancellation stops an operation that has to wait, not one that can
  // complete at once (spec 12.5), and it never clears the interruption flag.
  static void preInterruptedBufferedOperation(boolean sending, boolean held) throws Exception {
    Chan channel = Chan.createLong(2);
    channel.send(11L);
    FutureTask<Void> task = new FutureTask<>(() -> {
      Thread.currentThread().interrupt();
      if (sending) channel.send(22L);
      else check(((Chan.Received) channel.receive()).value.equals(11L), "interrupted receive lost the value");
      check(Thread.currentThread().isInterrupted(), "interruption flag was cleared");
      try {
        if (sending) channel.send(33L);
        else channel.receive();
        throw new AssertionError("interrupted operation waited or changed the queue");
      } catch (KernelFailure failure) {
        check(failure.type.equals("FutureError"), "wrong buffered interruption error");
        check(Thread.currentThread().isInterrupted(), "interruption flag was cleared");
      }
      return null;
    });
    if (held) channel.lock.lock();
    try {
      Thread.startVirtualThread(task);
      if (held) Thread.sleep(20);
    } finally {
      if (held) channel.lock.unlock();
    }
    task.get(3, TimeUnit.SECONDS);
    if (sending) {
      check(((Chan.Received) channel.receive()).value.equals(11L), "interruption changed an existing value");
      check(((Chan.Received) channel.receive()).value.equals(22L), "interrupted send lost its value");
    }
    check(channel.tryReceive() == null, "interrupted operation left a value");
    channel.close();
  }

  public static void main(String[] args) throws Exception {
    for (int capacity : new int[]{0,1}) {
      receivers(capacity);senders(capacity);selectSender(capacity);cancellation(capacity);
    }
    bufferedCloseAndCancel();
    bufferedSelectReceive();
    bufferedReadinessAfterFirstSendProbe();
    bufferedBurstWakesTwoWaiters();
    for (boolean sending : new boolean[]{false, true}) {
      for (boolean held : new boolean[]{false, true}) {
        preInterruptedBufferedOperation(sending, held);
      }
    }
    System.out.println("channel waiter checks passed");
  }
}
`
