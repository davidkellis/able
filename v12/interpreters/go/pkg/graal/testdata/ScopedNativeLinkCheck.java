package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

public final class ScopedNativeLinkCheck {
    static long value=10;
    static boolean value$defined;
    public static void $uninitialized(String message) { throw new KernelFailure("UninitializedBindingError",message); }
    static final class Helper {}
    public static void main(String[] arguments) throws Throwable {
        var lookup=MethodHandles.lookup();
        var helper=MethodHandles.privateLookupIn(Helper.class,lookup);
        var missing=ScopedGlobals.bootstrap(helper,"read",MethodType.methodType(long.class),"value","value").dynamicInvoker();
        try { long ignored=(long)missing.invokeExact(); throw new AssertionError("missing owner accepted"); }
        catch (KernelFailure expected) { }
        ScopedGlobals.bind(Helper.class,lookup);
        var read=ScopedGlobals.bootstrap(helper,"read",MethodType.methodType(long.class),"value","value").dynamicInvoker();
        try { long ignored=(long)read.invokeExact(); throw new AssertionError("undefined value read"); }
        catch (KernelFailure expected) { }
        var write=ScopedGlobals.bootstrap(helper,"write",MethodType.methodType(void.class,long.class),"value","value").dynamicInvoker();
        write.invokeExact(17L);
        if (!value$defined || value!=17 || (long)read.invokeExact()!=17) throw new AssertionError("storage split");
        value=23;
        if ((long)read.invokeExact()!=23) throw new AssertionError("owner mutation lost");
        var incompatible=ScopedGlobals.bootstrap(helper,"read",MethodType.methodType(String.class),"value","value").dynamicInvoker();
        try { String ignored=(String)incompatible.invokeExact(); throw new AssertionError("incompatible carrier accepted"); }
        catch (KernelFailure expected) { }
        System.out.println("scoped native linkage checks passed");
    }
}
