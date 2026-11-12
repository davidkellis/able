package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.IdentityHashMap;

/** Bounded dictionary guards expose stable foreign method targets to the JIT. */
public final class ForeignInterfaceCalls {
    private static final MethodHandle resolver;
    private static final MethodHandle matches;
    static {
        try {
            var lookup = MethodHandles.lookup();
            resolver = lookup.findVirtual(Site.class, "resolve", MethodType.methodType(MethodHandle.class, ForeignInterfaces.View.class));
            matches = lookup.findStatic(ForeignInterfaceCalls.class, "matches", MethodType.methodType(boolean.class, Object.class, ForeignInterfaces.View.class));
        } catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
    }
    private ForeignInterfaceCalls() {}

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type) {
        int slot = Integer.parseInt(name.substring(name.lastIndexOf('$') + 1));
        return new Site(type, slot).site;
    }

    private static boolean matches(Object dictionary, ForeignInterfaces.View value) {
        return value.dictionary() == dictionary;
    }

    private static final class Site {
        final MutableCallSite site;
        final int slot;
        final IdentityHashMap<Object, MethodHandle> linked = new IdentityHashMap<>();
        volatile int count;
        Site(MethodType type, int slot) {
            this.slot = slot;
            MethodHandle fetch = resolver.bindTo(this);
            site = new MutableCallSite(MethodHandles.foldArguments(MethodHandles.exactInvoker(type), fetch));
        }
        MethodHandle resolve(ForeignInterfaces.View value) {
            MethodHandle target = value.invoker(slot);
            if (count >= 4) return target;
            synchronized (this) {
                Object dictionary = value.dictionary();
                MethodHandle known = linked.get(dictionary);
                if (known != null) return known;
                if (count >= 4) return target;
                MethodHandle test = MethodHandles.insertArguments(matches, 0, dictionary);
                site.setTarget(MethodHandles.guardWithTest(test, target, site.getTarget()));
                linked.put(dictionary, target);
                count = linked.size();
                MutableCallSite.syncAll(new MutableCallSite[] {site});
                return target;
            }
        }
    }
}
