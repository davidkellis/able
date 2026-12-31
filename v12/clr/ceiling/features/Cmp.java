// The JVM side of the feature tests: the same loops with what the JVM offers (GraalVM CE 25).
import java.lang.invoke.*;
import java.math.BigInteger;
import java.util.ArrayList;
import java.util.concurrent.*;
import java.util.concurrent.locks.LockSupport;

public final class Cmp {
    interface Body { long run() throws Throwable; }
    static void time(String name, Body f, double per) throws Throwable {
        double best = 1e18;
        for (int i = 0; i < 8; i++) { long t = System.nanoTime(); sink ^= f.run(); best = Math.min(best, (System.nanoTime() - t) / per); }
        System.out.printf("%-52s %8.2f ns%n", name, best);
    }
    static long sink;

    // calls
    static int fib(int n) { return n <= 2 ? 1 : Math.addExact(fib(n - 1), fib(n - 2)); }
    static boolean pause;
    static int leaf(int n) { if (n <= 2) { if (pause) LockSupport.park(); return 1; } return Math.addExact(leaf(n - 1), leaf(n - 2)); }
    static long step(long v) { if (pause) LockSupport.park(); return Math.addExact(v, 1); }

    // redefinition
    static final SwitchPoint point = new SwitchPoint();
    static final MutableCallSite site;
    static final MethodHandle relinked;
    static long twice(long v) { return Math.addExact(v * 2, 1); }
    static {
        try {
            var type = MethodType.methodType(long.class, long.class);
            site = new MutableCallSite(MethodHandles.lookup().findStatic(Cmp.class, "twice", type));
            relinked = site.dynamicInvoker();
        } catch (ReflectiveOperationException e) { throw new Error(e); }
    }

    // errors: as Able's Raised, without a stack trace of its own, and with one
    static final class Raised extends RuntimeException { final Object value; Raised(Object v, boolean trace) { super(null, null, false, trace); value = v; } }
    static long fail(long i, int depth, boolean trace) { if (depth > 0) return fail(i, depth - 1, trace) + 1; throw new Raised(i, trace); }
    static long loop(int n, int depth, boolean trace) { long s = 0; for (int i = 0; i < n; i++) try { s += fail(i, depth, trace); } catch (Raised e) { s += (Long) e.value & 1; } return s; }

    static long down(long n) { return n == 0 ? 0 : 1 + down(n - 1); }

    public static void main(String[] a) throws Throwable {
        double calls = 2.0 * 14930352 - 1;
        switch (a[0]) {
            case "calls" -> {
                time("static call", () -> fib(36), calls);
                time("static call that could pause", () -> leaf(36), calls);
                time("small callee in a loop that could pause", () -> { long v = 0; for (int i = 0; i < 100_000_000; i++) v = step(v); return v; }, 1e8);
            }
            case "million" -> {
                int n = Integer.parseInt(a[1]);
                Runtime r = Runtime.getRuntime();
                System.gc(); long before = r.totalMemory() - r.freeMemory(), t = System.nanoTime();
                var gate = new Semaphore(0); var done = new CountDownLatch(n); var parked = new java.util.concurrent.atomic.AtomicInteger();
                var all = new ArrayList<Thread>(n);
                for (int i = 0; i < n; i++) all.add(Thread.startVirtualThread(() -> { parked.incrementAndGet(); gate.acquireUninterruptibly(); done.countDown(); }));
                while (parked.get() < n) Thread.sleep(1);
                double made = (System.nanoTime() - t) / 1e9;
                System.gc(); long held = r.totalMemory() - r.freeMemory() - before;
                t = System.nanoTime(); gate.release(n); done.await();
                System.out.printf("%d virtual threads waiting: started in %.2f s, %.0f bytes each, all finished in %.2f s%n", n, made, held / (double) n, (System.nanoTime() - t) / 1e9);
            }
            case "pingpong" -> {
                int n = 300_000;
                for (int k = 0; k < 3; k++) {
                    var x = new ArrayBlockingQueue<Long>(1); var y = new ArrayBlockingQueue<Long>(1);
                    long t = System.nanoTime();
                    var p = Thread.startVirtualThread(() -> { try { for (int i = 0; i < n; i++) y.put(x.take() + 1); } catch (InterruptedException e) { } });
                    var q = Thread.startVirtualThread(() -> { try { x.put(0L); for (int i = 0; i < n; i++) x.put(y.take() + 1); } catch (InterruptedException e) { } });
                    p.join(); q.join(10);
                    System.out.printf("ping-pong: %.2f us a hand-over%n", (System.nanoTime() - t) / 2e3 / n);
                }
            }
            case "redefine" -> {
                int n = 100_000_000;
                time("direct, inlined", () -> { long s = 0; for (int i = 0; i < n; i++) s ^= twice(i); return s; }, n);
                time("through a relinkable call site", () -> { long s = 0; for (int i = 0; i < n; i++) s ^= (long) relinked.invokeExact((long) i); return s; }, n);
            }
            case "errors" -> {
                int n = 200_000;
                time("raise and rescue, same function", () -> { long s = 0; for (int i = 0; i < n; i++) try { if ((i & 1) == 0) throw new Raised(null, false); s++; } catch (Raised e) { s += 2; } return s; }, n / 2.0);
                time("raise 1 call down", () -> loop(n, 0, false), n);
                time("raise 10 calls down", () -> loop(n, 10, false), n);
                time("raise 100 calls down", () -> loop(n / 10, 100, false), n / 10.0);
                time("raise 1 call down, with a stack trace", () -> loop(n, 0, true), n);
                time("raise 10 calls down, with a stack trace", () -> loop(n, 10, true), n);
            }
            case "deep" -> {
                var t = new Thread(null, () -> {
                    try {
                        for (int i = 0; i < 3; i++) { long s = System.nanoTime(); down(1_000_000); System.out.printf("1e6 calls deep: %.1f ms%n", (System.nanoTime() - s) / 1e6); }
                        time("a recursive call", () -> { long s = 0; for (int i = 0; i < 100_000; i++) s += down(1000); return s; }, 1e8);
                    } catch (Throwable e) { throw new RuntimeException(e); }
                }, "deep", 1L << 30);
                t.start(); t.join();
            }
            case "numbers" -> {
                var r = new java.util.Random(1); double[] d = new double[100_000]; String[] s = new String[d.length];
                for (int i = 0; i < d.length; i++) { do d[i] = Double.longBitsToDouble(r.nextLong()); while (!Double.isFinite(d[i])); s[i] = Double.toString(d[i]); }
                time("double to shortest text", () -> { long k = 0; for (double v : d) k += Double.toString(v).length(); return k; }, d.length);
                time("text to double", () -> { long k = 0; for (String v : s) k += Double.parseDouble(v) > 0 ? 1 : 0; return k; }, d.length);
                time("i64: checked multiply, remainder, add", () -> { long v = 1; for (int i = 0; i < 20_000_000; i++) v = Math.addExact(Math.multiplyExact(v, 3) % 1000003, i); return v; }, 2e7);
            }
        }
    }
}
