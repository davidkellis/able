package able.prog;

import java.lang.ref.WeakReference;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.function.BiFunction;

/**
 * The functions compiled for the calls of one class: of a generic function, or
 * of the class's own code for the types of open arguments.
 *
 * They hang on the calling class, whose helpers they are. The template and the
 * classes of the arguments can be of a package version that ends sooner. Then
 * the entry only lasts as long as something else uses the compiled function.
 */
final class Specializations implements CallCaches.Cache {
    private static final int LIMIT = 256;
    private static final ClassValue<Specializations> callers = new ClassValue<>() {
        protected Specializations computeValue(Class<?> caller) { return new Specializations(); }
    };
    // What keeps an entry whose version has ended: the compiled function itself.
    private static final ClassValue<List<Object>> compiled = new ClassValue<>() {
        protected List<Object> computeValue(Class<?> helper) { return new ArrayList<>(); }
    };
    static Specializations of(Class<?> caller) { return callers.get(caller); }

    private static final class Key {
        final String request, arguments;
        final List<WeakReference<Object>> parts = new ArrayList<>();
        final int hash;
        Key(String request, String arguments, Object template, List<Class<?>> classes) {
            this.request = request; this.arguments = arguments;
            parts.add(new WeakReference<>(template));
            int code = request.hashCode() * 31 + arguments.hashCode();
            for (Class<?> type : classes) {
                parts.add(new WeakReference<>(type));
                code = code * 31 + type.hashCode();
            }
            hash = code * 31 + System.identityHashCode(template);
        }
        boolean gone() { return parts.stream().anyMatch(part -> part.get() == null); }
        public int hashCode() { return hash; }
        public boolean equals(Object other) {
            if (this == other) return true;
            if (!(other instanceof Key key) || hash != key.hash || parts.size() != key.parts.size()
                || !request.equals(key.request) || !arguments.equals(key.arguments)) return false;
            for (int i = 0; i < parts.size(); i++) {
                Object part = parts.get(i).get();
                if (part == null || part != key.parts.get(i).get()) return false;
            }
            return true;
        }
    }
    private static final class Entry {
        final WeakReference<FutureTask<DynGenerics.Target>> work;
        FutureTask<DynGenerics.Target> kept;
        final List<WeakReference<DynLocals.Context>> loaders = new ArrayList<>();
        Entry(FutureTask<DynGenerics.Target> work) { kept = work; this.work = new WeakReference<>(work); }
        void dependOn(Class<?> type) {
            if (type.getClassLoader() instanceof DynLocals.Context loader) loaders.add(new WeakReference<>(loader));
        }
        boolean ended() {
            return loaders.stream().anyMatch(loader -> !(loader.get() instanceof DynLocals.Context known) || known.ended());
        }
    }

    private final CallCaches.Met met = new CallCaches.Met();
    private final LinkedHashMap<Key, Entry> entries = new LinkedHashMap<>(16, 0.75f, true);

    public CallCaches.Met met() { return met; }
    public synchronized void forget() {
        for (Entry entry : entries.values()) if (entry.ended()) entry.kept = null;
        trim();
    }

    /** Compiles once, also when several tasks ask at the same time. failed makes the exception of a compilation. */
    DynGenerics.Target get(String request, String arguments, Object template, Class<?> source, List<Class<?>> classes,
            Callable<DynGenerics.Target> compile, BiFunction<String, Throwable, RuntimeException> failed) {
        Key key = new Key(request, arguments, template, classes);
        for (;;) {
            var work = obtain(key, source, classes, new FutureTask<>(() -> {
                try { return compile.call(); }
                catch (Exception failure) {
                    if (Thread.currentThread().isInterrupted() && !(failure instanceof InterruptedException)) {
                        var interrupted = new InterruptedException("compilation cancelled");
                        interrupted.initCause(failure);
                        throw interrupted;
                    }
                    throw failure;
                }
            }));
            work.run(); // Idempotent, outside the cache monitor.
            try {
                DynGenerics.Target target = work.get();
                note(key, work, target.owner(), source, classes);
                return target;
            } catch (InterruptedException interrupted) {
                Thread.currentThread().interrupt();
                throw failed.apply("interrupted", null);
            } catch (ExecutionException failure) {
                Throwable cause = failure.getCause();
                if (cause instanceof InterruptedException) {
                    discard(key, work);
                    // Another caller may still need the shared specialization.
                    if (!Thread.currentThread().isInterrupted()) continue;
                    throw failed.apply("interrupted", null);
                }
                if (cause instanceof VirtualMachineError fatal) throw fatal;
                if (cause instanceof RuntimeException runtime) throw runtime;
                throw failed.apply("failed", cause);
            } finally { synchronized (this) { trim(); } }
        }
    }

    private synchronized FutureTask<DynGenerics.Target> obtain(Key key, Class<?> source, List<Class<?>> classes, FutureTask<DynGenerics.Target> work) {
        Entry known = entries.get(key);
        if (known != null && known.work.get() instanceof FutureTask<DynGenerics.Target> previous) return previous;
        Entry entry = new Entry(work);
        entry.dependOn(source);
        classes.forEach(entry::dependOn);
        entries.remove(key);
        entries.put(key, entry);
        return work;
    }

    private void note(Key key, FutureTask<DynGenerics.Target> work, Class<?> helper, Class<?> source, List<Class<?>> classes) {
        synchronized (this) {
            Entry entry = entries.get(key);
            if (entry == null || entry.work.get() != work) return;
            var anchors = compiled.get(helper);
            synchronized (anchors) { if (anchors.contains(work)) return; anchors.add(work); }
        }
        var things = new ArrayList<Object>(classes);
        things.add(source);
        CallCaches.note(this, things.toArray());
    }

    private synchronized void discard(Key key, FutureTask<DynGenerics.Target> work) {
        Entry entry = entries.get(key);
        if (entry != null && entry.work.get() == work) entries.remove(key);
    }

    private void trim() {
        entries.entrySet().removeIf(entry -> entry.getKey().gone() || entry.getValue().work.get() == null);
        var oldest = entries.values().iterator();
        while (entries.size() > LIMIT && oldest.hasNext())
            if (!(oldest.next().work.get() instanceof FutureTask<?> work) || work.isDone()) oldest.remove();
    }
}
