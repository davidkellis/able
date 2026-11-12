package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;

/** Stable absence checks disappear from known-value adaptation until publication changes. */
public final class InterfaceProofSites {
    private static final MethodHandle resolver;
    static {
        try { resolver = MethodHandles.lookup().findVirtual(Site.class, "resolve", MethodType.methodType(boolean.class)); }
        catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
    }
    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type,
                                     Class<?> actual, String identity, String scope) {
        return new Site(caller.lookupClass(), actual, identity, scope).site;
    }
    private static final class Site {
        final MutableCallSite site = new MutableCallSite(MethodType.methodType(boolean.class));
        final Class<?> caller, actual;
        final String identity, scope;
        final MethodHandle relink;
        Site(Class<?> caller, Class<?> actual, String identity, String scope) {
            this.caller = caller; this.actual = actual; this.identity = identity; this.scope = scope;
            relink = resolver.bindTo(this);
            site.setTarget(relink);
        }
        synchronized boolean resolve() {
            for (;;) {
                var assumption = Dyn.interfaceProofs();
                boolean present = ForeignInterfaces.hasSupplementalProof(actual, identity, scope, caller);
                if (assumption.hasBeenInvalidated()) continue;
                site.setTarget(assumption.guardWithTest(MethodHandles.constant(boolean.class, present), relink));
                MutableCallSite.syncAll(new MutableCallSite[] {site});
                return present;
            }
        }
    }
}
