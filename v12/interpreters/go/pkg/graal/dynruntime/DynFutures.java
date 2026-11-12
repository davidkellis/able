package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.charset.StandardCharsets;
import java.util.Base64;

/** Cold validation of a shared handle's complete, canonical payload graph. */
public final class DynFutures {
    private DynFutures() {}

    static boolean compatible(String from, String to, Class<?> caller, Class<?> owner) {
        if (!from.startsWith("future:") && !to.startsWith("future:")) return true;
        if (!from.equals(to) || caller == null || owner == null) return false;
        String[] fields = from.split(":", -1);
        if (fields.length != 4 || !fields[1].matches("[0-9a-f]{64}")) return false;
        try {
            String classes = new String(Base64.getUrlDecoder().decode(fields[2]), StandardCharsets.UTF_8);
            if (classes.isEmpty()) return true;
            for (String name : classes.split(",", -1)) {
                if (!name.startsWith("able.prog.") || Class.forName(name, false, caller.getClassLoader())
                        != Class.forName(name, false, owner.getClassLoader())) return false;
            }
            return true;
        } catch (IllegalArgumentException | ClassNotFoundException | LinkageError exc) {
            return false;
        }
    }

    static String valueTag(String tag) {
        String[] fields = tag.split(":", -1);
        return fields.length == 4 ? fields[3] : "unsupported";
    }

    static MethodHandle observer(String tag, Class<?> caller, Class<?> result) {
        return observer(tag, caller, result, "value");
    }

    static MethodHandle truthObserver(String tag, Class<?> owner) {
        return observer(tag, owner, boolean.class, "truth");
    }

    private static MethodHandle observer(String tag, Class<?> caller, Class<?> result, String method) {
        String[] fields = tag.split(":", -1);
        if (fields.length != 4 || !fields[1].matches("[0-9a-f]{64}") || result == null || caller == null) return null;
        try {
            Class<?> helper = Class.forName("able.prog.FutureArgument_" + fields[1].substring(0, 24), false, caller.getClassLoader());
            return MethodHandles.publicLookup().findStatic(helper, method,
                MethodType.methodType(result, java.util.concurrent.FutureTask.class));
        } catch (ReflectiveOperationException | LinkageError exc) {
            return null;
        }
    }
}
