package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;

/** Guarded argument specialization; every invocation still executes the body. */
public final class CallProfiles {
    private static final int STABLE_CALLS = 32;
    private static final MethodHandle OBSERVE, SAME;
    static {
        try {
            var lookup = MethodHandles.lookup();
            OBSERVE = lookup.findVirtual(State.class, "invoke", MethodType.methodType(Object.class, long.class));
            SAME = lookup.findStatic(CallProfiles.class, "same", MethodType.methodType(boolean.class, long.class, long.class));
        } catch (ReflectiveOperationException error) {
            throw new ExceptionInInitializerError(error);
        }
    }

    private static final class LoopVariant { volatile boolean enabled; }
    private static final ClassValue<LoopVariant> loopVariants = new ClassValue<>() {
        protected LoopVariant computeValue(Class<?> owner) { return new LoopVariant(); }
    };
    static void setPairedLoops(Class<?> generated, boolean enabled) { loopVariants.get(generated).enabled = enabled; }
    public static CallSite loopPolicy(MethodHandles.Lookup caller, String name, MethodType type) {
        if (!type.equals(MethodType.methodType(boolean.class))) throw new IllegalArgumentException("invalid loop policy");
        return new ConstantCallSite(MethodHandles.constant(boolean.class, loopVariants.get(caller.lookupClass()).enabled));
    }
    private CallProfiles() {}

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type, MethodHandle body) {
        return bootstrap(caller, name, type, body, 0);
    }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type, MethodHandle body, int paired) {
        if (paired != 0 && paired != 1) throw new IllegalArgumentException("invalid loop layout capability");
        if (!body.type().equals(type) || type.parameterCount() != 1 || type.parameterType(0) != long.class)
            throw new IllegalArgumentException("invalid primitive call profile");
        return new State(caller, body, paired != 0).site;
    }

    private static boolean same(long expected, long actual) { return expected == actual; }

    private static final class State {
        // Compare hot layouts; a short startup sample can select the slower
        // layout before either body has reached its optimizing compilation.
        private static final int WARMUP_EACH = 1024, SAMPLES_EACH = 64;
        private static final int LAST_SAMPLE = STABLE_CALLS + 2 * (WARMUP_EACH + SAMPLES_EACH);
        final MethodHandle body, genericBody, fallback;
        final boolean paired;
        final MethodHandles.Lookup caller;
        final MutableCallSite site;
        final MethodHandle[] variants = new MethodHandle[2], genericVariants = new MethodHandle[2];
        final long[][] samples = new long[2][SAMPLES_EACH];
        long argument;
        int calls, recorded;
        boolean disabled;

        State(MethodHandles.Lookup caller, MethodHandle body, boolean paired) {
            this.paired = paired;
            this.caller = caller;
            this.body = body;
            genericBody = body.asType(MethodType.methodType(Object.class, long.class));
            site = new MutableCallSite(body.type());
            fallback = OBSERVE.bindTo(this).asType(body.type());
            site.setTarget(fallback);
        }

        private void prepare() {
            try {
                variants[0] = ArgumentCode.specialize(caller, body, argument, false);
                variants[1] = paired ? ArgumentCode.specialize(caller, body, argument, true) : variants[0];
            } catch (java.io.IOException | ReflectiveOperationException | LinkageError unsupported) {
                MethodHandle constant = MethodHandles.insertArguments(body, 0, argument);
                variants[0] = variants[1] = MethodHandles.dropArguments(constant, 0, long.class);
            }
            for (int index=0;index<2;index++)
                genericVariants[index] = variants[index].asType(MethodType.methodType(Object.class, long.class));
            if (!paired) {
                // No second loop layout exists in this method. Avoid cloning
                // and profiling two identical executable bodies.
                MethodHandle test = MethodHandles.insertArguments(SAME, 0, argument);
                site.setTarget(MethodHandles.guardWithTest(test, variants[0], fallback));
                MutableCallSite.syncAll(new MutableCallSite[] {site});
            }
        }

        private static long median(long[] values) {
            long[] ordered = values.clone();
            java.util.Arrays.sort(ordered);
            return ordered[ordered.length/2];
        }

        Object invoke(long value) throws Throwable {
            MethodHandle target = genericBody;
            int variant = 0, sample = -1;
            synchronized (this) {
                if (!disabled) {
                    if (calls == 0) argument = value;
                    else if (argument != value) {
                        disabled = true;
                        site.setTarget(body);
                        MutableCallSite.syncAll(new MutableCallSite[] {site});
                    }
                    if (!disabled) {
                        int invocation = calls < LAST_SAMPLE + 1 ? ++calls : LAST_SAMPLE + 1;
                        if (invocation == STABLE_CALLS) prepare();
                        if (invocation > STABLE_CALLS && genericVariants[0] != null) {
                            int turn = invocation - STABLE_CALLS - 1;
                            variant = turn & 1;
                            target = genericVariants[variant];
                            int measured = turn - 2 * WARMUP_EACH;
                            if (measured >= 0 && measured < 2 * SAMPLES_EACH) sample = measured/2;
                        }
                    }
                }
            }
            // Each invocation executes one body, exactly once. Never retain a
            // lock across user code, including suspension, recursion or throws.
            long start = sample >= 0 ? System.nanoTime() : 0;
            try {
                return (Object) target.invokeExact(value);
            } finally {
                if (sample >= 0) {
                    long elapsed = System.nanoTime() - start;
                    synchronized (this) {
                        if (!disabled) {
                            samples[variant][sample] = elapsed;
                            if (++recorded == 2 * SAMPLES_EACH) {
                                int best = median(samples[1]) < median(samples[0]) ? 1 : 0;
                                MethodHandle test = MethodHandles.insertArguments(SAME, 0, argument);
                                site.setTarget(MethodHandles.guardWithTest(test, variants[best], fallback));
                                MutableCallSite.syncAll(new MutableCallSite[] {site});
                            }
                        }
                    }
                }
            }
        }
    }
}
