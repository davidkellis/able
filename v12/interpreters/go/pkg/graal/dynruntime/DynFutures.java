package able.prog;

import java.nio.charset.StandardCharsets;
import java.util.Base64;

/** Cold validation of a shared handle's complete, canonical payload graph. */
public final class DynFutures {
    private DynFutures() {}

    static boolean compatible(String from, String to, Class<?> caller, Class<?> owner) {
        if (!from.startsWith("future:") && !to.startsWith("future:")) return true;
        if (!from.equals(to) || caller == null || owner == null) return false;
        String[] fields = from.split(":", -1);
        if (fields.length != 3 || !fields[1].matches("[0-9a-f]{64}")) return false;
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
}
