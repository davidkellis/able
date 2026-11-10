package able.prog;

/** Compiler-generated projections of nominal fields; no reflective lookup. */
public interface NominalFields {
    FieldValue $field(String name);
    default FieldValue $assignField(String name, FieldValue value) { return null; }
    int $arity();
    String $fieldText(Object value);
}
