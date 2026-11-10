package able.prog;

/** Host failure converted to the canonical Able error at a kernel boundary. */
public class KernelFailure extends RuntimeException {
    public final String type;
    public KernelFailure(String type, String message) {
        super(message);
        this.type = type;
    }
}
