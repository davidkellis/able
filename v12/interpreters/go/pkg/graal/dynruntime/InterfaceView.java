package able.prog;

/** Compile-only declaration of the Go-emitted interface-value ABI. Not packaged. */
public interface InterfaceView {
    Object $payload();
    Object $carrier();
    String $typeIdentity();
}
