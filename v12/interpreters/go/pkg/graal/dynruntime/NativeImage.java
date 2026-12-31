package able.prog;

/**
 * Whether this is the runtime of a native executable, where nothing is linked
 * or loaded at run time. The compiler replaces the constant for those
 * (compileDynClassesUncached), so that javac leaves out the other branches.
 */
public final class NativeImage {
    private NativeImage() {}
    static final boolean IMAGE = false;

    // The image builder runs this initializer. On the JVM, where the tests run
    // the same jars, there is no NativeHint.
    public static final boolean HINTS = IMAGE && "buildtime".equals(System.getProperty("org.graalvm.nativeimage.imagecode"));

    /** The number, which is not negative: the builder is told, and needs no mask. */
    static int positive(int number) { return HINTS ? NativeHint.positive(number) : number & Integer.MAX_VALUE; }

    /**
     * The condition, which almost never holds. The JVM counts how often each
     * branch is taken; the image builder has to be told. Without it, an array
     * access that may miss counts as leaving its loop every other time, and
     * the loop as not worth optimizing.
     */
    public static boolean rare(boolean condition) { return HINTS ? NativeHint.rare(condition) : condition; }
}
