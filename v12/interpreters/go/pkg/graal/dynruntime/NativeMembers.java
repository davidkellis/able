package able.prog;

/** Guarded reuse of a retained native method's original receiver snapshot. */
public final class NativeMembers {
    private NativeMembers() {}
    public interface Bound {
        Object $nativeReceiver();
        String $nativeMemberName();
    }

    public static FieldValue refresh(FieldValue callee,FieldValue receiver,String name) {
        if (callee.value instanceof Bound bound && bound.$nativeMemberName().equals(name)
            && bound.$nativeReceiver()==receiver.value) {
            // Only compiler-created native methods advertise this pure binding.
            // Scoped functions, stored callbacks and replacement values stay intact.
            return receiver.field(name,false);
        }
        return callee;
    }

    public static FieldValue fail(String message) {
        throw new KernelFailure("CallError",message);
    }
}
