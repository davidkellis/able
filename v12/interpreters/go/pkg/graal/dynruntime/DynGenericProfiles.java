package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Function;
import java.util.function.Consumer;

/** Guard actual semantic types; argument arrays exist only on cold linkage. */
public final class DynGenericProfiles {
    private DynGenericProfiles() {}
    interface Specializer {
        DynGenerics.Target specialize(String request, String arguments, Class<?> caller, List<Class<?>> owners);
    }
    private static final MethodHandle LINK, MATCH;
    static {
        try {
            var lookup = MethodHandles.lookup();
            LINK = lookup.findStatic(DynGenericProfiles.class, "link",
                MethodType.methodType(Object.class, Site.class, Object[].class));
            MATCH = lookup.findStatic(DynGenericProfiles.class, "matches",
                MethodType.methodType(boolean.class, String.class, Class.class, FieldValue.class));
        } catch (ReflectiveOperationException failure) { throw new ExceptionInInitializerError(failure); }
    }

    static MethodHandle target(Specializer template, DynGenerics.Request request,
            MethodType type, Class<?> caller, Function<DynGenerics.Target,MethodHandle> adapt) {
        return callSite(template,request,type,caller,adapt).dynamicInvoker();
    }

    static MethodHandle target(Specializer template, DynGenerics.Request request,
            MethodType type, Class<?> caller, Function<DynGenerics.Target,MethodHandle> adapt,
            Consumer<MethodHandle> publish) {
        return callSite(template,request,type,caller,adapt,publish).dynamicInvoker();
    }

    static MutableCallSite callSite(Specializer template, DynGenerics.Request request,
            MethodType type, Class<?> caller, Function<DynGenerics.Target,MethodHandle> adapt) {
        return callSite(template,request,type,caller,adapt,null);
    }

    private static MutableCallSite callSite(Specializer template, DynGenerics.Request request,
            MethodType type, Class<?> caller, Function<DynGenerics.Target,MethodHandle> adapt,
            Consumer<MethodHandle> publish) {
        for (int position : request.open()) {
            if (position < 0 || position >= type.parameterCount() || type.parameterType(position) != FieldValue.class)
                throw new IllegalStateException("invalid open generic argument context");
        }
        return new Site(template, request, type, caller, adapt, publish);
    }

    private record Shape(String identity, Class<?> owner) {}

    private static final class Site extends MutableCallSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final Specializer template;
        final DynGenerics.Request request;
        final Class<?> caller;
        final Function<DynGenerics.Target,MethodHandle> adapt;
        final Consumer<MethodHandle> publish;
        final MethodHandle fallback;
        int depth;
        Site(Specializer template, DynGenerics.Request request, MethodType type,
                Class<?> caller, Function<DynGenerics.Target,MethodHandle> adapt, Consumer<MethodHandle> publish) {
            super(type);
            this.template = template; this.request = request; this.caller = caller; this.adapt = adapt;
            this.publish = publish;
            fallback = LINK.bindTo(this).asCollector(Object[].class, type.parameterCount()).asType(type);
            setTarget(fallback);
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            depth = 0;
            setTarget(fallback);
            MutableCallSite.syncAll(new MutableCallSite[] {this});
        }

        synchronized void publish(List<Shape> shape, Class<?> owner, MethodHandle target) {
            MethodHandle previous = getTarget();
            if (depth == 8) { previous = fallback; depth = 0; }
            MethodHandle guarded = target;
            for (int i = shape.size()-1; i >= 0; i--) {
                Shape expected = shape.get(i);
                MethodHandle test = MethodHandles.insertArguments(MATCH, 0, expected.identity(), expected.owner());
                test = MethodHandles.permuteArguments(test,
                    MethodType.methodType(boolean.class, type().parameterArray()), request.open().get(i));
                guarded = MethodHandles.guardWithTest(test, guarded, previous);
            }
            setTarget(guarded);
            depth++;
            MutableCallSite.syncAll(new MutableCallSite[] {this});
            var classes = new ArrayList<Object>(shape.stream().map(Shape::owner).toList());
            classes.add(owner);
            CallCaches.note(this, classes.toArray());
            // A containing callable site installs the same guarded native tree.
            // Its hot calls need no second mutable-site invoker.
            if (publish != null) publish.accept(guarded);
        }
    }

    private static boolean matches(String identity, Class<?> owner, FieldValue value) {
        return value.identity.equals(identity) && DynSemanticTypes.owner(value) == owner;
    }

    /**
     * Compiles the template for the types of its open arguments. An argument
     * stays an open value in the callee when its producer recorded no type for
     * it, or when the callee's unit cannot share its class.
     */
    static DynGenerics.Target specialize(Specializer template, String request, List<Integer> open,
            Object[] arguments, Class<?> caller) {
        var typed = new ArrayList<Integer>(open);
        for (;;) {
            var owners = new ArrayList<Class<?>>();
            var context = new StringBuilder("ABLE-JVM-GENERIC-ARGUMENTS-1\n");
            for (int position : open) {
                FieldValue value = (FieldValue) arguments[position];
                owners.add(DynSemanticTypes.owner(value));
                String type = typed.contains(position) ? DynSemanticTypes.describe(value) : null;
                if (type != null) context.append(position).append('\t').append(type).append('\n');
            }
            DynGenerics.Target compiled = template.specialize(request, open.isEmpty() ? "" : context.toString(), caller, owners);
            if (!typed.removeIf(position -> !shares(compiled.owner(), ((FieldValue) arguments[position]).value))) return compiled;
        }
    }

    private static boolean shares(Class<?> unit, Object value) {
        if (!(value instanceof NominalFields)) return true;
        try { return Class.forName(value.getClass().getName(), false, unit.getClassLoader()) == value.getClass(); }
        catch (ClassNotFoundException absent) { return true; }
    }

    private static Object link(Site site, Object[] arguments) throws Throwable {
        var shape = new ArrayList<Shape>();
        for (int position : site.request.open()) {
            FieldValue value = (FieldValue) arguments[position];
            shape.add(new Shape(value.identity, DynSemanticTypes.owner(value)));
        }
        DynGenerics.Target compiled = specialize(site.template, site.request.body(), site.request.open(), arguments, site.caller);
        MethodHandle target = site.adapt.apply(compiled);
        site.publish(shape, compiled.owner(), target);
        MethodHandle invoke = target.asSpreader(Object[].class, arguments.length)
            .asType(MethodType.methodType(Object.class, Object[].class));
        return (Object) invoke.invokeExact(arguments);
    }
}
