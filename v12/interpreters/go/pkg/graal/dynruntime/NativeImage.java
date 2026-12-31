package able.prog;

/**
 * Whether this is the runtime of a native executable, where nothing is linked
 * or loaded at run time. The compiler replaces the constant for those
 * (compileDynClassesUncached), so that javac leaves out the other branches.
 */
final class NativeImage {
    private NativeImage() {}
    static final boolean IMAGE = false;
}
