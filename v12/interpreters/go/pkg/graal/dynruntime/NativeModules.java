package able.prog;

import java.lang.invoke.*;
import java.util.*;
import java.util.concurrent.*;

/** Static module storage capabilities, shared by native dynamic consumers. */
public final class NativeModules {
    private NativeModules() {}
    private record Field(String jvm, String contract) {}
    private static final class Entry {
        final MethodHandles.Lookup owner;
        final Map<String,Field> fields;
        volatile Thread initializing = Thread.currentThread();
        final CompletableFuture<Void> ready = new CompletableFuture<>();
        Entry(MethodHandles.Lookup owner, String layout) {
            this.owner = owner;
            Map<String,Field> parsed = new HashMap<>();
            for (String line : layout.split("\n")) {
                if (line.isEmpty()) continue;
                String[] row = line.split("\t",-1);
                if (row.length != 3 || parsed.putIfAbsent(row[0],new Field(row[1],row[2])) != null)
                    throw new IllegalStateException("invalid static module storage metadata");
            }
            fields = Map.copyOf(parsed);
        }
        void check(Entry other) {
            if (!fields.keySet().equals(other.fields.keySet()))
                throw new IllegalStateException("static module storage declarations changed");
            for (String name : fields.keySet())
                if (!fields.get(name).contract().equals(other.fields.get(name).contract()))
                    throw new IllegalStateException("static module storage contract changed: "+name);
        }
    }
    private static final class Universe {
        final ConcurrentHashMap<String,Entry> modules = new ConcurrentHashMap<>();
        final LinkedLibraries.Registry libraries;
        Universe(Class<?> root) { libraries = new LinkedLibraries.Registry(root); }
    }
    private static final class Ownership {
        Universe universe;
        boolean bound;
        Ownership(Class<?> program) { universe = new Universe(program); }
    }
    // Execution identity is an actual capability. Equal paths or class images
    // do not merge two independently loaded Program roots. ClassValue avoids a
    // process-global strong map that keeps retired executable roots alive.
    private static final ClassValue<Ownership> ownership = new ClassValue<>() {
        protected Ownership computeValue(Class<?> program) { return new Ownership(program); }
    };
    private static Universe universe(Class<?> program) {
        Ownership owner = ownership.get(program);
        synchronized(owner) { return owner.universe; }
    }
    static LinkedLibraries.Registry libraries(Class<?> program) { return universe(program).libraries; }
    static void bind(Class<?> program, Class<?> source) {
        Universe inherited = universe(source);
        Ownership owner = ownership.get(program);
        synchronized(owner) {
            if (owner.universe != inherited && (owner.bound || !owner.universe.modules.isEmpty()))
                throw new IllegalStateException("native module executable already has an owner");
            owner.universe = inherited;
            owner.bound = true;
        }
    }

    public static void initialize(MethodHandles.Lookup owner, String key, String initializer, String layout) throws Throwable {
        var modules = universe(owner.lookupClass()).modules;
        Entry next = new Entry(owner,layout);
        Entry prior = modules.putIfAbsent(key,next);
        if (prior != null) {
            prior.check(next);
            if (prior.initializing != Thread.currentThread()) {
                try { prior.ready.get(); }
                catch (ExecutionException failure) { throw failure.getCause(); }
            }
            return;
        }
        try {
            // No registry lock is held across Able code or spawned callbacks.
            owner.findStatic(owner.lookupClass(),initializer,MethodType.methodType(void.class)).invokeExact();
            next.ready.complete(null);
        } catch (Throwable failure) {
            next.ready.completeExceptionally(failure);
            modules.remove(key,next);
            throw failure;
        } finally { next.initializing = null; }
    }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String operation, MethodType type, String key, String name) {
        try {
            Entry entry = universe(caller.lookupClass()).modules.get(key);
            if (entry == null) throw new IllegalStateException("static module is not initialized");
            Field field = entry.fields.get(name);
            if (field == null) throw new IllegalStateException("static module storage is unavailable");
            MethodHandles.Lookup owner = entry.owner;
            Class<?> program = owner.lookupClass();
            Class<?> carrier = program.getDeclaredField(field.jvm()).getType();
            Class<?> expected = operation.equals("read") ? type.returnType() : type.parameterType(0);
            if (carrier != expected) throw new IllegalStateException("static module representation cannot be shared");
            MethodHandle target;
            if (operation.equals("read")) {
                MethodHandle value = owner.findStaticGetter(program,field.jvm(),carrier);
                MethodHandle defined = owner.findStaticGetter(program,field.jvm()+"$defined",boolean.class);
                MethodHandle failure = owner.findStatic(program,"$uninitialized",MethodType.methodType(void.class,String.class))
                    .bindTo("Undefined variable '"+name+"'");
                MethodHandle absent = MethodHandles.foldArguments(MethodHandles.empty(type),failure);
                target = MethodHandles.guardWithTest(defined,value,absent);
            } else if (operation.equals("write")) {
                MethodHandle setter = owner.findStaticSetter(program,field.jvm(),carrier);
                MethodHandle defined = MethodHandles.insertArguments(owner.findStaticSetter(program,field.jvm()+"$defined",boolean.class),0,true);
                target = MethodHandles.foldArguments(MethodHandles.dropArguments(defined,0,carrier),setter);
            } else throw new IllegalStateException("invalid static module storage operation");
            return new ConstantCallSite(target.asType(type));
        } catch (ReflectiveOperationException | IllegalStateException failure) {
            KernelFailure error = new KernelFailure("CallError",failure.getMessage()+": "+name);
            MethodHandle target = MethodHandles.throwException(type.returnType(),KernelFailure.class).bindTo(error);
            return new ConstantCallSite(MethodHandles.dropArguments(target,0,type.parameterList()));
        }
    }
}
