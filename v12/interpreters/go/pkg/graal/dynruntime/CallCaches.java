package able.prog;

import java.util.ArrayList;
import java.util.Collections;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.WeakHashMap;

/**
 * Call sites remember the classes they have met, so that later calls with the
 * same classes are direct. They would keep a version of a package loaded that
 * was replaced, so its end makes them start again. Only sites that have met
 * runtime-defined code are known here.
 */
final class CallCaches {
    private CallCaches() {}

    interface Cache {
        Met met();
        /** Drops what the site has linked; the next call links anew. */
        void forget();
    }
    static final class Met { private final Set<DynLocals.Context> loaders = new HashSet<>(); }

    private static final Set<Cache> caches = Collections.newSetFromMap(new WeakHashMap<>());
    private static final long FIRST = 1_000, LAST = 600_000;
    private static long delay = FIRST;
    private static boolean waiting;

    /** The cache has just linked something for these classes or for the classes of these values. */
    static void note(Cache cache, Object... things) {
        synchronized (caches) {
            Met met = cache.met();
            boolean ended = false, any = false;
            for (Object thing : things) {
                if (thing == null) continue;
                Class<?> type = thing instanceof Class<?> named ? named : thing.getClass();
                if (!(type.getClassLoader() instanceof DynLocals.Context context)) continue;
                met.loaders.add(context);
                any = true;
                ended |= context.ended();
            }
            if (any) caches.add(cache);
            if (ended) later();
        }
    }

    /** A version of a package has ended. */
    static void ended() {
        synchronized (caches) { delay = FIRST; }
        sweep();
    }

    private static boolean sweep() {
        List<Cache> stale = new ArrayList<>();
        synchronized (caches) {
            for (Cache cache : caches) {
                Met met = cache.met();
                if (met.loaders.stream().noneMatch(DynLocals.Context::ended)) continue;
                met.loaders.clear();
                stale.add(cache);
            }
        }
        // A site takes its own lock before the one above, never after it.
        for (Cache cache : stale) cache.forget();
        return !stale.isEmpty();
    }

    // Objects of an ended version may still be used, and no event tells when
    // that stops: look again from time to time, less and less often.
    private static void later() {
        if (waiting) return;
        waiting = true;
        long wait = delay;
        delay = Math.min(LAST, 2 * delay);
        Thread.ofVirtual().inheritInheritableThreadLocals(false).name("able-call-caches").start(() -> {
            try { Thread.sleep(wait); }
            catch (InterruptedException never) { }
            synchronized (caches) { waiting = false; }
            sweep();
        });
    }
}
