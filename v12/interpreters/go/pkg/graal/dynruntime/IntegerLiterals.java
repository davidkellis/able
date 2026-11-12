package able.prog;

/** Contextual integer constants at an unknown dynamic argument boundary. */
public final class IntegerLiterals {
    private IntegerLiterals() {}

    public static FieldValue create(long high, long low, boolean negative, NominalFields owner) {
        return new FieldValue(WideInteger.of(high, low), "", 11, !negative, true, owner, null);
    }

    public static FieldValue adopt(FieldValue raw, String identity, int bits, boolean unsigned, int kind) {
        if (raw.kind != 11) return raw;
        WideInteger value = (WideInteger)raw.value;
        Object converted;
        if (kind == 2) converted = Float.valueOf(WideInteger.toFloat(value, raw.unsigned));
        else if (kind == 3) converted = Double.valueOf(WideInteger.toDouble(value, raw.unsigned));
        else {
            if (unsigned && !raw.unsigned || !unsigned && raw.unsigned && value.high < 0)
                throw range(bits, unsigned);
            if (bits == 128) converted = value;
            else {
                long number = value.low;
                if (raw.unsigned ? value.high != 0 || !unsigned && number < 0
                                 : value.high != -1 || number >= 0)
                    throw range(bits, unsigned);
                if (bits < 64) {
                    long limit = 1L << (unsigned ? bits : bits - 1);
                    if (unsigned ? number < 0 || number >= limit : number < -limit || number >= limit)
                        throw range(bits, unsigned);
                }
                converted = Long.valueOf(number);
            }
        }
        return new FieldValue(converted, identity, kind, unsigned, true, raw.transportOwner(), converted, raw.typeOwner());
    }

    public static FieldValue assign(FieldValue raw, String identity, int bits, boolean unsigned, int kind) {
        // adopt only examines a syntactic constant; no guest code executes here.
        try {
            return adopt(raw, identity, bits, unsigned, kind);
        } catch (KernelFailure failure) {
            throw new AssignmentMismatch(failure.getMessage());
        }
    }

    private static KernelFailure range(int bits, boolean unsigned) {
        return new KernelFailure("TypeError", "integer literal does not fit in " + (unsigned ? "u" : "i") + bits);
    }
}
