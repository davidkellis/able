package able.prog;

import java.io.IOException;
import java.util.HashMap;

/** Terminal state is owned by the runtime, shared across loaded packages. */
public final class Terminal {
    private static final HashMap<Integer,byte[]> originals = new HashMap<>();
    private Terminal() {}
    public static boolean isTTY(Object handle) throws IOException {
        return NativeOS.available() && NativeOS.tty0(NativeOS.descriptor(handle));
    }
    public static boolean isRaw(Object handle) throws IOException {
        if (!isTTY(handle)) return false;
        synchronized (originals) { return originals.containsKey(NativeOS.descriptor(handle)); }
    }
    public static void setRaw(Object handle, boolean enabled) throws IOException {
        NativeOS.require();
        int fd = NativeOS.descriptor(handle);
        if (!NativeOS.tty0(fd)) throw new NativeOS.Failure("Unsupported", "not a tty");
        synchronized (originals) {
            if (enabled) {
                if (originals.containsKey(fd)) return;
                byte[] original = NativeOS.termios0(fd);
                NativeOS.raw0(fd);
                originals.put(fd, original);
            } else {
                byte[] original = originals.get(fd);
                if (original != null) { NativeOS.restore0(fd, original); originals.remove(fd); }
            }
        }
    }
    public static int[] size(Object handle) throws IOException {
        NativeOS.require();
        int fd = NativeOS.descriptor(handle);
        if (!NativeOS.tty0(fd)) throw new NativeOS.Failure("Unsupported", "not a tty");
        return NativeOS.size0(fd);
    }
}
