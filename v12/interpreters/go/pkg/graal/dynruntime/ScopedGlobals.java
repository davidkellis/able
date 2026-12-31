package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/** Native field capabilities for helpers owned by an existing Program class. */
public final class ScopedGlobals {
    private ScopedGlobals() {}

    private static final class Owner {
        MethodHandles.Lookup lookup;
        synchronized void bind(MethodHandles.Lookup value) {
            if (lookup != null && lookup.lookupClass() != value.lookupClass())
                throw new IllegalStateException("scoped helper already has a native owner");
            lookup = value;
        }
        synchronized MethodHandles.Lookup require() {
            if (lookup == null) throw new IllegalStateException("scoped helper has no native owner");
            return lookup;
        }
    }

    // A helper retains its actual owner. No package-name registry keeps old
    // Program loaders alive or aliases two source generations accidentally.
    private static final ClassValue<Owner> owners = new ClassValue<>() {
        protected Owner computeValue(Class<?> helper) { return new Owner(); }
    };

    static void bind(Class<?> helper, MethodHandles.Lookup owner) {
        if (!owner.hasFullPrivilegeAccess())
            throw new IllegalArgumentException("native owner requires a full lookup capability");
        owners.get(helper).bind(owner);
    }

    static MethodHandles.Lookup original(MethodHandles.Lookup caller) {
        Owner owner = owners.get(caller.lookupClass());
        synchronized (owner) { return owner.lookup == null ? caller : owner.lookup; }
    }

    public static MethodHandles.Lookup originalOwner(MethodHandles.Lookup caller) { return original(caller); }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String operation,
            MethodType type, String field, String name) {
        try { return new ConstantCallSite(link(caller,operation,type,field,name)); }
        catch (ReflectiveOperationException | IllegalStateException failure) {
            KernelFailure error = new KernelFailure("CallError","scoped native storage or callable is unavailable: " + name);
            MethodHandle target = MethodHandles.throwException(type.returnType(),KernelFailure.class).bindTo(error);
            return new ConstantCallSite(MethodHandles.dropArguments(target,0,type.parameterList()));
        }
    }

    private record Cell(MethodHandle value, MethodHandle defined, MethodHandle write, MethodHandle mark) {}

    // Source-backed package variables live in native typed namespace cells.
    // Link the original cell field, rather than copying its current value or
    // resolving the package's newest declaration on each access.
    private static Cell cell(MethodHandles.Lookup owner, Class<?> program, String field, Class<?> carrier)
            throws ReflectiveOperationException {
        Class<?> storage = carrier.isPrimitive() ? carrier : Object.class;
        Class<?> kind = carrier == long.class ? DynGlobals.LongSlot.class
            : carrier == float.class ? DynGlobals.FloatSlot.class
            : carrier == double.class ? DynGlobals.DoubleSlot.class
            : carrier == boolean.class ? DynGlobals.BoolSlot.class : DynGlobals.RefSlot.class;
        MethodHandle cell = owner.findStaticGetter(program,field + "$cell",kind);
        var lookup = MethodHandles.publicLookup();
        MethodHandle read = MethodHandles.collectArguments(lookup.findStatic(DynGlobals.class,"read",MethodType.methodType(storage,kind)),0,cell)
            .asType(MethodType.methodType(carrier));
        MethodHandle defined = MethodHandles.collectArguments(lookup.findGetter(kind,"defined",boolean.class),0,cell);
        MethodHandle write = MethodHandles.collectArguments(lookup.findStatic(DynGlobals.class,"write",MethodType.methodType(void.class,kind,storage)),0,cell)
            .asType(MethodType.methodType(void.class,carrier));
        MethodHandle mark = MethodHandles.collectArguments(lookup.findSetter(kind,"defined",boolean.class),0,cell);
        return new Cell(read,defined,write,MethodHandles.insertArguments(mark,0,true));
    }

    private static MethodHandle link(MethodHandles.Lookup caller, String operation,
            MethodType type, String field, String name) throws ReflectiveOperationException {
        MethodHandles.Lookup owner = owners.get(caller.lookupClass()).require();
        Class<?> program = owner.lookupClass();
        MethodHandle target;
        if (operation.equals("read") && type.parameterCount() == 0 && type.returnType() != void.class) {
            Class<?> carrier = type.returnType();
            MethodHandle getter, defined;
            try {
                getter = owner.findStaticGetter(program, field, carrier);
                defined = owner.findStaticGetter(program, field + "$defined", boolean.class);
            } catch (NoSuchFieldException absent) {
                var cell = cell(owner,program,field,carrier);
                getter = cell.value(); defined = cell.defined();
            }
            MethodHandle failure = owner.findStatic(program, "$uninitialized",
                MethodType.methodType(void.class, String.class)).bindTo("Undefined variable '" + name + "': its declaration has not run yet");
            MethodHandle absent = MethodHandles.foldArguments(MethodHandles.empty(type), failure);
            target = MethodHandles.guardWithTest(defined, getter, absent);
        } else if (operation.equals("write") && type.parameterCount() == 1 && type.returnType() == void.class) {
            Class<?> carrier = type.parameterType(0);
            MethodHandle setter, defined;
            try {
                setter = owner.findStaticSetter(program, field, carrier);
                defined = MethodHandles.insertArguments(owner.findStaticSetter(program, field + "$defined", boolean.class),0,true);
                NativeModules.assigned(program, field);
            } catch (NoSuchFieldException absent) {
                var cell = cell(owner,program,field,carrier);
                setter = cell.write(); defined = cell.mark();
            }
            target = MethodHandles.foldArguments(MethodHandles.dropArguments(defined, 0, carrier), setter);
        } else if (operation.equals("call")) {
            target = owner.findStatic(program,field,type);
        } else throw new IllegalArgumentException("invalid native global operation");
        return target;
    }
}
