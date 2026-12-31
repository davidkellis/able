package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/**
 * Handles for the rare half of an operation, the half that waits for another
 * task or wakes it. It leads to the JDK's scheduler and locks, a large amount
 * of code, and compilers inline it: a loop with one channel operation then took
 * Graal 300 to 800 ms instead of 50, in which the program ran unoptimized and
 * every other method waited for the compiler. Often the result was thrown away
 * at once, because the first wait took a branch not seen before.
 *
 * A compiler cannot inline through a handle that it does not know. So a class
 * keeps such a handle in a static field that is on purpose not final.
 *
 * A native executable is compiled beforehand and would interpret such a handle:
 * there the callers call the method itself.
 */
final class SlowPath {
    private SlowPath() {}

    static MethodHandle of(MethodHandles.Lookup owner, String name, Class<?> result, Class<?>... parameters) {
        if (NativeImage.IMAGE) return null;
        try {
            return owner.findStatic(owner.lookupClass(), name, MethodType.methodType(result, parameters));
        } catch (ReflectiveOperationException absent) { throw new ExceptionInInitializerError(absent); }
    }

    /** What a slow path threw, for the `catch (Throwable)` that invokeExact needs. */
    static RuntimeException rethrow(Throwable failure) {
        if (failure instanceof RuntimeException error) throw error;
        if (failure instanceof java.lang.Error error) throw error;
        throw new AssertionError(failure);
    }
}
