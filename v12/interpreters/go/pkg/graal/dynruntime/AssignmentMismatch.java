package able.prog;

/** Internal conversion miss, caught only by the assignment that requested it. */
public final class AssignmentMismatch extends RuntimeException {
    public AssignmentMismatch(String message) {
        super(message, null, false, false);
    }
}
