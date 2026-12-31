package able.prog;

/** Whether this code runs in a native executable, where nothing is linked or loaded at run time. */
final class NativeImage {
    private NativeImage() {}
    // The image builder initializes this class, so the branches that ask are decided when it compiles them.
    static final boolean IMAGE = System.getProperty("org.graalvm.nativeimage.imagecode") != null;
}
