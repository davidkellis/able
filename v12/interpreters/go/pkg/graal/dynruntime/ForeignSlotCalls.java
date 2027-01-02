package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.HashMap;

/**
 * Calls of a generic interface method on values whose program did not compile
 * the method for the types of the call.
 */
public final class ForeignSlotCalls {
    private ForeignSlotCalls() {}
    /** A view that stands for one of another program. */
    public interface Bridge { ForeignInterfaces.View $foreign(); }

    private static final MethodHandle resolver, original, matches;
    static {
        try {
            var lookup = MethodHandles.lookup();
            resolver = lookup.findVirtual(Site.class,"resolve",MethodType.methodType(MethodHandle.class,Object.class));
            original = lookup.findStatic(ForeignSlotCalls.class,"original",MethodType.methodType(Object.class,Object.class));
            matches = lookup.findStatic(ForeignSlotCalls.class,"matches",MethodType.methodType(boolean.class,Class.class,Object.class));
        } catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
    }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name, MethodType type, String method, String request, String fallback, Class<?> target) {
        return new Site(type,method,request,fallback,target,caller.lookupClass());
    }

    private static Object original(Object receiver) {
        while (receiver instanceof Bridge bridge) receiver = bridge.$foreign().receiver;
        return receiver;
    }
    private static boolean matches(Class<?> type, Object receiver) { return original(receiver).getClass() == type; }

    private static final class Site extends MutableCallSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final MethodHandle first;
        final String method, request, fallback;
        final Class<?> target, caller;
        final HashMap<Class<?>,MethodHandle> linked = new HashMap<>();
        MethodHandle chain;
        Site(MethodType type, String method, String request, String fallback, Class<?> target, Class<?> caller) {
            super(type);
            this.method = method; this.request = request; this.fallback = fallback; this.target = target; this.caller = caller;
            first = MethodHandles.foldArguments(MethodHandles.exactInvoker(type),resolver.bindTo(this));
            chain = first;
            setTarget(chain);
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            linked.clear();
            chain = first;
            setTarget(chain);
            MutableCallSite.syncAll(new MutableCallSite[] {this});
        }
        MethodHandle resolve(Object receiver) {
            Class<?> type = original(receiver).getClass();
            synchronized (this) {
                MethodHandle known = linked.get(type);
                if (known != null) return known;
            }
            MethodHandle found;
            try { found = link(type); }
            catch (KernelFailure failure) { throw failure; }
            catch (ReflectiveOperationException | RuntimeException | LinkageError failure) {
                throw new KernelFailure("CallError","'"+method+"' cannot be compiled for the types of this call on a value of another package: "+failure.getMessage());
            }
            synchronized (this) {
                boolean added = linked.putIfAbsent(type,found) == null;
                if (added) CallCaches.note(this,type);
                if (added && linked.size() <= 4) {
                    chain = MethodHandles.guardWithTest(MethodHandles.insertArguments(matches,0,type),found,chain);
                    setTarget(chain);
                    MutableCallSite.syncAll(new MutableCallSite[] {this});
                }
            }
            return found;
        }
        private MethodHandle link(Class<?> type) throws ReflectiveOperationException {
            if (!fallback.isEmpty() && ForeignInterfaces.hasDefault(type,fallback))
                return MethodHandles.publicLookup().findStatic(caller,"fallback",type().changeParameterType(0,target)).asType(type());
            return MethodHandles.filterArguments(ForeignInterfaces.slot(type,request,target,caller),0,original).asType(type());
        }
    }
}
