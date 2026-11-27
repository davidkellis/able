import able.prog.Dyn;
import able.prog.DynPackage;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.atomic.AtomicReference;

public final class DynamicPackagesOracle {
    public static void main(String[] args) throws Throwable {
        if (Dyn.findPackage("never.created") != null) throw new AssertionError("lookup created package");
        AtomicReference<Throwable> failure = new AtomicReference<>();
        CountDownLatch start = new CountDownLatch(1);
        Thread[] threads = new Thread[16];
        for (int index = 0; index < threads.length; index++) {
            threads[index] = Thread.startVirtualThread(() -> {
                try {
                    start.await();
                    for (int attempt = 0; attempt < 1000; attempt++) {
                        DynPackage created = Dyn.defPackage("shared.package");
                        if (created != Dyn.findPackage("shared.package")) throw new AssertionError("different namespace");
                    }
                } catch (Throwable exc) {
                    failure.compareAndSet(null, exc);
                }
            });
        }
        start.countDown();
        for (Thread thread : threads) thread.join();
        if (failure.get() != null) throw new AssertionError("concurrent package publication", failure.get());
        if (Dyn.defPackage("different.package") == Dyn.findPackage("shared.package")) throw new AssertionError("packages alias");
        // Identically spelled user classes stay nominally distinct in each
        // artifact. Sharing language transport cannot erase that boundary.
        Dyn.define(Dyn.defPackage("nominal.package"), "struct Empty {}\nfn marker(value:Empty)->i64 {7}");
        Class<?> local = Class.forName("able.prog.S_Empty");
        MethodHandle marker = Dyn.bootstrap(MethodHandles.lookup(), "marker", MethodType.methodType(long.class, local), "nominal.package", "marker").dynamicInvoker();
        try {
            marker.invokeWithArguments(local.getDeclaredConstructor().newInstance());
            throw new AssertionError("user nominal identity shared across artifacts");
        } catch (IllegalStateException expected) {
            if (!mismatch(expected, "incompatible shape")) throw expected;
        }
        System.out.println("dynamic package registry passed");
    }

    // An unfitting argument is a MatchError naming the parameter (spec 5.1).
    static boolean mismatch(Throwable failure, String expected) {
        String message = failure.getMessage();
        return message.contains(expected) || failure instanceof able.prog.Dyn.ArgumentMismatch && message.startsWith("Parameter type mismatch");
    }
}
