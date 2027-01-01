package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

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
            find(pkg, names[i], caller, new HashSet<>(), true);
        site.setTarget(MethodHandles.empty(site.type()));
        MutableCallSite.syncAll(new MutableCallSite[] {site});
    }

    /** `package.name` of a name that pkg only exports; null for its own names and those nobody has. */
    static String origin(String pkg, String name, Class<?> caller) {
        String found = find(pkg, name, caller, new HashSet<>(), false);
        return found == null || found.equals(pkg + "." + name) ? null : found;
    }

    private static String find(String pkg, String name, Class<?> caller, Set<String> visited, boolean required) {
        List<DynDeclarations.Name> names = Dyn.names(pkg);
        if (names == null) return pkg + "." + name; // the use will tell
        boolean isPrivate = false;
        for (var own : names) {
            if (!own.name().equals(name) || !own.pkg().isEmpty()) continue;
            if (!own.isPrivate()) return pkg + "." + name;
            isPrivate = true;
        }
        if (visited.add(pkg)) for (var export : names) {
            boolean whole = export.name().equals("*");
            if (export.pkg().isEmpty() || !whole && !export.name().equals(name)) continue;
            DynSource.load(caller, export.pkg());
            if (Dyn.findPackage(export.pkg()) == null) continue;
            String found = find(export.pkg(), whole ? name : export.original(), caller, visited, false);
            if (found != null) return found;
        }
        if (required) throw new IllegalStateException("dynimport " + pkg + "." + name + (isPrivate ? " is private to its package" : " is not defined"));
        return null;
    }
}
