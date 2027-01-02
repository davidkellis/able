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
import java.util.concurrent.locks.ReentrantLock;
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
     * function, class or package of its own is left out: a program that keeps defining
     * code would otherwise retain and read all its definitions.
     */
    static final class Registry {
        // Held from the check that a jar knows every program until its own
        // program is published. No Able code and no other lock's wait runs
        // inside, so it cannot deadlock.
        private final ReentrantLock publication = new ReentrantLock();
        private final List<WeakReference<Class<?>>> programs = new ArrayList<>();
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
        synchronized void publish(Class<?> program) {
            if (!offers(program)) return;
            var own = new HashSet<>(contents.get(program).get());
            for (Class<?> earlier : live()) own.removeAll(contents.get(earlier).get());
            if (!own.isEmpty()) programs.add(new WeakReference<>(program));
        }
    }

    private static final Pattern libraryClass = Pattern.compile("C\t(able\\.prog\\.[SIU]_p61626c652e[^\t]*)\t");
    // The library functions a program lowered, its library classes, and the
    // library packages it has completely.
    private static final ClassValue<Optional<Set<String>>> contents = new ClassValue<>() {
        protected Optional<Set<String>> computeValue(Class<?> program) {
            try (var archive = new ZipFile(jar(program).toFile())) {
                if (archive.getEntry(path) == null) return Optional.empty();
                var names = new HashSet<String>();
                for (String line : lines(archive,path))
                    if (line.startsWith("W\t")) names.add(line.substring(0,line.lastIndexOf('\t')));
                    else if (line.startsWith("F\t")) names.add(line.substring(2,line.indexOf('\t',2)));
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

    static String location(Class<?> program) {
        try { return jar(program).toString(); }
        catch (java.net.URISyntaxException impossible) { throw new IllegalStateException(impossible); }
    }
    private static Path jar(Class<?> program) throws java.net.URISyntaxException {
        return Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI());
    }

    static boolean offers(Class<?> program) { return contents.get(program).isPresent(); }

    /** What a jar was compiled against, until it is loaded; a jar that never is keeps no program alive. */
    private record Build(List<String> command, List<WeakReference<Class<?>>> programs, Registry registry) {
        /** The programs the jar knows, or null when one is gone or another was published since. */
        List<Class<?>> current() {
            var known = new ArrayList<Class<?>>();
            for (var reference : programs) known.add(reference.get());
            return !known.contains(null) && known.containsAll(registry.live()) ? known : null;
        }
    }
    private static final Map<Path,Build> builds = new ConcurrentHashMap<>();
    private static final ClassValue<List<Class<?>>[]> linked = new ClassValue<>() {
        @SuppressWarnings({"unchecked","rawtypes"})
        protected List<Class<?>>[] computeValue(Class<?> program) { return new List[] {List.of()}; }
    };

    /** Compiles a jar that source's execution loads next. */
    static DynCompiler.Result compile(List<String> command, Class<?> source, Path jar) throws java.io.IOException, InterruptedException {
        if (source == null) return DynCompiler.run(command);
        Registry registry = NativeModules.libraries(source);
        List<Class<?>> programs = registry.live();
        DynCompiler.Result result = DynCompiler.run(command(command,programs));
        if (result.exit() == 0) builds.put(jar,new Build(List.copyOf(command),
            programs.stream().<WeakReference<Class<?>>>map(WeakReference::new).toList(),registry));
        return result;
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
    /**
     * Loads the classes of a compiled jar and publishes the program. A jar
     * compiled while another program was published is compiled again first; only
     * its links differ, so what callers read from it before stays true.
     */
    static Class<?> load(Path jar, Loader loader) throws Exception {
        Build build = builds.remove(jar);
        if (build == null) return loader.load(List.of());
        ReentrantLock publication = build.registry().publication;
        try { publication.lockInterruptibly(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt(); // as DynCompiler leaves it
            throw interrupted;
        }
        try {
            List<Class<?>> programs = build.current();
            if (programs == null) {
                programs = build.registry().live();
                DynCompiler.Result result = DynCompiler.run(command(build.command(),programs));
                if (result.exit() != 0) throw new IllegalStateException(DynCompiler.message(result.output()));
            }
            Class<?> program = loader.load(programs);
            linked.get(program)[0] = programs;
            build.registry().publish(program);
            return program;
        } finally { publication.unlock(); }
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
