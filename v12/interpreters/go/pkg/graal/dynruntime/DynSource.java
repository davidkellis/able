package able.prog;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.ArrayList;
import java.util.Optional;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.CompletionException;
import java.util.concurrent.ConcurrentHashMap;
import java.util.zip.ZipFile;

/** Cold source acquisition; published call sites bypass this class entirely. */
public final class DynSource {
    private static final ClassValue<Optional<Context>> contexts = new ClassValue<>() {
        protected Optional<Context> computeValue(Class<?> caller) { return Optional.ofNullable(readContext(caller)); }
    };
    private static final ConcurrentHashMap<String, Load> loads = new ConcurrentHashMap<>();
    private record Context(String entry, String pkg, boolean withTests) {}
    private record Load(Thread owner, CompletableFuture<Void> done) {}
    private DynSource() {}

    /** Whether the program was compiled with this package. */
    static boolean compiled(String pkg) { return compiled.contains(pkg); }
    private static final java.util.Set<String> compiled = packages();
    private static java.util.Set<String> packages() {
        try (var input = DynSource.class.getResourceAsStream("/META-INF/able-jvm-packages")) {
            return input == null ? java.util.Set.of()
                : java.util.Set.of(new String(input.readAllBytes(), StandardCharsets.UTF_8).split("\n"));
        } catch (java.io.IOException failure) { throw new ExceptionInInitializerError(failure); }
    }

    private static final String sources = "META-INF/able-jvm-sources/";
    private static Path carriedSources;
    /**
     * The sources that a built program carries, in a directory for the
     * compiler. Null for a program that is run from its sources.
     */
    static synchronized Path carried() throws java.io.IOException {
        if (carriedSources != null && Files.isDirectory(carriedSources)) return carriedSources;
        if (DynSource.class.getResource("/" + sources + "index.json") == null) return null;
        Path jar;
        try { jar = Path.of(DynSource.class.getProtectionDomain().getCodeSource().getLocation().toURI()); }
        catch (java.net.URISyntaxException failure) { throw new java.io.IOException(failure); }
        Path directory = DynArtifacts.directory("program-");
        try (ZipFile archive = new ZipFile(jar.toFile())) {
            for (var entries = archive.entries(); entries.hasMoreElements();) {
                var entry = entries.nextElement();
                if (!entry.getName().startsWith(sources) || entry.isDirectory()) continue;
                Path file = directory.resolve(entry.getName().substring(sources.length())).normalize();
                if (!file.startsWith(directory)) throw new java.io.IOException("invalid source path " + entry.getName());
                Files.createDirectories(file.getParent());
                try (var input = archive.getInputStream(entry)) { Files.copy(input, file); }
            }
        }
        return carriedSources = directory;
    }

    public static String context(Class<?> caller) {
        Context context = sourceContext(caller);
        return context == null ? null : context.entry();
    }

    static String entryPackage(Class<?> caller) {
        Context context = sourceContext(caller);
        return context == null ? null : context.pkg();
    }

    private static Context sourceContext(Class<?> caller) {
        return caller == null ? null : contexts.get(caller).orElse(null);
    }

    static void arguments(List<String> command, Class<?> caller) {
        Context context = sourceContext(caller);
        if (context != null && context.withTests()) command.add("-with-tests");
    }

    private static Context readContext(Class<?> caller) {
        try {
            var source = caller.getProtectionDomain().getCodeSource();
            if (source == null || !source.getLocation().getProtocol().equals("file")) return null;
            Path jar = Path.of(source.getLocation().toURI());
            if (!Files.isRegularFile(jar)) return null;
            // Read the defining archive, not parent-first resource lookup.
            try (ZipFile archive = new ZipFile(jar.toFile())) {
                var entry = archive.getEntry("META-INF/able-jvm-source-context");
                if (entry == null) return null;
                try (var reader = new BufferedReader(new InputStreamReader(archive.getInputStream(entry), StandardCharsets.UTF_8))) {
                    if (!"ABLE-JVM-SOURCE-CONTEXT-1".equals(reader.readLine())) throw new IllegalStateException("invalid dynamic source context");
                    String path = reader.readLine();
                    if ("@able-release-repl".equals(path)) path = System.getProperty("able.repl.entry");
                    if (path == null || path.isEmpty()) throw new IllegalStateException("missing dynamic source context");
                    String profile = reader.readLine(), pkg = null;
                    if (profile != null && profile.startsWith("package ")) {
                        pkg = profile.substring("package ".length());
                        profile = reader.readLine();
                    }
                    if (profile != null && !profile.equals("with-tests"))
                        throw new IllegalStateException("invalid dynamic source profile");
                    return new Context(path, pkg, "with-tests".equals(profile));
                }
            }
        } catch (IllegalStateException exc) {
            throw exc;
        } catch (Exception exc) {
            throw new IllegalStateException("dynamic source context: " + exc.getMessage(), exc);
        }
    }

    public static String lookup(String name, Class<?> caller) {
        try {
            load(caller, name);
            return Dyn.findPackage(name) == null ? "dyn.package: package '" + name + "' not found" : null;
        } catch (IllegalStateException exc) {
            return "dyn.package: " + exc.getMessage();
        }
    }

    public static void load(Class<?> caller, String name) {
        if (Dyn.findPackage(name) != null) return;
        String anchor = context(caller);
        if (anchor == null) return;
        Load next = new Load(Thread.currentThread(), new CompletableFuture<>());
        Load active = loads.putIfAbsent(name, next);
        if (active != null) {
            if (!active.done().isDone() && active.owner() == Thread.currentThread()) {
                throw new IllegalStateException("recursive dynamic package load: " + name);
            }
            try { active.done().join(); }
            catch (CompletionException exc) { throw new IllegalStateException(exc.getCause().getMessage(), exc.getCause()); }
            return;
        }
        try {
            if (Dyn.findPackage(name) == null) {
                String compiler = ProcessState.environment("ABLEGRAAL");
                if (compiler == null || compiler.isEmpty()) throw new IllegalStateException(DynCompiler.missing());
                Path dir = DynArtifacts.directory("package-");
                Path jar = dir.resolve("package.jar");
                List<String> command = new ArrayList<>(List.of(compiler, "-dynamic-package", name,
                    "-o", jar.toString()));
                arguments(command, caller);
                InterfaceDemands.arguments(command, caller, dir);
                command.add(anchor);
                DynCompiler.Result compiled = LinkedLibraries.compile(command, caller, jar);
                byte[] output = compiled.output();
                int status = compiled.exit();
                if (status == 3) {
                    next.done().complete(null);
                    loads.remove(name, next);
                    return;
                }
                if (status != 0) {
                    throw new IllegalStateException("dynamic package " + name + " compile failed: " + new String(output, StandardCharsets.UTF_8));
                }
                Dyn.loadSourcePackage(name, jar, caller);
            }
            next.done().complete(null);
        } catch (Throwable exc) {
            next.done().completeExceptionally(exc);
            loads.remove(name, next); // Missing/broken sources may be repaired later.
            if (exc instanceof InterruptedException) Thread.currentThread().interrupt();
            if (exc instanceof java.lang.Error error) throw error;
            throw new IllegalStateException(exc.getMessage(), exc);
        }
    }
}
