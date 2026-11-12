package able.prog;

import java.lang.invoke.MethodHandles;

/** A producer-owned generic declaration and its original lexical cells. */
public interface PolyClosure {
    MethodHandles.Lookup $owner();
    Object $capture(int index);
}
