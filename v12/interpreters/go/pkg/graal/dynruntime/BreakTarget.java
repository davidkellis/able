package able.prog;

/**
 * One execution of a breakpoint that nested functions may leave (spec 8.3).
 * It is the unwinding throwable itself: `ensure` catches every throwable,
 * while `rescue` catches only raised errors, so it passes through.
 */
public final class BreakTarget extends java.lang.Error {
    private final String label;
    private final Object task = Futures.generatorContext();
    private boolean active = true;
    public Object value;

    public BreakTarget(String label) {
        super(null, null, false, false);
        this.label = label;
    }

    public void exit() { active = false; }

    /** The throwable that unwinds to the breakpoint, if it is on this stack. */
    public BreakTarget jump(Object result) {
        if (Futures.generatorContext() != task)
            throw new KernelFailure("BreakError", "break '" + label + " cannot leave its task");
        if (!active)
            throw new KernelFailure("BreakError", "break '" + label + " after its breakpoint has exited");
        value = result;
        return this;
    }
}
