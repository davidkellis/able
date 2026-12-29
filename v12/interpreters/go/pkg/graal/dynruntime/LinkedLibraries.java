package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.ref.WeakReference;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.regex.Pattern;
import java.util.zip.ZipFile;

/**
 * The library functions the loaded programs of one execution have. A program
 * compiled later links to them instead of holding its own copies.
 */
final class LinkedLibraries {
    private LinkedLibraries() {}
    private static final String path = "META-INF/able-jvm-library";

    /**
     * The programs, oldest first. Every program is compiled against all earlier
     * ones, so their library classes agree. A program is published, and seen by
     * the next one, before any of its code runs. One that has no library
     * function or class of its own is left out: a program that keeps defining
     * code would otherwise retain and read all its definitions.
     */
    static final class Registry {
        private static final long patience = 30_000; // a holder that failed without loading its program
        private final List<WeakReference<Class<?>>> programs = new ArrayList<>();
        private Object holder; // the jar that is about to be published
        Registry(Class<?> root) { programs.add(new WeakReference<>(root)); }
        synchronized List<Class<?>> live() {
            var result = new ArrayList<Class<?>>();
            for (var iterator = programs.iterator(); iterator.hasNext();) {
                Class<?> program = iterator.next().get();
                if (program == null) iterator.remove();
                else if (offers(program)) result.add(program);
            }
            return result;
        }
        /** Waits for the jars before this one; false when it was compiled without one of them. */
        synchronized boolean hold(Path jar, List<Class<?>> linked) throws InterruptedException {
            long limit = System.nanoTime() + patience * 1_000_000;
            while (holder != null) {
                long left = (limit - System.nanoTime()) / 1_000_000;
                if (left <= 0) break;
                wait(left);
            }
            holder = jar;
            return linked.containsAll(live());
        }
        synchronized void release(Path jar, Class<?> program) {
            if (program != null && offers(program)) {
                var own = new HashSet<>(contents.get(program).get());
                for (Class<?> earlier : live()) own.removeAll(contents.get(earlier).get());
                if (!own.isEmpty()) programs.add(new WeakReference<>(program));
            }
            if (jar.equals(holder)) { holder = null; notifyAll(); }
        }
    }

    private static final Pattern libraryClass = Pattern.compile("C\t(able\\.prog\\.[SIU]_p61626c652e[^\t]*)\t");
    // The library functions a program lowered and its library classes.
    private static final ClassValue<Optional<Set<String>>> contents = new ClassValue<>() {
        protected Optional<Set<String>> computeValue(Class<?> program) {
            try (var archive = new ZipFile(jar(program).toFile())) {
                if (archive.getEntry(path) == null) return Optional.empty();
                var names = new HashSet<String>();
                for (String line : lines(archive,path))
                    if (line.startsWith("F\t")) names.add(line.substring(2,line.indexOf('\t',2)));
                for (String line : lines(archive,"META-INF/able-jvm-interface-proofs")) {
                    var row = libraryClass.matcher(line);
                    if (row.lookingAt()) names.add(row.group(1));
                }
                return Optional.of(names);
            } catch (java.io.IOException | java.net.URISyntaxException | RuntimeException unavailable) {
                return Optional.empty(); // Nothing links to it.
            }
        }
    };
    private static String[] lines(ZipFile archive, String name) throws java.io.IOException {
        var entry = archive.getEntry(name);
        if (entry == null) return new String[0];
        try (var input = archive.getInputStream(entry)) {
            return new String(input.readAllBytes(),StandardCharsets.UTF_8).split("\n");
        }
    }

    private static Path jar(Class<?> program) throws java.net.URISyntaxException {
        return Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI());
    }

    static boolean offers(Class<?> program) { return contents.get(program).isPresent(); }

    private record Build(List<Class<?>> programs, Registry registry) {}
    // What a jar was compiled against, until it is loaded.
    private static final Map<Path,Build> builds = new ConcurrentHashMap<>();
    private static final ClassValue<List<Class<?>>[]> linked = new ClassValue<>() {
        @SuppressWarnings({"unchecked","rawtypes"})
        protected List<Class<?>>[] computeValue(Class<?> program) { return new List[] {List.of()}; }
    };

    /**
     * Compiles a jar that source's execution loads next. A jar compiled while
     * another one was published is compiled again, once: it then holds up others.
     */
    static DynCompiler.Result compile(List<String> command, Class<?> source, Path jar) throws java.io.IOException, InterruptedException {
        if (source == null) return DynCompiler.run(command);
        Registry registry = NativeModules.libraries(source);
        List<Class<?>> programs = registry.live();
        DynCompiler.Result result = DynCompiler.run(command(command,programs));
        if (result.exit() != 0) return result;
        boolean held = false;
        try {
            boolean current = registry.hold(jar,programs);
            held = true;
            if (!current) {
                programs = registry.live();
                result = DynCompiler.run(command(command,programs));
                if (result.exit() != 0) return result;
            }
            builds.put(jar,new Build(programs,registry));
            held = false;
            return result;
        } finally { if (held) registry.release(jar,null); }
    }
    private static List<String> command(List<String> command, List<Class<?>> programs) {
        var result = new ArrayList<>(command.subList(0,1));
        try {
            for (Class<?> program : programs) result.addAll(List.of("-linked-library",jar(program).toString()));
        } catch (java.net.URISyntaxException impossible) { throw new IllegalStateException(impossible); }
        result.addAll(command.subList(1,command.size()));
        return result;
    }

    interface Loader { Class<?> load(List<Class<?>> libraries) throws Exception; }
    /** Loads the classes of a compiled jar and publishes the program. */
    static Class<?> load(Path jar, Loader loader) throws Exception {
        Build build = builds.remove(jar);
        if (build == null) return loader.load(List.of());
        Class<?> program = null;
        try {
            program = loader.load(build.programs());
            linked.get(program)[0] = build.programs();
            return program;
        } finally { build.registry().release(jar,program); }
    }

    /** The loaded body of a function, or null when it has another representation there. */
    static MethodHandle find(Class<?> program, String name, MethodType type) {
        for (Class<?> library : linked.get(program)[0]) {
            if (!contents.get(library).orElse(Set.of()).contains(name)) continue;
            try { return MethodHandles.publicLookup().findStatic(library,name,type); }
            catch (ReflectiveOperationException | LinkageError different) { }
        }
        return null;
    }
}
