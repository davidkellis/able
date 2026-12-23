package able.prog;

/** Whether a dynamic loop bound can be read once as a native integer. */
public final class DynamicIntegerBounds {
    private DynamicIntegerBounds() {}
    public static boolean signed(FieldValue bound) {
        return bound.kind == 1 && !bound.unsigned && bound.operations() == null;
    }
}
