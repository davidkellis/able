import able.prog.Dyn;
import able.prog.DynPackage;
import able.prog.Unit;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.atomic.AtomicReference;

public final class DynamicAbsenceLinkCheck {
    static final DynPackage pkg = Dyn.defPackage("absence.publication");

    static MethodHandle link(String mode, Class<?> result, String name, Class<?>... args) {
        return Dyn.bootstrap(MethodHandles.lookup(), "$able$" + mode,
            MethodType.methodType(result, args), pkg.name, name).dynamicInvoker();
    }

    static void rejected(MethodHandle call, Object... args) throws Throwable {
        try {
            Object value = call.invokeWithArguments(args);
            throw new AssertionError("unexpected value " + value);
        } catch (IllegalStateException expected) {
            if (!mismatch(expected, "incompatible shape")) throw expected;
        }
    }

    public static void main(String[] args) throws Throwable {
        MethodHandle nil = link("call$nil", Object.class, "value");
        MethodHandle unit = link("call$unit", Unit.class, "value");
        MethodHandle format = link("format$str", String.class, "value");
        MethodHandle truth = link("truth$bool", boolean.class, "value");
        MethodHandle nilParameter = link("call$nil$bool", boolean.class, "inspect", Object.class);
        MethodHandle unitParameter = link("call$unit$bool", boolean.class, "inspect", Unit.class);
        String nilSource = "fn value()->nil {nil}\nfn inspect(value:nil)->bool {value==nil}";
        String unitSource = "counter=0_i64\nfn value()->void {counter=counter+1}\n"
            + "fn inspect(value:void)->bool {value!=nil}\nfn count()->i64 {counter}";
        String[] definitions = {nilSource, unitSource,
            "fn value()->bool {false}\nfn inspect(value:bool)->bool {value}",
            "fn value()->i64 {0_i64}", nilSource, unitSource};
        String[] texts = {"nil", "void", "false", "0", "nil", "void"};
        boolean[] truths = {false, true, false, true, false, true};
        CyclicBarrier barrier = new CyclicBarrier(2);
        AtomicReference<Throwable> failure = new AtomicReference<>();
        Thread reader = Thread.startVirtualThread(() -> {
            try {
                for (int phase = 0; phase < definitions.length; phase++) {
                    barrier.await();
                    boolean absent = phase == 0 || phase == 4;
                    boolean empty = phase == 1 || phase == 5;
                    for (int i = 0; i < 5000; i++) {
                        if (!((String)format.invokeExact()).equals(texts[phase])) throw new AssertionError("format");
                        if ((boolean)truth.invokeExact() != truths[phase]) throw new AssertionError("truth");
                        if (absent) {
                            if ((Object)nil.invokeExact() != null) throw new AssertionError("nil result");
                        }
                        if (absent || empty) {
                            if (!(boolean)nilParameter.invokeExact((Object)null)) throw new AssertionError("nil parameter");
                        }
                        if ((Unit)unit.invokeExact() != Unit.INSTANCE) throw new AssertionError("unit identity");
                        if (empty) {
                            if (!(boolean)unitParameter.invokeExact(Unit.INSTANCE)) throw new AssertionError("unit parameter");
                        }
                    }
                    if (!absent) {
                        rejected(nil);
                    }
                    if (!absent && !empty) {
                        rejected(nilParameter, (Object)null);
                    }
                    if (!empty) {
                        rejected(unitParameter, Unit.INSTANCE);
                    }
                    barrier.await();
                }
            } catch (Throwable exc) {
                failure.set(exc);
                barrier.reset();
            }
        });
        for (int phase = 0; phase < definitions.length; phase++) {
            Dyn.define(pkg, definitions[phase]);
            barrier.await();
            barrier.await();
            if (phase == 1 || phase == 5) {
                MethodHandle count = link("call$i64", long.class, "count");
                // The rejected nil consumer invokes the body once after the loop.
                if ((long)count.invokeExact() != 15001) throw new AssertionError("once-only void effects");
            }
        }
        reader.join();
        if (failure.get() != null) throw new AssertionError("absence publication", failure.get());
        System.out.println("dynamic absence link checks passed");
    }

    // An unfitting argument is a MatchError naming the parameter (spec 5.1).
    static boolean mismatch(Throwable failure, String expected) {
        String message = failure.getMessage();
        return message.contains(expected) || failure instanceof able.prog.Dyn.ArgumentMismatch && message.startsWith("Parameter type mismatch");
    }
}
