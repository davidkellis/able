package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;

/** `dynimport` statements that a running block executes (spec 13.4). */
public final class DynImports {
    private DynImports() {}

    /**
     * The statement fails where it stands when the package or one of its names
     * does not exist, used or not. Once it has succeeded it does nothing more.
     * names is the package, then the names, each on a line of its own.
     */
    public static CallSite bootstrap(MethodHandles.Lookup caller, String callName, MethodType type,
                                     String scope, String names) throws ReflectiveOperationException {
        var site = new MutableCallSite(type);
        MethodHandle first = MethodHandles.lookup().findStatic(DynImports.class, "first", MethodType.methodType(void.class,
            MutableCallSite.class, Class.class, String.class, String[].class));
        site.setTarget(MethodHandles.insertArguments(first, 0, site, caller.lookupClass(), scope, names.split("\n")));
        return site;
    }

    private static void first(MutableCallSite site, Class<?> caller, String scope, String[] names) {
        String pkg = names[0];
        ForeignInterfaces.importPackage(scope, pkg, caller);
        DynSource.load(caller, pkg);
        if (Dyn.findPackage(pkg) == null)
            throw new IllegalStateException("dynimport " + pkg + ": no package has this name");
        for (int i = 1; i < names.length; i++)
            if (!Dyn.declares(pkg, names[i])) throw new IllegalStateException("dynimport " + pkg + "." + names[i] + " is not defined");
        site.setTarget(MethodHandles.empty(site.type()));
        MutableCallSite.syncAll(new MutableCallSite[] {site});
    }
}
