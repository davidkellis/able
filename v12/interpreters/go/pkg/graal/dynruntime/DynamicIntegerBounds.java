package able.prog;

/** Native comparison guard and identity target for a primitive bound profile. */
public final class DynamicIntegerBounds {
    private DynamicIntegerBounds() {}
    public static boolean signed(FieldValue bound) {
        return bound.kind == 1 && !bound.unsigned && bound.operations() == null;
    }
    public static long identity(long bound) { return bound; }
}
