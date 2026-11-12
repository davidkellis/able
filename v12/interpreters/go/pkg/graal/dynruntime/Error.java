package able.prog;

/** Compile-only declaration of the Go-emitted language Error ABI. Not packaged. */
public interface Error {
    String message();
    Outcome cause();
    FieldValue $errorValue();
}
