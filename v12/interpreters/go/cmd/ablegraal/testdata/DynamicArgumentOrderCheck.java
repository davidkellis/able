package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.FutureTask;

public final class DynamicArgumentOrderCheck {
    static String order = "";
    static boolean failFirst = true;
    public static long first(FieldValue raw) {
        order += "first";
        if (failFirst) throw new IllegalStateException("first");
        return 7L;
    }
    public static long body(long first, long second) { throw new AssertionError("body ran"); }
    public static void main(String[] args) throws Throwable {
        MethodHandles.Lookup lookup = MethodHandles.lookup();
        MethodHandle target = lookup.findStatic(DynamicArgumentOrderCheck.class, "body",
            MethodType.methodType(long.class, long.class, long.class));
        MethodHandle first = lookup.findStatic(DynamicArgumentOrderCheck.class, "first",
            MethodType.methodType(long.class, FieldValue.class));
        MethodType site = MethodType.methodType(long.class, FieldValue.class, FutureTask.class);
        String tag = "future:" + "a".repeat(64) + "::i64";
        String mode = "$able$call$encoded$" + tag + "$i64";
        MethodHandle call = DynScalars.adapt(target, "(i64,i64)->i64", site, mode,
            DynamicArgumentOrderCheck.class, DynamicArgumentOrderCheck.class, new MethodHandle[]{first, null});
        if (call == null) throw new AssertionError("valid mixed lanes rejected");
        FutureTask<Long> task = new FutureTask<>(() -> 9L);
        for (boolean failing : new boolean[]{true, false}) {
            failFirst = failing; order = "";
            try {
                long result = (long)call.invokeExact((FieldValue)null, task);
                throw new AssertionError("returned " + result);
            } catch (IllegalStateException expected) {
                String message = failing ? "first" : "second";
                String observations = failing ? "first" : "firstsecond";
                if (!message.equals(expected.getMessage()) || !observations.equals(order))
                    throw new AssertionError(expected.getMessage() + ": " + order);
            }
        }
        if (DynScalars.adapt(target, "(i64,i64)->i64", site, mode,
                DynamicArgumentOrderCheck.class, DynamicArgumentOrderCheck.class, new MethodHandle[]{target, null}) != null)
            throw new AssertionError("invalid projector descriptor accepted");
        if (DynScalars.adapt(target, "(i64,i64)->i64", site, mode,
                DynamicArgumentOrderCheck.class, DynamicArgumentOrderCheck.class, new MethodHandle[]{first}) != null)
            throw new AssertionError("invalid projector arity accepted");
        System.out.println("native argument order checks passed");
    }
}
