package able.prog;

/** What every union class is: a value of one of its members. */
public interface UnionView {
    /** The value held, numbers as objects. */
    Object $held();
}
