package able.prog;

/** Opaque language primitives. Only host code can reach the wrapped object. */
public final class HostHandles {
    private HostHandles() {}

    public abstract static class Handle {
        public final Object host;
        private Handle(Object host) { this.host = java.util.Objects.requireNonNull(host, "null host handle"); }
        @Override public final int hashCode() { return System.identityHashCode(host); }
        @Override public final boolean equals(Object other) {
            return other != null && other.getClass() == getClass() && ((Handle) other).host == host;
        }
    }
    public static final class IoHandle extends Handle {
        public IoHandle(Object host) { super(host); }
        @Override public String toString() { return "<IoHandle>"; }
    }
    public static final class ProcHandle extends Handle {
        public ProcHandle(Object host) { super(host); }
        @Override public String toString() { return "<ProcHandle>"; }
    }
}
