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
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.zip.ZipFile;

/**
 * The library functions the loaded programs of one execution have. A program
 * compiled later links to them instead of holding its own copies.
 */
final class LinkedLibraries {
    private LinkedLibraries() {}
    private static final String path = "META-INF/able-jvm-library";

    /** The programs, oldest first. A program keeps those it was compiled against. */
    static final class Registry {
        private final List<WeakReference<Class<?>>> programs = new ArrayList<>();
        Registry(Class<?> root) { add(root); }
        private void add(Class<?> program) { programs.add(new WeakReference<>(program)); }
        synchronized List<Class<?>> live() {
            var result = new ArrayList<Class<?>>();
            for (var iterator = programs.iterator(); iterator.hasNext();) {
                Class<?> program = iterator.next().get();
                if (program == null) iterator.remove();
                else if (!functions.get(program).isEmpty()) result.add(program);
            }
            return result;
        }
        // A program that missed another one, being compiled at the same time,
        // may have its own copies of that program's classes. A third one could
        // not use both.
        synchronized void publish(Class<?> program, List<Class<?>> linked) {
            if (!functions.get(program).isEmpty() && linked.containsAll(live())) add(program);
        }
    }

    private static final ClassValue<Set<String>> functions = new ClassValue<>() {
        protected Set<String> computeValue(Class<?> program) {
            try (var archive = new ZipFile(jar(program).toFile())) {
                var entry = archive.getEntry(path);
                if (entry == null) return Set.of();
                var names = new HashSet<String>();
                try (var input = archive.getInputStream(entry)) {
                    for (String line : new String(input.readAllBytes(),StandardCharsets.UTF_8).split("\n"))
                        if (line.startsWith("F\t")) names.add(line.substring(2,line.indexOf('\t',2)));
                }
                return names;
            } catch (java.io.IOException | java.net.URISyntaxException | RuntimeException unavailable) {
                return Set.of(); // Nothing links to it.
            }
        }
    };

    private static Path jar(Class<?> program) throws java.net.URISyntaxException {
        return Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI());
    }

    // The programs a jar was compiled against, until it is loaded.
    private static final Map<Path,List<Class<?>>> compiled = new ConcurrentHashMap<>();
    private static final ClassValue<List<Class<?>>[]> linked = new ClassValue<>() {
        @SuppressWarnings({"unchecked","rawtypes"})
        protected List<Class<?>>[] computeValue(Class<?> program) { return new List[] {List.of()}; }
    };

    /** Adds the compiler arguments for a jar that source's execution will load. */
    static void arguments(List<String> command, Class<?> source, Path output) {
        if (source != null) arguments(command,NativeModules.libraries(source).live(),output);
    }
    /** The same for a helper that uses the classes of a program: that program and those it links to. */
    static void helperArguments(List<String> command, Class<?> classes, Path output) {
        var programs = new ArrayList<>(linked.get(classes)[0]);
        if (!functions.get(classes).isEmpty() && !programs.contains(classes)) programs.add(classes);
        arguments(command,programs,output);
    }
    private static void arguments(List<String> command, List<Class<?>> programs, Path output) {
        try {
            for (Class<?> program : programs) command.addAll(List.of("-linked-library",jar(program).toString()));
        } catch (java.net.URISyntaxException impossible) { throw new IllegalStateException(impossible); }
        compiled.put(output,programs);
    }
    static List<Class<?>> claim(Path jar) {
        List<Class<?>> programs = compiled.remove(jar);
        return programs == null ? List.of() : programs;
    }
    static void bind(Class<?> program, List<Class<?>> programs) { linked.get(program)[0] = programs; }

    /** The loaded body of a function, or null when it has another representation there. */
    static MethodHandle find(Class<?> program, String name, MethodType type) {
        for (Class<?> library : linked.get(program)[0]) {
            if (!functions.get(library).contains(name)) continue;
            try { return MethodHandles.publicLookup().findStatic(library,name,type); }
            catch (ReflectiveOperationException | LinkageError different) { }
        }
        return null;
    }
}
