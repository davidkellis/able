package able.prog;

/**
 * Whether a native executable has started a task: if not, its loops need not
 * let others run. A class of its own, because a use of Futures first asks
 * whether that is initialized. Where the program cannot start one, the
 * compiler replaces this class (noTasksClass).
 */
public final class NativeTasks {
    private NativeTasks() {}
    static boolean started;
    public static boolean polling() { return started; }
}
