package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.zip.ZipFile;

/**
 * Compiles a function the compiler left out of a program, when it is first
 * called. The body runs in a helper that uses the program's own classes,
 * package variables and host code, so nothing but the delay is observable.
 */
public final class LateBodies {
    private LateBodies() {}
    private static final String path = "META-INF/able-jvm-late-bodies";
    private static final String requestPath = "META-INF/able-jvm-late-request";
    private static final String header = "ABLE-JVM-LATE-BODIES-1\n";
    private record Entry(String name, String owner, boolean linked) {}

    /** The late functions of one Program and the helpers that hold their bodies. */
    private static final class Bodies {
        final Map<String,Entry> entries;
        final String request;
        final Map<String,Class<?>> compiled = new ConcurrentHashMap<>();
        final ConcurrentHashMap<String,FutureTask<Class<?>>> pending = new ConcurrentHashMap<>();
        Bodies(Map<String,Entry> entries, String request) { this.entries = entries; this.request = request; }
    }
    private static final ClassValue<Bodies> programs = new ClassValue<>() {
        protected Bodies computeValue(Class<?> program) {
            try (var archive = new ZipFile(Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = archive.getEntry(path);
                var result = new HashMap<String,Entry>();
                if (entry == null) return new Bodies(Map.of(),"");
                String text;
                try (var input = archive.getInputStream(entry)) { text = new String(input.readAllBytes(),StandardCharsets.UTF_8); }
                if (!text.startsWith(header)) throw new IllegalStateException("invalid late function metadata");
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t",-1);
                    if (row.length != 4) throw new IllegalStateException("invalid late function");
                    result.put(row[0],new Entry(row[1],row[2],row[3].equals("linked")));
                }
                var base = archive.getEntry(requestPath);
                String request = "{\"version\":1,\"name\":\"$late\"}";
                if (base != null) try (var input = archive.getInputStream(base)) { request = new String(input.readAllBytes(),StandardCharsets.UTF_8); }
                return new Bodies(Map.copyOf(result),request);
            } catch (java.io.IOException | java.net.URISyntaxException failure) {
                throw new IllegalStateException("cannot read late functions",failure);
            }
        }
    };

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type) {
        return new Site(caller,name,type);
    }

    private static final class Site extends MutableCallSite {
        private static final MethodHandle resolve;
        static {
            try { resolve = MethodHandles.lookup().findVirtual(Site.class,"resolve",MethodType.methodType(MethodHandle.class)); }
            catch (ReflectiveOperationException impossible) { throw new ExceptionInInitializerError(impossible); }
        }
        private final MethodHandles.Lookup caller;
        private final String name;
        Site(MethodHandles.Lookup caller, String name, MethodType type) {
            super(type);
            this.caller = caller;
            this.name = name;
            // A failed or cancelled compilation leaves the site unlinked: the next call tries again.
            setTarget(MethodHandles.foldArguments(MethodHandles.exactInvoker(type),resolve.bindTo(this)));
        }
        MethodHandle resolve() {
            MethodHandle target = body(caller,name,type());
            setTarget(target);
            return target;
        }
    }

    private static MethodHandle body(MethodHandles.Lookup caller, String name, MethodType type) {
        Bodies bodies = programs.get(caller.lookupClass());
        if (entry(bodies,name).linked()) {
            MethodHandle loaded = LinkedLibraries.find(caller.lookupClass(),name,type);
            if (loaded != null) return loaded;
        }
        Class<?> helper = bodies.compiled.get(name);
        if (helper == null) helper = compile(caller,bodies,name);
        try { return MethodHandles.publicLookup().findStatic(helper,name,type); }
        catch (ReflectiveOperationException | LinkageError failure) {
            throw new KernelFailure("CallError","the body of "+entry(bodies,name).name()+" cannot be linked: "+failure);
        }
    }

    private static Entry entry(Bodies bodies, String name) {
        Entry entry = bodies.entries.get(name);
        if (entry == null) throw new KernelFailure("CallError","unknown late function "+name);
        return entry;
    }

    private static Class<?> compile(MethodHandles.Lookup caller, Bodies bodies, String name) {
        Entry wanted = entry(bodies,name);
        for (;;) {
            var fresh = new FutureTask<Class<?>>(() -> {
                String request = withLate(bodies.request,name,wanted);
                Class<?> helper = ScopedCalls.helper(ScopedGlobals.original(caller),caller.lookupClass(),request,"",List.of());
                // The helper has the bodies this one needs, too.
                Bodies own = programs.get(helper);
                for (var method : ProgramParts.declaredMethods(helper))
                    if (bodies.entries.containsKey(method.getName()) && !own.entries.containsKey(method.getName()))
                        bodies.compiled.putIfAbsent(method.getName(),helper);
                return helper;
            });
            var active = bodies.pending.putIfAbsent(name,fresh);
            FutureTask<Class<?>> work = active == null ? fresh : active;
            if (active == null) fresh.run();
            try { return work.get(); }
            catch (InterruptedException failure) {
                Thread.currentThread().interrupt();
                throw new KernelFailure("CallError","call interrupted while it was being compiled");
            } catch (ExecutionException failure) {
                Throwable cause = failure.getCause();
                // Another caller's cancellation is not this caller's failure.
                if (cause instanceof InterruptedException && !Thread.currentThread().isInterrupted()) {
                    bodies.pending.remove(name,work);
                    continue;
                }
                if (cause instanceof VirtualMachineError fatal) throw fatal;
                if (cause instanceof RuntimeException runtime) throw runtime;
                throw new KernelFailure("CallError",cause.getMessage());
            } finally { bodies.pending.remove(name,work); }
        }
    }

    /** The program's own request, asking for one more body. */
    private static String withLate(String request, String name, Entry wanted) {
        return "{\"more_late\":["+quote(name)+","+quote(wanted.name())+","+quote(wanted.owner())+"],"+request.substring(1);
    }

    private static String quote(String text) {
        var out = new StringBuilder("\"");
        for (char c : text.toCharArray()) {
            if (c == '"' || c == '\\') out.append('\\').append(c);
            else if (c < 0x20) out.append(String.format("\\u%04x",(int)c));
            else out.append(c);
        }
        return out.append('"').toString();
    }
}
