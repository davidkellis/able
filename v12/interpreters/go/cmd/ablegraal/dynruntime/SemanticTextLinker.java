package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/** Links a producer-owned formatter once, without a hot registry lookup. */
public final class SemanticTextLinker {
    private SemanticTextLinker() {}

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name,
                                     MethodType type, String provider) throws Throwable {
        if (type.parameterCount() != 0 || type.returnType() != FieldValue.TextView.class)
            throw new IllegalArgumentException("invalid semantic formatter site");
        Class<?> owner = Class.forName(provider.replace('/', '.'), true,
                                       caller.lookupClass().getClassLoader());
        FieldValue.TextView formatter = (FieldValue.TextView)caller.findStaticGetter(
            owner, "INSTANCE", owner).invoke();
        return new ConstantCallSite(MethodHandles.constant(FieldValue.TextView.class, formatter));
    }
}
