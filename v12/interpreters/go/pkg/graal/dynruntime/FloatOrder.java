package able.prog;

/** The kernel's `Ord` for floats: NaN last and equal to itself, -0.0 equal to 0.0. */
public final class FloatOrder {
    private FloatOrder() {}
    public static int compare(double a, double b) {
        if (a < b) return -1;
        if (a > b) return 1;
        return Boolean.compare(a != a, b != b);
    }
}
