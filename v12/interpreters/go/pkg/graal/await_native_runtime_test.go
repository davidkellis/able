package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAwaitNativeRuntimeSelections(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "await_native_runtime.able", "fn main() {}")
	dir := t.TempDir()
	source := filepath.Join(dir, "AwaitNativeCheck.java")
	if err := os.WriteFile(source, []byte(awaitNativeCheckJava), 0o600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, source).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "AwaitNativeCheck").CombinedOutput()
	if err != nil || string(output) != "native await(checks) passed\n" {
		t.Fatalf("native await: %v\n%s", err, output)
	}
}

const awaitNativeCheckJava = `
import able.prog.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
import java.util.function.Function;

public final class AwaitNativeCheck {
  static Object choose(AwaitProtocol.Arm... arms) {
    try { return AwaitProtocol.choose(arms); }
    catch (RuntimeException|java.lang.Error error) { throw error; }
    catch (Throwable error) { throw new AssertionError(error); }
  }
  static Arm recv(Chan channel) {return new Arm(2,channel,null,value->value);}
  static Arm send(Chan channel,Object value) {return new Arm(3,channel,value,ignored->value);}
  static void check(boolean value,String message) {if(!value)throw new AssertionError(message);}
  static FutureTask<Object> start(Callable<Object> body) {return Futures.start(body, Void.class, 0);}
  static Object get(FutureTask<Object> task) throws Exception {return task.get(3,TimeUnit.SECONDS);}
  static Object payload(Object outcome) throws Exception {return outcome.getClass().getField("value").get(outcome);}
  static int registrations(Chan channel) throws Exception {
    var lockField=Chan.class.getDeclaredField("lock");lockField.setAccessible(true);
    var lock=(java.util.concurrent.locks.Lock)lockField.get(channel);
    lock.lock();
    try {
      var field=Chan.class.getDeclaredField("awaiting");field.setAccessible(true);Object state=field.get(channel);
      if(state==null)return 0;
      var tokens=state.getClass().getDeclaredField("tokens");tokens.setAccessible(true);
      return ((java.util.Collection<?>)tokens.get(state)).size();
    } finally {lock.unlock();}
  }
  static void registered(Chan channel,int count) throws Exception {
    long limit=System.nanoTime()+TimeUnit.SECONDS.toNanos(3);
    while(registrations(channel)<count && System.nanoTime()<limit)Thread.sleep(1);
    check(registrations(channel)>=count,"channel registration timeout");
  }
  public static void main(String[] args) throws Exception {
    check(choose(recv(null),send(null,7),AwaitBuiltins.defaultArm(x->"nil pending")).equals("nil pending"),"nil channel arm reported ready");
    Chan closed=Chan.create(0);closed.close();
    try {
      choose(send(closed,"bad"),AwaitBuiltins.defaultArm(x->"default"));
      throw new AssertionError("closed send probe did not raise");
    } catch (KernelFailure expected) {
      check(expected.type.equals("ChannelSendOnClosed"),"wrong closed-send error");
    }
    for(int i=0;i<250;i++) {
      Chan channel=Chan.create(0);
      FutureTask<Object> receiver=start(()->choose(recv(channel)));
      FutureTask<Object> sender=start(()->choose(send(channel,"rendezvous")));
      check(get(sender).equals("rendezvous") && payload(get(receiver)).equals("rendezvous"),"await(rendezvous) lost value");
      check(registrations(channel)==0,"completed rendezvous leaked");
    }
    Chan channel=Chan.create(0);
    check(choose(recv(channel),send(channel,7),AwaitBuiltins.defaultArm(x->"idle")).equals("idle"),"selection rendezvoused with itself");
    Arm shared=recv(channel);
    FutureTask<Object> duplicate=start(()->choose(shared,shared));registered(channel,2);
    check(channel.trySend("once"),"try_send ignored waiting selection");
    check(payload(get(duplicate)).equals("once") && channel.tryReceive()==null,"duplicate arm consumed twice");
    check(registrations(channel)==0,"duplicate registrations leaked");

    FutureTask<Object> first=start(()->choose(shared));
    FutureTask<Object> second=start(()->choose(shared));registered(channel,2);
    channel.send("a");channel.send("b");
    Object a=payload(get(first)),b=payload(get(second));
    check(!a.equals(b) && registrations(channel)==0,"shared arm confused task ownership");

    for(int i=0;i<100;i++) {
      Chan left=Chan.create(0),right=Chan.create(0);
      FutureTask<Object> one=start(()->choose(send(left,"left"),recv(right)));
      FutureTask<Object> two=start(()->choose(recv(left),send(right,"right")));
      Object oneValue=get(one),twoValue=get(two);
      check((oneValue.equals("left") && payload(twoValue).equals("left")) ||
            (twoValue.equals("right") && payload(oneValue).equals("right")),"crossed selections disagreed");
      check(registrations(left)==0 && registrations(right)==0,"crossed selection leaked");
    }

    Chan cancelled=Chan.create(0);
    FutureTask<Object> blocked=start(()->choose(recv(cancelled)));registered(cancelled,1);blocked.cancel(true);
    long limit=System.nanoTime()+TimeUnit.SECONDS.toNanos(3);
    while(registrations(cancelled)>0 && System.nanoTime()<limit)Thread.sleep(1);
    check(registrations(cancelled)==0 && !cancelled.trySend("lost"),"cancelled receiver consumed payload");

    Chan buffered=Chan.create(1);buffered.send("kept");
    AtomicInteger callbacks=new AtomicInteger();
    for(int i=0;i<100;i++) {
      Object result=choose(new Arm(2,buffered,null,x->{callbacks.incrementAndGet();return "received";}),AwaitBuiltins.defaultArm(x->"idle"));
      check(result.equals(i==0?"received":"idle"),"buffered commit or default mismatch");
    }
    check(callbacks.get()==1,"losing callback ran");

    Chan nullable=Chan.create(1);
    check(nullable.trySend(null) && !nullable.trySend("full"),"nullable buffer capacity mismatch");
    Object nilValue=nullable.tryReceive();
    check(nilValue instanceof Chan.Received && ((Chan.Received)nilValue).value==null,"queued nil became empty");
    check(Futures.awaitRetry(nullable.tryAwaitReceive()),"empty open channel lost retry state");
    Object identity=new Object();nullable.send(identity);nullable.close();
    check(((Chan.Received)nullable.receive()).value==identity && nullable.receive()==null,"buffer drain changed payload identity or close state");

    for(int capacity:new int[]{1,3,17,37}) {
      Chan ring=Chan.createLong(capacity);
      long sent=0,received=0;
      for(int round=0;round<8;round++) {
        while(sent-received<capacity)check(ring.trySend(sent++),"primitive ring filled early");
        check(!ring.trySend(-1L),"primitive ring exceeded capacity");
        int take=Math.max(1,capacity/2);
        for(int i=0;i<take;i++)check(((Long)((Chan.Received)ring.tryReceive()).value)==received++,"primitive ring FIFO/growth mismatch");
      }
      ring.close();
      while(received<sent)check(((Long)((Chan.Received)ring.receive()).value)==received++,"primitive ring drain mismatch");
      check(ring.receive()==null,"closed primitive ring did not finish");
    }
    Chan growing=Chan.createLong(37);
    for(long i=0;i<16;i++)growing.send(i);
    for(long i=0;i<8;i++)check(((Long)((Chan.Received)growing.receive()).value)==i,"primitive pre-growth drain mismatch");
    for(long i=16;i<37;i++)growing.send(i);
    for(long i=8;i<17;i++)check(((Long)((Chan.Received)growing.receive()).value)==i,"primitive wrapped growth mismatch");
    for(long i=37;i<54;i++)growing.send(i);
    check(!growing.trySend(-1L),"grown primitive ring exceeded capacity");
    growing.close();
    for(long i=17;i<54;i++)check(((Long)((Chan.Received)growing.receive()).value)==i,"primitive second growth/drain mismatch");
    check(growing.receive()==null,"grown primitive ring lost close state");

    Chan published=Chan.create(1);
    Semaphore ready=new Semaphore(0),acknowledged=new Semaphore(0);
    FutureTask<Object> publisher=start(()->{
      for(int i=0;i<1000;i++) {published.send(i);ready.release();acknowledged.acquire();}
      return "published";
    });
    for(int i=0;i<1000;i++) {
      check(ready.tryAcquire(3,TimeUnit.SECONDS),"buffer publication timeout");
      check(recv(published).isReady() && !send(published,0).isReady(),"published buffer readiness was stale");
      check(payload(choose(recv(published))).equals(i),"published payload mismatch");
      check(!recv(published).isReady() && send(published,0).isReady(),"drained buffer readiness was stale");
      acknowledged.release();
    }
    check(get(publisher).equals("published"),"publisher failed");

    Chan warmed=Chan.create(1);
    for(int i=0;i<20000;i++) {warmed.send(i);warmed.tryReceive();}
    warmed.send("first");
    FutureTask<Object> blockedSender=new FutureTask<>(()->{warmed.send("second");return "resumed";});
    Thread producerThread=Thread.startVirtualThread(blockedSender);
    long blockedLimit=System.nanoTime()+TimeUnit.SECONDS.toNanos(3);
    while(producerThread.getState()!=Thread.State.WAITING && System.nanoTime()<blockedLimit)Thread.sleep(1);
    check(producerThread.getState()==Thread.State.WAITING,"full channel did not block producer after warmup");
    check(((Chan.Received)warmed.receive()).value.equals("first"),"warm channel lost first payload");
    check(get(blockedSender).equals("resumed") && ((Chan.Received)warmed.receive()).value.equals("second"),"late blocking transition lost wakeup");

    Chan contended=Chan.create(7);
    AtomicIntegerArray deliveries=new AtomicIntegerArray(2000);
    var workers=new java.util.ArrayList<FutureTask<Object>>();
    for(int producer=0;producer<4;producer++) {
      final int offset=producer*500;
      workers.add(start(()->{for(int i=0;i<500;i++)contended.send(offset+i);return "sent";}));
    }
    for(int consumer=0;consumer<4;consumer++)
      workers.add(start(()->{
        for(int i=0;i<500;i++) {
          int value=(Integer)((Chan.Received)contended.receive()).value;
          deliveries.incrementAndGet(value);
        }
        return "received";
      }));
    for(FutureTask<Object> worker:workers)get(worker);
    for(int i=0;i<2000;i++)check(deliveries.get(i)==1,"contended channel lost or duplicated a payload");

    Chan gate=Chan.create(0);
    FutureTask<Object> future=start(()->{gate.receive();return "future";});
    FutureTask<Object> observer=start(()->choose(new Arm(0,future,null,null)));
    gate.send("go");check(get(observer).equals("future"),"future completion did not wake await");
    Mutex mutex=Mutex.create();mutex.lock();
    CountDownLatch waiting=new CountDownLatch(1);
    AwaitProtocol.Arm lock=new AwaitProtocol.Arm() {
      final Arm arm=new Arm(4,mutex,null,x->"locked");
      public boolean isReady() {return arm.isReady();}
      public boolean isDefault() {return false;}
      public Runnable register(Runnable wake) {Runnable cancel=arm.register(wake);waiting.countDown();return cancel;}
      public Object commit() {return arm.commit();}
    };
    FutureTask<Object> locker=start(()->choose(lock));check(waiting.await(3,TimeUnit.SECONDS),"mutex did not register");
    mutex.unlock();check(get(locker).equals("locked"),"mutex did not wake await");mutex.unlock();
    System.out.println("native await(checks) passed");
  }
}
`
