package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.Arrays;
import java.util.concurrent.ConcurrentHashMap;

/** Typed targets for already-evaluated runtime callable values. */
public final class OpenCalls {
    private OpenCalls() {}
    public interface Adapted { FieldValue source(); }
    private static final int CACHE_LIMIT = 8;
    private static final MethodHandle LINK, MATCH, APPLY;
    private static final ClassValue<ConcurrentHashMap<Integer,MethodHandle>> TARGETS = new ClassValue<>() {
        protected ConcurrentHashMap<Integer,MethodHandle> computeValue(Class<?> type) {
            return new ConcurrentHashMap<>();
        }
    };
    static {
        try {
            MethodHandles.Lookup lookup = MethodHandles.lookup();
            LINK = lookup.findStatic(OpenCalls.class, "link", MethodType.methodType(
                FieldValue.class, Site.class, FieldValue.class, FieldValue[].class));
            APPLY = lookup.findStatic(OpenCalls.class, "applyOf", MethodType.methodType(FieldValue.class, FieldValue.class));
            MATCH = lookup.findStatic(OpenCalls.class, "matches", MethodType.methodType(
                boolean.class, Object.class, FieldValue.class));
        } catch (ReflectiveOperationException failure) {
            throw new ExceptionInInitializerError(failure);
        }
    }

    public static CallSite bootstrap(MethodHandles.Lookup lookup, String name, MethodType type) {
        return bootstrap(lookup,name,type,null);
    }

    public static CallSite bootstrap(MethodHandles.Lookup lookup, String name, MethodType type, String request) {
        if (type.parameterCount() == 0 || type.returnType() != FieldValue.class
            || Arrays.stream(type.parameterArray()).anyMatch(p -> p != FieldValue.class))
            throw new IllegalArgumentException("invalid open callable site");
        return new Site(type,lookup.lookupClass(),DynGenerics.request(lookup.lookupClass(),request),name.equals("callGeneric"));
    }

    /** An invoker for calls with this many open arguments, for code of owner's program. */
    static MethodHandle site(Class<?> owner, MethodType type) {
        return new Site(type,owner,DynReferences.openRequest(type.parameterCount()-1),false).dynamicInvoker();
    }

    private static final class Site extends MutableCallSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final MethodHandle fallback;
        final int arity;
        final Class<?> caller;
        final DynGenerics.Request request;
        final boolean explicit;
        int depth;
        private MethodHandle methods;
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
        /** Calls of the methods that this site found. */
        synchronized MethodHandle own() {
            if (methods == null) methods = new Site(type(),caller,request == null ? DynReferences.openRequest(arity) : request,explicit).dynamicInvoker();
            return methods;
        }
        synchronized void publish(FieldValue callee, Object key, MethodHandle target) {
            MethodHandle previous = getTarget();
            if (depth == CACHE_LIMIT) { previous = fallback; depth = 0; }
            MethodHandle test = MATCH.bindTo(key);
            setTarget(MethodHandles.guardWithTest(test, target,previous));
            depth++;
            MutableCallSite.syncAll(new MutableCallSite[]{this});
            CallCaches.note(this,DynReferences.classes(callee));
        }
    }

    private static boolean matches(Object expected, FieldValue callee) {
        return DynReferences.matchesKey(expected,callee);
    }

    /** Whether a value that is no function can be called with this many arguments (spec 7.4.4). */
    public static boolean hasApply(FieldValue value, int arity) {
        FieldValue.ValueView view = value.operations();
        if (!(value.value instanceof NominalFields) || DynReferences.isReference(value)) return false;
        return view != null && view.callTarget(arity) != null || applyOf(value) != null;
    }

    private static FieldValue applyOf(FieldValue value) { return DynReferences.declaredMethod(value,"apply"); }

    private static FieldValue link(Site site, FieldValue callee, FieldValue[] arguments) throws Throwable {
        FieldValue.ValueView view = callee.operations();
        boolean reference = DynReferences.isReference(callee);
        boolean polymorphic = PolyCalls.isCallable(callee);
        if (site.explicit && !reference && !polymorphic)
            throw new KernelFailure("CallError", "runtime callable is not generic");
        Object key = DynReferences.callKey(callee);
        MethodHandle target = polymorphic ? PolyCalls.target(site.caller,site.type(),site.request,false,callee,
                next -> site.publish(callee,key,next))
            : reference ? DynReferences.targetForValue(site.caller,site.type(),site.request,site.explicit,false,callee)
            : view == null ? null : view.callTarget(site.arity);
        if (target == null) {
            // A value that is no function is called through its method `apply`.
            FieldValue method = callee.value == null ? null : applyOf(callee);
            if (method != null) {
                site.publish(callee,key,MethodHandles.filterArguments(site.own(),0,APPLY));
                return (FieldValue)site.own().asSpreader(FieldValue[].class,site.arity).invokeExact(method,arguments);
            }
            throw new KernelFailure("CallError", FieldValue.mismatch(callee.value == null ? "nil is not callable" : "runtime value has no applicable callable signature", callee, null));
        }
        if (!target.type().equals(site.type()))
            throw new KernelFailure("CallError", "invalid producer callable target");
        site.publish(callee,key,target);
        return (FieldValue)target.asSpreader(FieldValue[].class,site.arity).invokeExact(callee,arguments);
    }

    private static final ClassValue<Boolean> CALLABLE = new ClassValue<>() {
        protected Boolean computeValue(Class<?> view) {
            try {
                return view.getMethod("callTarget",int.class).getDeclaringClass() != FieldValue.ValueView.class;
            } catch (NoSuchMethodException broken) {
                throw new AssertionError(broken);
            }
        }
    };

    /** The stored field a call `receiver.name(...)` uses, or null: a field that
     *  is not callable takes no part in a call (spec 9.4). */
    public static FieldValue calledField(FieldValue receiver, String name) {
        FieldValue field = receiver.storedField(name);
        if (field == null) return null;
        FieldValue.ValueView view = field.operations();
        return view != null && CALLABLE.get(view.getClass()) || DynReferences.isReference(field) || PolyCalls.isCallable(field)
            ? field : null;
    }

    // Lookup happens on cold linkage. The hot target is an exact typed bridge.
    public static MethodHandle target(Class<?> owner, int arity, int minimum, int maximum) {
        if (arity < minimum || arity > maximum) return null;
        return TARGETS.get(owner).computeIfAbsent(arity,n -> {
            Class<?>[] params = new Class<?>[n+1];
            Arrays.fill(params,FieldValue.class);
            try {
                return MethodHandles.publicLookup().findStatic(owner,"call$"+n,
                    MethodType.methodType(FieldValue.class,params));
            } catch (ReflectiveOperationException failure) {
                throw new KernelFailure("CallError", "producer callable target is unavailable");
            }
        });
    }
}
