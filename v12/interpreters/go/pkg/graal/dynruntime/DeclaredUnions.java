package able.prog;

import java.lang.invoke.MethodType;
import java.lang.invoke.SwitchPoint;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * A value of a union that a loaded package declares, in other packages. The
 * value is a plain i32 or String there, so it names the union, and the
 * package's implementations and methods for the union serve it.
 */
public final class DeclaredUnions {
    private DeclaredUnions() {}
    private record Views(SwitchPoint proofs, Map<String, FieldValue> known) {}
    private static final FieldValue NONE = new FieldValue(null, "", 6, false, false, null, null);
    private static volatile Views views = new Views(null, Map.of());
    private static final ThreadLocal<String> converting = new ThreadLocal<>();

    /** The value as one of union, which pkg declares: a package name, or "@dynamic" for the one of caller. */
    public static FieldValue declare(FieldValue value, String pkg, String union, Class<?> caller) {
        if (pkg.equals("@dynamic")) {
            if (!(caller.getClassLoader() instanceof ForeignInterfaces.Context context)) return value;
            pkg = context.ablePackage();
        }
        return value.declaredAs(pkg + "." + union);
    }

    /** A method for the union, by an implementation for an interface of a package in contracts or by `methods`, or null. */
    static FieldValue method(FieldValue receiver, String name, String contracts) {
        return receiver.declared == null ? null : Dyn.unionMethod(receiver.declared, name, contracts);
    }

    /** The value with its view as an interface that its union implements, or null. */
    public static FieldValue view(FieldValue value, String iface) {
        if (value.declared == null) return null;
        Object captured = value.capturedView();
        if (captured != null && captured != value.value) return null; // it has a view already
        String key = value.declared + "\n" + iface, outer = converting.get();
        if (key.equals(outer)) return null; // the package itself asks: it has no implementation
        FieldValue convert = converter(key, value.declared, iface);
        if (convert == NONE) return null;
        converting.set(key);
        try {
            return (FieldValue) OpenCalls.site(DeclaredUnions.class, MethodType.methodType(FieldValue.class, FieldValue.class, FieldValue.class))
                .invokeExact(convert, value);
        } catch (VirtualMachineError fatal) {
            throw fatal;
        } catch (Throwable mismatch) { // All that the function does is the conversion.
            current().known().put(key, NONE);
            return null;
        }
        finally { converting.set(outer); }
    }

    // A later definition can add the implementation that is missing now.
    private static FieldValue converter(String key, String union, String iface) {
        FieldValue known = current().known().get(key);
        if (known != null) return known;
        FieldValue found = Dyn.unionView(union, iface);
        if (found == null) found = NONE;
        current().known().put(key, found);
        return found;
    }

    private static Views current() {
        Views current = views;
        SwitchPoint proofs = Dyn.interfaceProofs();
        return current.proofs() == proofs ? current : (views = new Views(proofs, new ConcurrentHashMap<>()));
    }
}
