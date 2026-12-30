import java.lang.invoke.*;
import java.util.concurrent.FutureTask;
import java.util.concurrent.Semaphore;

public final class PolymorphicCancellationCheck {
    private static void waitFor(java.util.function.BooleanSupplier condition) throws Exception {
        long deadline=System.nanoTime()+5_000_000_000L;
        while(!condition.getAsBoolean()) {
            if(System.nanoTime()>deadline) throw new AssertionError("cold compiler admission did not settle");
            Thread.sleep(1);
        }
    }
    public static void main(String[] args) throws Throwable {
        Class<?> owner=Class.forName("able.prog.Program");
        owner.getMethod("$initialize").invoke(null);
        Object installed=owner.getMethod("install").invoke(null);
        if(!installed.getClass().getField("ok").getBoolean(installed)) throw new AssertionError("install failed");
        MethodHandle run=MethodHandles.publicLookup().findStatic(owner,"run",MethodType.methodType(long.class));
        var field=Class.forName("able.prog.DynCompiler").getDeclaredField("slots");
        field.setAccessible(true);
        Semaphore slots=(Semaphore)field.get(null);
        FutureTask<Long> interrupted=new FutureTask<>(()->{
            try { long ignored=(long)run.invokeExact(); throw new AssertionError("cancelled linkage completed"); }
            catch(RuntimeException expected) { return -1L; }
            catch(Throwable failure) { throw new AssertionError(failure); }
            finally { Thread.interrupted(); }
        });
        FutureTask<Long> follower=new FutureTask<>(()->{
            try { return (long)run.invokeExact(); }
            catch(Throwable failure) { throw new AssertionError(failure); }
        });
        int held=slots.drainPermits(); // no compiler can start
        Thread first=null,second=null;
        try {
            first=Thread.startVirtualThread(interrupted);
            waitFor(slots::hasQueuedThreads);
            second=Thread.startVirtualThread(follower);
            Thread waiting=second;
            waitFor(()->waiting.getState()==Thread.State.WAITING && slots.getQueueLength()==1);
            first.interrupt();
            if(interrupted.get()!=-1L) throw new AssertionError("cancelled caller did not fail");
        } finally {
            slots.release(held);
            if(first!=null && !interrupted.isDone()) first.interrupt();
        }
        if(follower.get()!=7L) throw new AssertionError("uncancelled follower lost its specialization");
        long result=(long)run.invokeExact();
        if(result!=7L) throw new AssertionError("later result "+result);
        System.out.println("polymorphic cancellation retry passed");
    }
}
