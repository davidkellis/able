package able.prog;

import java.io.IOException;
import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.ref.Cleaner;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.zip.ZipFile;

/** Cold specialization in the original caller's lexical module and lifetime. */
public final class ScopedCalls {
    private ScopedCalls() {}
    private static final String sourcePath = "META-INF/able-jvm-scoped-program";
    private static final Cleaner cleaner = Cleaner.create();
    private record Key(String request, String arguments, List<Class<?>> owners) {}
    private static final class Cache {
        final LinkedHashMap<Key,FutureTask<DynGenerics.Target>> entries = new LinkedHashMap<>(16,0.75f,true);
        synchronized FutureTask<DynGenerics.Target> obtain(Key key, FutureTask<DynGenerics.Target> work) {
            FutureTask<DynGenerics.Target> previous = entries.get(key);
            if (previous != null) return previous;
            entries.put(key,work);
            return work;
        }
        synchronized void trim() {
            var iterator = entries.entrySet().iterator();
            while (entries.size() > 64 && iterator.hasNext())
                if (iterator.next().getValue().isDone()) iterator.remove();
        }
        synchronized void discard(Key key, FutureTask<DynGenerics.Target> task) {
            if (entries.get(key) == task) entries.remove(key);
        }
    }
    private static final ClassValue<Cache> caches = new ClassValue<>() {
        protected Cache computeValue(Class<?> owner) { return new Cache(); }
    };

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type, String request) {
        boolean prepare = name.equals("prepare");
        if ((!name.equals("call") && !prepare) || type.returnType() != (prepare ? java.util.concurrent.Callable.class : FieldValue.class) || type.parameterCount() == 0
                || java.util.Arrays.stream(type.parameterArray()).anyMatch(p -> p != FieldValue.class))
            throw new IllegalArgumentException("invalid scoped member call");
        var context = DynGenerics.request(caller.lookupClass(),request);
        MethodHandles.Lookup owner = ScopedGlobals.original(caller);
        return DynGenericProfiles.callSite(
            (body, arguments, ignored, owners) -> specialize(owner,body,arguments,owners),
            context,type,caller.lookupClass(),compiled -> prepare ? prepare(compiled,type) : adapt(compiled,type,caller.lookupClass()));
    }

    static MethodHandle prepare(DynGenerics.Target compiled, MethodType type) {
        MethodHandle factory = DynArguments.prepare(compiled.method().type(),compiled.declaration(),compiled.owner(),
            compiled.entry(),type.parameterCount());
        if (factory == null || !factory.type().equals(type))
            throw new KernelFailure("CallError","scoped member has no applicable spawn signature");
        return factory;
    }

    static MethodHandle adapt(DynGenerics.Target compiled, MethodType type, Class<?> caller) {
        MethodHandle nativeTarget = compiled.method();
        var encoded = DynResults.encode(nativeTarget,compiled.declaration(),compiled.owner(),compiled.entry()+"$value");
        if (encoded == null) throw new KernelFailure("CallError","scoped member result encoder is unavailable");
        String mode = "call";
        MethodHandle[] projectors = DynArguments.projectors(encoded.target(),nativeTarget.type(),compiled.declaration(),
            compiled.owner(),compiled.entry(),type,mode);
        MethodHandle result = DynScalars.adapt(encoded.target(),encoded.declaration(),type,mode,caller,compiled.owner(),projectors);
        if (result == null) throw new KernelFailure("CallError","scoped member arguments have incompatible types");
        return result;
    }

    static DynGenerics.Target specialize(MethodHandles.Lookup owner, String request, String arguments, List<Class<?>> owners) {
        Cache cache = caches.get(owner.lookupClass());
        Key key = new Key(request,arguments,List.copyOf(owners));
        for (;;) {
            FutureTask<DynGenerics.Target> work = cache.obtain(key,new FutureTask<>(() -> {
                try { return compile(owner,key); }
                catch (Exception failure) {
                    if (Thread.currentThread().isInterrupted() && !(failure instanceof InterruptedException)) {
                        var interrupted = new InterruptedException("scoped compilation cancelled");
                        interrupted.initCause(failure);
                        throw interrupted;
                    }
                    throw failure;
                }
            }));
            work.run();
            try { return work.get(); }
            catch (InterruptedException failure) {
                Thread.currentThread().interrupt();
                throw new KernelFailure("CallError","scoped specialization interrupted");
            } catch (ExecutionException failure) {
                Throwable cause = failure.getCause();
                if (cause instanceof InterruptedException) {
                    cache.discard(key,work);
                    // Another caller may still need the shared specialization.
                    if (!Thread.currentThread().isInterrupted()) continue;
                    throw new KernelFailure("CallError","scoped specialization interrupted");
                }
                if (cause instanceof VirtualMachineError fatal) throw fatal;
                if (cause instanceof RuntimeException runtime) throw runtime;
                throw new KernelFailure("CallError","scoped specialization failed: " + cause.getMessage());
            } finally { cache.trim(); }
        }
    }

    private static DynGenerics.Target compile(MethodHandles.Lookup owner, Key key) throws Exception {
        byte[] source;
        try (var archive = new ZipFile(Path.of(owner.lookupClass().getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
            var entry = archive.getEntry(sourcePath);
            if (entry == null) throw new IOException("scoped owner source is unavailable");
            try (var input = archive.getInputStream(entry)) { source = input.readAllBytes(); }
        }
        String compiler = ProcessState.environment("ABLEGRAAL");
        if (compiler == null || compiler.isEmpty()) throw new IOException(DynCompiler.missing());
        Path directory = DynArtifacts.directory("scoped-");
        boolean retained = false;
        try {
            Path snapshot = directory.resolve("program.json"), request = directory.resolve("request.json");
            Path arguments = directory.resolve("arguments.txt"), jar = directory.resolve("specialization.jar");
            Files.write(snapshot,source);
            Files.writeString(request,key.request(),StandardCharsets.UTF_8);
            var command = new ArrayList<>(List.of(compiler,"-scoped-program",snapshot.toString(),"-dynamic-generic",request.toString()));
            if (!key.arguments().isEmpty()) {
                Files.writeString(arguments,key.arguments(),StandardCharsets.UTF_8);
                command.addAll(List.of("-dynamic-generic-arguments",arguments.toString()));
            }
            DynSource.arguments(command,owner.lookupClass());
            String anchor = DynSource.context(owner.lookupClass());
            if (anchor != null) command.addAll(List.of("-context-entry",anchor));
            command.addAll(List.of("-o",jar.toString(),snapshot.toString()));
            DynCompiler.Result compiled = DynCompiler.run(command);
            if (compiled.exit() != 0)
                throw new KernelFailure("CallError","scoped specialization failed: " + new String(compiled.output(),StandardCharsets.UTF_8));
            var carriers = new ArrayList<>(key.owners());
            carriers.add(owner.lookupClass());
            Class<?> helper = Dyn.loadScoped(jar,carriers,owner,source);
            String entry = "$dynamic_generic_entry";
            String declaration = Dyn.readABI(jar).get(entry);
            if (declaration == null) throw new IOException("scoped helper lacks its native export");
            for (var method : ProgramParts.declaredMethods(helper)) {
                if (!method.getName().equals(entry)) continue;
                var result = new DynGenerics.Target(MethodHandles.publicLookup().unreflect(method),
                    declaration.isEmpty() ? null : declaration,helper,entry);
                cleaner.register(helper.getClassLoader(),() -> remove(directory));
                retained = true;
                return result;
            }
            throw new IOException("scoped helper lacks its native method");
        } finally { if (!retained) remove(directory); }
    }

    private static void remove(Path directory) {
        try (var paths = Files.walk(directory)) {
            for (Path path : paths.sorted(Comparator.reverseOrder()).toList()) Files.deleteIfExists(path);
        } catch (IOException ignored) { }
    }
}
