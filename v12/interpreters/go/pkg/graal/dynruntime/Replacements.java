package able.prog;

import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;
import java.util.concurrent.ConcurrentHashMap;

/**
 * The functions that `replace` statements of tests have replaced, for each
 * task. A task starts with those in effect where it was spawned; as the lists
 * never change, later statements on either side do not affect the other.
 */
public final class Replacements {
    /** False until a program executes `replace`. */
    static volatile boolean used;
    private static final ThreadLocal<Entry> current = new ThreadLocal<>();

    private Replacements() {}

    static class Entry {
        final int target;
        /** Which statement replaced the target; 0 while its replacement runs. */
        final int statement;
        final Object function;
        /** The statement whose replacement runs. */
        int owner;
        /** Where the target's meaning is found while its replacement runs. */
        final Entry meaning;
        Entry previous;

        Entry(int target, int statement, Object function, Entry meaning, Entry previous) {
            this.target = target;
            this.statement = statement;
            this.function = function;
            this.meaning = meaning;
            this.previous = previous;
        }
    }

    public static void replace(int target, int statement, Object function) {
        used = true;
        current.set(new Entry(target, statement, function, null, current.get()));
    }

    /** What the statements name, as written, and the program they are in. */
    private static final Map<Integer, String> names = new ConcurrentHashMap<>();
    private static volatile Class<?> tests;
    private static final Set<Integer> warned = ConcurrentHashMap.newKeySet();

    public static void describe(int target, String name, Class<?> program) {
        names.put(target, name);
        tests = program;
    }

    /**
     * Warns when a program loaded at run time has its own copy of a function
     * that is replaced now: the replacement does not reach it (spec 17.4).
     */
    static void loaded(Class<?> program) {
        if (!used || current.get() == null || program == tests) return;
        Set<Integer> targets = new TreeSet<>();
        for (Entry entry = current.get(); entry != null; entry = entry.previous)
            if (entry.statement != 0) targets.add(entry.target);
        targets.removeAll(warned);
        if (targets.isEmpty()) return;
        Set<String> methods = new HashSet<>();
        for (var method : ProgramParts.declaredMethods(program)) methods.add(method.getName());
        for (var method : ProgramParts.declaredMethods(tests)) {
            String name = method.getName();
            for (int target : targets) {
                String own = "$own" + target;
                if (name.endsWith(own) && methods.contains(name.substring(0, name.length() - own.length())) && warned.add(target))
                    System.err.println("warning: `replace " + names.get(target) + "` does not reach code loaded at run time, which calls its own copy (spec 17.4)");
            }
        }
    }

    /**
     * Gives the statement that replaced the target, or 0. Its replacement then
     * runs until {@link #end}, and the target means what it meant before.
     */
    public static int enter(int target) {
        if (!used) return 0;
        Entry top = current.get();
        Entry entry = top;
        while (entry != null) {
            if (entry.target != target) {
                entry = entry.previous;
            } else if (entry.statement == 0) {
                entry = entry.meaning;
            } else {
                Entry running = new Entry(target, 0, entry.function, entry.previous, top);
                running.owner = entry.statement;
                current.set(running);
                return entry.statement;
            }
        }
        return 0;
    }

    /** Whether the replacement just entered is the statement's. */
    public static boolean runs(int statement) {
        Entry entry = current.get();
        return entry.owner == statement;
    }

    /** The lambda or function value of the replacement just entered. */
    public static Object function() { return current.get().function; }

    /** Ends a replacement's call, or the block of a `replace` statement. */
    public static void end() { current.set(current.get().previous); }

    /** What a new task, or the thread of a generator, starts with. */
    static Entry inherited() {
        if (!used) return null;
        Entry top = current.get();
        for (Entry entry = top; entry != null; entry = entry.previous)
            if (entry instanceof Resumer) return copy(top);
        return top;
    }

    private static Entry copy(Entry entry) {
        if (entry == null) return null;
        Entry rest = copy(entry.previous);
        return entry instanceof Resumer ? rest
                : new Entry(entry.target, entry.statement, entry.function, copy(entry.meaning), rest);
    }

    /** Puts entries into effect in this thread and gives those that were. */
    static Entry start(Entry entries) {
        if (!used) return null;
        Entry before = current.get();
        current.set(entries);
        return before;
    }

    /**
     * Below what a generator's own body replaces lies what is in effect where
     * it is resumed, which changes from one resumption to the next.
     */
    static final class Resumer extends Entry {
        Resumer() { super(-1, 0, null, null, null); }
        void resume() { previous = used ? current.get() : null; }
    }
}
