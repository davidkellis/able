package able.prog;

import java.lang.invoke.*;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.concurrent.Callable;

/** Immutable declaration capture, followed by producer-owned call preparation. */
public final class DynSpawns {
    private DynSpawns() {}
    public record Target(String name, MethodHandle body, String declaration, Class<?> owner,
            DynGenerics.Template template, Dyn.Symbol variable) {
        Target(String name, MethodHandle body, String declaration, Class<?> owner, DynGenerics.Template template) {
            this(name, body, declaration, owner, template, null);
        }
    }
    private record Shape(String identity, Class<?> owner) {}
    private static final MethodHandle LINK, SAME, MATCH;
    static {
        try {
            var lookup = MethodHandles.lookup();
            LINK = lookup.findStatic(DynSpawns.class, "link", MethodType.methodType(
                Callable.class, Site.class, Target.class, FieldValue[].class));
            SAME = lookup.findStatic(DynSpawns.class, "same", MethodType.methodType(boolean.class, Target.class, Target.class));
            MATCH = lookup.findStatic(DynSpawns.class, "matches", MethodType.methodType(
                boolean.class, String.class, Class.class, FieldValue.class));
        } catch (ReflectiveOperationException failure) { throw new ExceptionInInitializerError(failure); }
    }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type, String request) {
        if (type.parameterCount() == 0 || type.parameterType(0) != Target.class || type.returnType() != Callable.class
                || Arrays.stream(type.parameterArray()).skip(1).anyMatch(p -> p != FieldValue.class))
            throw new IllegalArgumentException("invalid dynamic spawn site");
        return site(caller.lookupClass(), type, DynGenerics.request(caller.lookupClass(), request), false);
    }

    static CallSite site(Class<?> caller, MethodType type, DynGenerics.Request request, boolean explicit) {
        return new Site(type, caller, request, explicit);
    }

    private static final class Site extends MutableCallSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final Class<?> caller;
        final DynGenerics.Request request;
        final MethodHandle fallback;
        final int arity;
        final boolean explicit;
        int depth;
        Site(MethodType type, Class<?> caller, DynGenerics.Request request, boolean explicit) {
            super(type);
            this.caller = caller; this.request = request; this.explicit=explicit; arity = type.parameterCount()-1;
            fallback = LINK.bindTo(this).asCollector(FieldValue[].class, arity).asType(type);
            setTarget(fallback);
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            depth = 0;
            setTarget(fallback);
            MutableCallSite.syncAll(new MutableCallSite[]{this});
        }
        synchronized void publish(Target selected, List<Shape> shapes, Class<?> owner, MethodHandle factory) {
            MethodHandle previous = depth == 8 ? fallback : getTarget();
            if (depth == 8) depth = 0;
            MethodHandle guarded = MethodHandles.dropArguments(factory, 0, Target.class);
            for (int i = shapes.size()-1; i >= 0; i--) {
                Shape shape = shapes.get(i);
                MethodHandle test = MethodHandles.insertArguments(MATCH, 0, shape.identity(), shape.owner());
                test = MethodHandles.permuteArguments(test, type().changeReturnType(boolean.class), request.open().get(i)+1);
                guarded = MethodHandles.guardWithTest(test, guarded, previous);
            }
            MethodHandle test = SAME.bindTo(selected);
            setTarget(MethodHandles.guardWithTest(test, guarded, previous));
            depth++;
            MutableCallSite.syncAll(new MutableCallSite[]{this});
            var classes = new ArrayList<Object>(shapes.stream().map(Shape::owner).toList());
            classes.add(owner);
            classes.add(selected.template() == null ? selected.owner() : selected.template().source);
            CallCaches.note(this, classes.toArray());
        }
    }

    private static boolean same(Target expected, Target actual) { return expected == actual; }
    private static boolean matches(String identity, Class<?> owner, FieldValue value) {
        return value.identity.equals(identity) && DynSemanticTypes.owner(value) == owner;
    }

    private static Callable<?> link(Site site, Target captured, FieldValue[] arguments) throws Throwable {
        try {
            // A variable's value is called through a function of this arity.
            boolean variable = captured.variable() != null;
            Target selected = variable ? captured.variable().caller(site.arity, site.caller) : captured;
            var shapes = new ArrayList<Shape>();
            MethodHandle body = selected.body();
            String declaration = selected.declaration();
            Class<?> owner = selected.owner();
            String name = selected.name().substring(selected.name().lastIndexOf('.')+1);
            if (selected.template() == null && site.explicit)
                throw new KernelFailure("CallError", "dynimport " + selected.name() + " is not generic");
            if (selected.template() != null) {
                if (site.request == null) throw new KernelFailure("CallError", "retained generic call context is unavailable");
                for (int index : site.request.open())
                    shapes.add(new Shape(arguments[index].identity, DynSemanticTypes.owner(arguments[index])));
                DynGenerics.Target compiled = DynGenericProfiles.specialize(selected.template()::specialize, variable
                        ? DynGenerics.renamed(site.request.body(), selected.template().name)
                        : DynGenerics.forSymbol(site.request.body(), selected.template().name),
                    site.request.open(), arguments, site.caller);
                body = compiled.method(); declaration = compiled.declaration(); owner = compiled.owner();
                name = compiled.entry();
            }
            MethodHandle factory = body == null ? null : DynArguments.prepare(body.type(), declaration, owner, name, site.arity);
            if (factory == null) throw new KernelFailure("CallError", "dynimport " + selected.name() + " has no applicable spawn signature");
            site.publish(captured, shapes, owner, factory);
            return (Callable<?>)factory.asSpreader(FieldValue[].class, site.arity).invokeExact(arguments);
        } catch (IllegalStateException failure) {
            throw new KernelFailure("CallError", failure.getMessage());
        }
    }
}
