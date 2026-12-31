package able.prog;

import jdk.graal.compiler.api.directives.GraalDirectives;

/** What only the image builder understands; see NativeImage. */
final class NativeHint {
    private NativeHint() {}
    static int positive(int number) { return GraalDirectives.positivePi(number); }

    static boolean rare(boolean condition) { return GraalDirectives.injectBranchProbability(0.0001, condition); }
}
