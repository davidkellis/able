package able.prog;

import java.lang.invoke.MethodHandle;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;

/**
 * Evaluations that can run again as they were compiled. A program that
 * evaluates the same expression over and over, `p.eval("score(player)")` for
 * each player, compiles it once. That holds while no loaded package changes:
 * `changed` forgets them all. Only an evaluation that declares nothing is kept.
 */
final class Evaluations {
    private Evaluations() {}
    private static final int KEPT = 8;

    private record Key(DynPackage pkg, String source, Class<?> caller) {}
    private record Kept(Class<?> program, MethodHandle run) {}

    private static final Map<Key, Kept> kept = new LinkedHashMap<>(16, 0.75f, true) {
        @Override protected boolean removeEldestEntry(Map.Entry<Key, Kept> eldest) { return size() > KEPT; }
    };
    // Programs that changed nothing, until their evaluation is kept.
    private static final Set<Class<?>> plain = new HashSet<>();

    static synchronized MethodHandle find(DynPackage pkg, String source, Class<?> caller) {
        Kept known = kept.get(new Key(pkg, source, caller));
        return known == null ? null : known.run();
    }

    /** What is loaded differs from now on. */
    static synchronized void changed() {
        kept.clear();
        plain.clear();
    }

    /**
     * An evaluation is compiled; its package was `before` and is `after`.
     * Statements other than the last run only when a program starts.
     */
    static void compiled(Class<?> program, DynDeclarations.Snapshot before, DynDeclarations.Snapshot after, boolean imported) {
        if (imported || before == null || after == null || !before.declares().equals(after.declares())
                || java.util.Arrays.stream(ProgramParts.declaredMethods(program)).anyMatch(method -> method.getName().startsWith("$module_init_"))) {
            changed();
            return;
        }
        synchronized (Evaluations.class) { plain.add(program); }
    }

    /** An evaluation that declares nothing is compiled, and its package is not loaded again. */
    static synchronized void compiled(Class<?> program) { plain.add(program); }

    static synchronized void keep(DynPackage pkg, String source, Class<?> caller, Class<?> program, MethodHandle run) {
        if (plain.remove(program)) kept.put(new Key(pkg, source, caller), new Kept(program, run));
    }

    /** The programs that an evaluation can still run, for which its package must not end them. */
    static synchronized void addLoaders(Set<ClassLoader> used) {
        for (Kept known : kept.values()) used.add(known.program().getClassLoader());
        for (Class<?> program : plain) used.add(program.getClassLoader());
    }
}
