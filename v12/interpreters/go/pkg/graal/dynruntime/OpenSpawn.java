package able.prog;

import java.lang.invoke.*;
import java.util.Arrays;
import java.util.concurrent.Callable;
import java.util.concurrent.ConcurrentHashMap;

/** Producer-owned preparation of open calls; no user body runs here. */
public final class OpenSpawn {
    private OpenSpawn() {}
    /** Implemented only by compiler-proved closed, pure, bounded lambda bodies. */
    public interface PureFunction {}
    /** The compiler checked the complete captured body and excluded live calls. */
    public interface PureCallable extends Callable<Object> {}
    private static final int CACHE_LIMIT = 8;
    private static final MethodHandle LINK, MATCH;
    private static final ClassValue<ConcurrentHashMap<Integer,MethodHandle>> TARGETS = new ClassValue<>() {
        protected ConcurrentHashMap<Integer,MethodHandle> computeValue(Class<?> owner) {
            return new ConcurrentHashMap<>();
        }
    };
    static {
        try {
            var lookup = MethodHandles.lookup();
            LINK = lookup.findStatic(OpenSpawn.class, "link", MethodType.methodType(
                Callable.class, Site.class, FieldValue.class, FieldValue[].class));
            MATCH = lookup.findStatic(OpenSpawn.class, "matches", MethodType.methodType(
                boolean.class, Object.class, FieldValue.class));
        } catch (ReflectiveOperationException failure) {
            throw new ExceptionInInitializerError(failure);
        }
    }

    public static CallSite bootstrap(MethodHandles.Lookup lookup, String name, MethodType type) {
        return bootstrap(lookup,name,type,null);
    }
    public static CallSite bootstrap(MethodHandles.Lookup lookup, String name, MethodType type, String request) {
        if (type.parameterCount() == 0 || type.returnType() != Callable.class
                || Arrays.stream(type.parameterArray()).anyMatch(p -> p != FieldValue.class))
            throw new IllegalArgumentException("invalid open spawn site");
        return new Site(type,lookup.lookupClass(),DynGenerics.request(lookup.lookupClass(),request),name.equals("prepareGeneric"));
    }

    private static final class Site extends MutableCallSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final MethodHandle fallback;
        final int arity;
        final Class<?> caller;
        final DynGenerics.Request request;
        final boolean explicit;
        int depth;
        Site(MethodType type, Class<?> caller, DynGenerics.Request request, boolean explicit) {
            super(type);
            this.caller=caller;this.request=request;this.explicit=explicit;
            arity = type.parameterCount()-1;
            fallback = LINK.bindTo(this).asCollector(FieldValue[].class, arity).asType(type);
            setTarget(fallback);
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            depth = 0;
            setTarget(fallback);
            MutableCallSite.syncAll(new MutableCallSite[]{this});
        }
        synchronized void publish(FieldValue callee, Object key, MethodHandle target) {
            MethodHandle previous = getTarget();
            if (depth == CACHE_LIMIT) { previous = fallback; depth = 0; }
            setTarget(MethodHandles.guardWithTest(MATCH.bindTo(key),
                target,previous));
            depth++;
            MutableCallSite.syncAll(new MutableCallSite[]{this});
            CallCaches.note(this,DynReferences.classes(callee));
        }
    }

    private static boolean matches(Object expected, FieldValue callee) {
        return DynReferences.matchesKey(expected,callee);
    }

    private static Callable<?> link(Site site, FieldValue callee, FieldValue[] arguments) throws Throwable {
        FieldValue.ValueView view = callee.operations();
        boolean reference = DynReferences.isReference(callee);
        boolean polymorphic = PolyCalls.isCallable(callee);
        if (site.explicit && !reference && !polymorphic)
            throw new KernelFailure("CallError","runtime callable is not generic");
        Object key = DynReferences.callKey(callee);
        MethodHandle target = polymorphic ? PolyCalls.target(site.caller,site.type(),site.request,true,callee,
                next -> site.publish(callee,key,next))
            : reference ? DynReferences.targetForValue(site.caller,site.type(),site.request,site.explicit,true,callee)
            : view == null ? null : view.prepareTarget(site.arity);
        if (target == null || !target.type().equals(site.type()))
            throw new KernelFailure("CallError", "runtime value has no applicable spawn signature");
        site.publish(callee,key,target);
        return (Callable<?>)target.asSpreader(FieldValue[].class,site.arity).invokeExact(callee,arguments);
    }

    public static MethodHandle target(Class<?> owner, int arity, int maximum) {
        if (arity < 0 || arity > maximum) return null;
        return TARGETS.get(owner).computeIfAbsent(arity,n -> {
            Class<?>[] parameters = new Class<?>[n+1];
            Arrays.fill(parameters,FieldValue.class);
            try {
                return MethodHandles.publicLookup().findStatic(owner,"prepare$"+n,
                    MethodType.methodType(Callable.class,parameters));
            } catch (ReflectiveOperationException failure) {
                throw new KernelFailure("CallError", "producer spawn preparation is unavailable");
            }
        });
    }

    public static Callable<?> result(FieldValue value) { return new PurePrepared(value,null); }
    public static Callable<?> deferred(FieldValue thunk) {
        return deferred(thunk,null);
    }
    public static Callable<?> deferred(FieldValue thunk, Object source) {
        FieldValue.ValueView view = thunk.operations();
        MethodHandle target = view == null ? null : view.callTarget(0);
        if (target == null || !target.type().equals(MethodType.methodType(FieldValue.class,FieldValue.class)))
            throw new KernelFailure("CallError", "invalid prepared spawn body");
        return source instanceof PureFunction ? new PurePrepared(thunk,target) : new Prepared(thunk,target);
    }

    private static final class PurePrepared extends Prepared implements PureCallable {
        PurePrepared(FieldValue value, MethodHandle target) { super(value,target); }
    }
    private static class Prepared implements Callable<Object> {
        final FieldValue value;
        final MethodHandle target;
        Prepared(FieldValue value, MethodHandle target) { this.value=value; this.target=target; }
        public Object call() {
            if (target == null) return value.asOutcome();
            // The task resolved to this value; an inner Future remains a handle.
            try { return ((FieldValue)target.invokeExact(value)).asOutcome(); }
            catch (Throwable failure) { throw unchecked(failure); }
        }
    }
    @SuppressWarnings("unchecked")
    private static <E extends Throwable> RuntimeException unchecked(Throwable failure) throws E {
        throw (E)failure;
    }
}
