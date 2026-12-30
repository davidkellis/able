package able.prog;

/** Java host boundary errors. Compiled against each artifact's Error ABI. */
public final class HostSupport {
    private HostSupport() {}
    public enum Unit { VALUE }
    public static final class Failure extends RuntimeException {
        public Failure(String message) { super(message); }
    }
    public static final class HostError implements Error {
        private final String message;
        public HostError(String message) { this.message = message; }
        public String message() { return message; }
        public Outcome cause() { return new Outcome(); }
    }
    public static Error error(Exception failure) {
        if (failure instanceof Raised raised && raised.value instanceof Error error) return error;
        if (failure instanceof InterruptedException) Thread.currentThread().interrupt();
        String message = failure.getMessage();
        return new HostError(message == null ? failure.getClass().getName() : message);
    }
    /**
     * The failure for a String or array the JVM refuses to make because of its
     * size. A heap that is too small stays an OutOfMemoryError.
     */
    public static Failure tooLarge(OutOfMemoryError failure) {
        if (Sizes.heap(failure)) throw failure;
        return new Failure("a String or an Array is above the size limit: " + failure.getMessage());
    }
    public static java.math.BigInteger unsigned(long bits) {
        return java.math.BigInteger.valueOf(bits >>> 1).shiftLeft(1).or(java.math.BigInteger.valueOf(bits & 1));
    }
    // A Latin-1 String cannot hold a surrogate (see StringStorage).
    public static String string(String value) {
        java.util.Objects.requireNonNull(value, "null host String");
        if (StringStorage.isCompactLatin1(value)) return value;
        for (int i = 0; i < value.length(); i++) {
            char current = value.charAt(i);
            if (Character.isHighSurrogate(current)) {
                if (++i < value.length() && Character.isLowSurrogate(value.charAt(i))) continue;
                throw new Failure("host String contains an unpaired surrogate");
            }
            if (Character.isLowSurrogate(current)) throw new Failure("host String contains an unpaired surrogate");
        }
        return value;
    }
}
