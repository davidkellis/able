package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.util.IdentityHashMap;

/** Cache only an already captured choice; ambient proof selection stays cold. */
public final class ForeignInterfaceAdapters {
    private static final MethodHandle resolver;
    private static final MethodHandle matches;
    private static final MethodHandle captured;
    private static final MethodHandle proofResolver;
    static {
        try {
            var lookup = MethodHandles.lookup();
            resolver = lookup.findVirtual(Site.class, "resolve", MethodType.methodType(ForeignInterfaces.Selection.class, FieldValue.class));
            matches = lookup.findStatic(ForeignInterfaceAdapters.class, "matches", MethodType.methodType(boolean.class, Class.class, FieldValue.class));
            captured = lookup.findStatic(ForeignInterfaceAdapters.class, "captured", MethodType.methodType(ForeignInterfaces.Selection.class, ForeignInterfaces.View.class, FieldValue.class));
            proofResolver = lookup.findVirtual(ProofSite.class, "resolve", MethodType.methodType(boolean.class, FieldValue.class));
        } catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
    }
    private ForeignInterfaceAdapters() {}

    public static CallSite bootstrap(MethodHandles.Lookup lookup, String name, MethodType type,
                                     String identity, String scope, String slots, Class<?> target, Class<?> caller) {
        Site site = new Site(identity, scope, slots, target, caller);
        if (!site.site.type().equals(type)) throw new IllegalArgumentException("invalid foreign adaptation signature");
        return site.site;
    }

    public static CallSite bootstrapCaptured(MethodHandles.Lookup lookup, String name, MethodType type, String identity) {
        ProofSite site = new ProofSite(identity);
        if (!site.site.type().equals(type)) throw new IllegalArgumentException("invalid captured proof signature");
        return site.site;
    }

    private static boolean matches(Class<?> source, FieldValue value) {
        Object receiver = value.capturedView();
        return receiver == null ? source == null : receiver.getClass() == source;
    }

    private static ForeignInterfaces.Selection captured(ForeignInterfaces.View template, FieldValue value) {
        return new ForeignInterfaces.Selection(template.withReceiver(value.capturedView()), null);
    }

    // Captured conformance is immutable class metadata. Neither a newly visible
    // impl nor a package replacement can change it for an existing view class.
    private static final class ProofSite implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final MutableCallSite site;
        final String identity;
        final IdentityHashMap<Class<?>, Boolean> linked = new IdentityHashMap<>();
        volatile int count;
        ProofSite(String identity) {
            this.identity = identity;
            site = new MutableCallSite(proofResolver.bindTo(this));
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            linked.clear();
            count = 0;
            site.setTarget(proofResolver.bindTo(this));
            MutableCallSite.syncAll(new MutableCallSite[] {site});
        }
        boolean resolve(FieldValue value) {
            boolean present = ForeignInterfaces.captures(value, identity);
            if (count >= 4) return present;
            Object receiver = value.capturedView();
            Class<?> source = receiver == null ? null : receiver.getClass();
            synchronized (this) {
                if (count >= 4 || linked.containsKey(source)) return present;
                MethodHandle result = MethodHandles.dropArguments(MethodHandles.constant(boolean.class, present), 0, FieldValue.class);
                MethodHandle test = MethodHandles.insertArguments(matches, 0, (Object) source);
                site.setTarget(MethodHandles.guardWithTest(test, result, site.getTarget()));
                linked.put(source, present);
                count = linked.size();
                CallCaches.note(this, source);
                MutableCallSite.syncAll(new MutableCallSite[] {site});
            }
            return present;
        }
    }

    private static final class Site implements CallCaches.Cache {
        final CallCaches.Met met = new CallCaches.Met();
        final MutableCallSite site;
        final String identity;
        final String scope;
        final String slots;
        final Class<?> target;
        final Class<?> caller;
        final IdentityHashMap<Class<?>, MethodHandle> linked = new IdentityHashMap<>();
        volatile int count;

        Site(String identity, String scope, String slots, Class<?> target, Class<?> caller) {
            this.identity = identity;
            this.scope = scope;
            this.slots = slots;
            this.target = target;
            this.caller = caller;
            site = new MutableCallSite(resolver.bindTo(this));
        }
        public CallCaches.Met met() { return met; }
        public synchronized void forget() {
            linked.clear();
            count = 0;
            site.setTarget(resolver.bindTo(this));
            MutableCallSite.syncAll(new MutableCallSite[] {site});
        }

        ForeignInterfaces.Selection resolve(FieldValue value) {
            ForeignInterfaces.Selection selection = ForeignInterfaces.select(value, identity, scope, slots, target, caller);
            Object receiver = value.capturedView();
            // A newly selected ambient impl may change with imports/publication.
            // Cache only the branch that retained this exact captured view.
            if (count >= 4 || receiver == null || selection.view == null || selection.view.receiver != receiver) return selection;
            synchronized (this) {
                Class<?> source = receiver.getClass();
                if (count >= 4 || linked.containsKey(source)) return selection;
                // Retain its dictionary, never the first mutable receiver.
                ForeignInterfaces.View template = selection.view.withReceiver(null);
                MethodHandle fast = MethodHandles.insertArguments(captured, 0, template);
                MethodHandle test = MethodHandles.insertArguments(matches, 0, source);
                site.setTarget(MethodHandles.guardWithTest(test, fast, site.getTarget()));
                linked.put(source, fast);
                count = linked.size();
                CallCaches.note(this, source);
                MutableCallSite.syncAll(new MutableCallSite[] {site});
            }
            return selection;
        }
    }
}
