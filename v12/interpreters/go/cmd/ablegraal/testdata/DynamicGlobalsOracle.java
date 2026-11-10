import able.prog.Dyn;
import able.prog.DynGlobals;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.Map;

public final class DynamicGlobalsOracle {
    private static MethodHandle link(String name) {
        return Dyn.bootstrap(MethodHandles.lookup(), "call$str", MethodType.methodType(String.class),
            "globals.guard", name).dynamicInvoker();
    }
    public static void main(String[] args) throws Throwable {
        var pkg = Dyn.defPackage("globals.guard");
        Dyn.define(pkg, "text:String:=\"expected\";fn read()->String {text}");
        MethodHandle read = link("read"), fresh = link("fresh");
        for (int i = 0; i < 20000; i++)
            if (!((String)read.invokeExact()).equals("expected")) throw new AssertionError("warm reader");
        var registry = DynGlobals.class.getDeclaredField("slots");
        registry.setAccessible(true);
        DynGlobals.RefSlot target = null;
        for (Object value : ((Map<?, ?>)registry.get(null)).values())
            if (value instanceof DynGlobals.RefSlot slot && slot.name.equals("text")) target = slot;
        if (target == null) throw new AssertionError("missing global");
        Object original = target.value;
        target.value = new Object();
        Object error = Dyn.tryDefine(pkg, "fn fresh()->String {text}");
        if (!(error instanceof String message) || !message.contains("representation cannot be shared"))
            throw new AssertionError("linkage failure must be a returned dynamic API error: " + error);
        target.value = original;
        if (!((String)read.invokeExact()).equals("expected")) throw new AssertionError("old target changed");
        boolean absent = false;
        try { String ignored = (String)fresh.invokeExact(); }
        catch (IllegalStateException expected) { absent = true; }
        if (!absent) throw new AssertionError("failed definition published a target");
        Dyn.define(pkg, "fn fresh()->String {text}");
        if (!((String)fresh.invokeExact()).equals("expected")) throw new AssertionError("repair failed");
        Dyn.define(pkg, "text=\"changed\"");
        for (int i = 0; i < 20000; i++) {
            if (!((String)read.invokeExact()).equals("changed") || !((String)fresh.invokeExact()).equals("changed"))
                throw new AssertionError("warmed reader retained the initial reference");
        }
        Dyn.define(pkg, "text=\"next\"");
        if (!((String)read.invokeExact()).equals("next") || !((String)fresh.invokeExact()).equals("next"))
            throw new AssertionError("ordinary mutable reader missed a later write");
        System.out.println("dynamic global linkage checks passed");
    }
}
