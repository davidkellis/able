package able.prog;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/**
 * What the names of loaded packages stand for. Every package is found by its
 * name in `live`, until it is removed (spec 6.10). It then has a space of its
 * own, where its code finds what it was linked to before, and which nothing
 * else refers to: it goes with the package's last class.
 */
final class DynSpace {
    static final DynSpace live = new DynSpace(null, DynGlobals.slots);

    final DynPackage removed;
    final ConcurrentHashMap<String, Dyn.Symbol> symbols = new ConcurrentHashMap<>();
    final ConcurrentHashMap<String, Dyn.ImportContext> imports = new ConcurrentHashMap<>();
    final ConcurrentHashMap<String, DynDeclarationImports.Owner> owners = new ConcurrentHashMap<>();
    /** The functions that only the package's own code can name. */
    final ConcurrentHashMap<String, Dyn.Symbol> locals = new ConcurrentHashMap<>();
    final ConcurrentHashMap<String, Set<String>> localNames = new ConcurrentHashMap<>();
    /** The package variables. */
    final Map<String, DynGlobals.Slot> slots;

    private DynSpace(DynPackage removed, Map<String, DynGlobals.Slot> slots) { this.removed = removed; this.slots = slots; }

    Dyn.Symbol symbol(String name) { return symbols.computeIfAbsent(name, key -> new Dyn.Symbol(key, this)); }
    Dyn.Symbol local(String name) { return locals.computeIfAbsent(name, key -> new Dyn.Symbol(key, this)); }

    /** Where code of this space finds a package. */
    DynSpace of(String pkg) { return removed == null || removed.name.equals(pkg) ? this : live; }

    /** The loaded package that a class belongs to, or null. */
    static DynPackage home(Class<?> type) {
        return type != null && type.getClassLoader() instanceof DynLocals.Context loader ? loader.home() : null;
    }

    static DynSpace of(Class<?> type) {
        DynPackage home = home(type);
        return home == null ? live : home.space;
    }

    /**
     * Where the package pkg is found for a value of this class. pkg declares
     * the class; another package can have made it, `Box T` for its own T, say.
     */
    static DynSpace of(Class<?> type, String pkg) {
        DynPackage home = home(type, pkg);
        return home == null ? live : home.space;
    }
    static DynPackage home(Class<?> type, String pkg) {
        if (type == null || !(type.getClassLoader() instanceof DynLocals.Context loader)) return null;
        if (loader.home() != null && loader.home().name.equals(pkg)) return loader.home();
        for (Class<?> owner : loader.declarationOwners())
            if (home(owner) instanceof DynPackage home && home.name.equals(pkg)) return home;
        return null;
    }

    /** The owners of declarations as a unit of this space sees them. */
    Map<String, DynDeclarationImports.Owner> visibleOwners() {
        if (removed == null) return owners;
        var all = new java.util.HashMap<>(live.owners);
        all.remove(removed.name);
        all.putAll(owners);
        return all;
    }

    static String packageOf(String symbol) { return symbol.substring(0, symbol.lastIndexOf('.')); }

    /**
     * Gives the package a space of its own. The caller holds the package's
     * lock, so that no definition runs. Calls that are being linked meanwhile
     * see it as it was or as removed.
     */
    static void detach(DynPackage pkg, Dyn.ImportContext context) {
        var own = new DynSpace(pkg, new ConcurrentHashMap<>());
        own.imports.put(pkg.name, context);
        if (live.owners.get(pkg.name) instanceof DynDeclarationImports.Owner owner) own.owners.put(pkg.name, owner);
        if (live.localNames.get(pkg.name) instanceof Set<String> names) own.localNames.put(pkg.name, names);
        for (String key : context.globals) if (live.slots.get(key) instanceof DynGlobals.Slot slot) own.slots.put(key, slot);
        copy(pkg.name, live.symbols, own.symbols);
        copy(pkg.name, live.locals, own.locals);
        pkg.space = own;
        live.owners.remove(pkg.name);
        live.localNames.remove(pkg.name);
        live.imports.remove(pkg.name, context);
        context.globals.forEach(live.slots::remove);
        release(pkg, live.symbols, own.symbols, own);
        release(pkg, live.locals, own.locals, own);
    }

    private static void copy(String pkg, Map<String, Dyn.Symbol> from, Map<String, Dyn.Symbol> to) {
        for (var entry : from.entrySet()) if (packageOf(entry.getKey()).equals(pkg)) to.put(entry.getKey(), entry.getValue());
    }

    // The calls of other packages look the name up again, now and whenever it is defined.
    private static void release(DynPackage pkg, Map<String, Dyn.Symbol> from, Map<String, Dyn.Symbol> names, DynSpace own) {
        for (String name : List.copyOf(from.keySet())) {
            if (!packageOf(name).equals(pkg.name)) continue;
            Dyn.Symbol symbol = from.remove(name);
            if (symbol == null) continue;
            names.putIfAbsent(name, symbol);
            var sites = symbol.leave(own);
            if (!sites.isEmpty()) from.computeIfAbsent(name, Dyn.Symbol::new).adopt(sites);
        }
    }

    /** The names below a package's, by the order in which they are removed. */
    static List<String> below(Set<String> names, String pkg) {
        var result = new ArrayList<String>();
        for (String name : names) if (name.startsWith(pkg + ".")) result.add(name);
        result.sort(null);
        return result;
    }
}
