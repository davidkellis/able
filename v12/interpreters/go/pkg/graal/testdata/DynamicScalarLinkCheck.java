import able.prog.Dyn;
import able.prog.DynPackage;
import able.prog.WideInteger;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.atomic.AtomicReference;

public final class DynamicScalarLinkCheck {
    static final DynPackage pkg = Dyn.defPackage("scalar.publication");
    static MethodHandle link(String mode, Class<?> result, String name, Class<?>... args) {
        String callName = mode.equals("call") ? "value" : "$able$" + mode;
        return Dyn.bootstrap(MethodHandles.lookup(), callName, MethodType.methodType(result, args),
            pkg.name, name).dynamicInvoker();
    }
    static void rejected(MethodHandle call, String message) throws Throwable {
        try {
            String result = (String)call.invokeExact("x");
            throw new AssertionError("unexpected value " + result);
        } catch (IllegalStateException expected) {
            if (!mismatch(expected, message)) throw expected;
        }
    }
    static void rejectedLong(MethodHandle call, String message) throws Throwable {
        try {
            long result = (long)call.invokeExact("x");
            throw new AssertionError("unexpected integer " + result);
        } catch (IllegalStateException expected) {
            if (!mismatch(expected, message)) throw expected;
        }
    }
    static void rejectedWide(MethodHandle call) throws Throwable {
        try {
            WideInteger result = (WideInteger)call.invokeExact("x");
            throw new AssertionError("unexpected wide value " + result);
        } catch (IllegalStateException expected) {
            if (!mismatch(expected, "incompatible shape")) throw expected;
        }
    }
    public static void main(String[] args) throws Throwable {
        MethodHandle formatted = link("format", String.class, "value", String.class);
        MethodHandle typed = link("call", String.class, "value", String.class);
        MethodHandle integer = link("call", long.class, "value", String.class);
        MethodHandle narrow = link("call$str$i32", long.class, "value", String.class);
        MethodHandle unsigned = link("call$str$u64", long.class, "value", String.class);
        MethodHandle character = link("call$str$char", long.class, "value", String.class);
        MethodHandle signedWide = link("call$str$i128", WideInteger.class, "value", String.class);
        MethodHandle unsignedWide = link("call$str$u128", WideInteger.class, "value", String.class);
        MethodHandle discarded = link("discard", void.class, "value", String.class);
        rejected(formatted, "is not defined");
        String[] definitions = {
            "fn value(name:String)->String {\"text\"}",
            "fn value(name:String)->i64 {7}",
            "fn value(name:String)->f64 {1.25}",
            "fn value(name:String)->bool {false}",
            "counter:i64:=0\nfn value(name:String)->void {counter=counter+1}\nfn count()->i64 {counter}",
            "fn value(name:String)->i32 {-2147483648_i32}",
            "fn value(name:String)->u64 {18446744073709551615_u64}",
            "fn value(name:String)->char {'😀'}",
            "fn value(name:String)->i128 {-170141183460469231731687303715884105728_i128}",
            "fn value(name:String)->u128 {340282366920938463463374607431768211455_u128}",
            "fn value(name:String)->String {\"restored\"}"
        };
        String[] expected = {"text", "7", "1.25", "false", "void", "-2147483648", "18446744073709551615", "😀", "-170141183460469231731687303715884105728", "340282366920938463463374607431768211455", "restored"};
        CyclicBarrier barrier = new CyclicBarrier(2);
        AtomicReference<Throwable> failure = new AtomicReference<>();
        Thread reader = Thread.startVirtualThread(() -> {
            try {
                for (int phase = 0; phase < definitions.length; phase++) {
                    barrier.await();
                    for (int i = 0; i < 20000; i++) {
                        String result = (String)formatted.invokeExact("x");
                        if (!result.equals(expected[phase])) throw new AssertionError(result);
                        discarded.invokeExact("x");
                    }
                    if (phase == 0 || phase == definitions.length-1) {
                        if (!((String)typed.invokeExact("x")).equals(expected[phase])) throw new AssertionError("typed target");
                    } else {
                        rejected(typed, "incompatible shape");
                    }
                    if (phase == 1 || phase == 5) {
                        long value = (long)integer.invokeExact("x");
                        if (value != (phase == 1 ? 7 : -2147483648L)) throw new AssertionError("integer target");
                    } else {
                        rejectedLong(integer, "incompatible shape");
                    }
                    if (phase == 5) {
                        if ((long)narrow.invokeExact("x") != -2147483648L) throw new AssertionError("narrow target");
                    } else rejectedLong(narrow, "incompatible shape");
                    if (phase == 6) {
                        if ((long)unsigned.invokeExact("x") != -1L) throw new AssertionError("unsigned target");
                    } else rejectedLong(unsigned, "incompatible shape");
                    if (phase == 7) {
                        if ((long)character.invokeExact("x") != 0x1f600L) throw new AssertionError("character target");
                    } else rejectedLong(character, "incompatible shape");
                    if (phase == 1 || phase == 5 || phase == 6 || phase == 8) {
                        WideInteger value = (WideInteger)signedWide.invokeExact("x");
                        if (!WideInteger.format(value, false).equals(expected[phase])) throw new AssertionError("signed wide target");
                    } else rejectedWide(signedWide);
                    if (phase == 6 || phase == 9) {
                        WideInteger value = (WideInteger)unsignedWide.invokeExact("x");
                        if (!WideInteger.format(value, true).equals(expected[phase])) throw new AssertionError("unsigned wide target");
                    } else rejectedWide(unsignedWide);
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
            if (phase == 4) {
                MethodHandle count = link("call", long.class, "count");
                // Seven typed consumers run the body before rejecting its result.
                if ((long)count.invokeExact() != 40007) throw new AssertionError("void effects were cached or duplicated");
            }
        }
        reader.join();
        if (failure.get() != null) throw new AssertionError("cross-thread scalar publication", failure.get());
        Dyn.define(pkg, "fn value(name:String)->u64 {18446744073709551615_u64}");
        if (!((String)formatted.invokeExact("x")).equals("18446744073709551615")) throw new AssertionError("unsigned result");
        rejectedLong(integer, "incompatible shape");
        Dyn.define(pkg, "fn value(name:String)->String {\"recovered\"}");
        if (!((String)formatted.invokeExact("x")).equals("recovered")) throw new AssertionError("recovery");
        System.out.println("dynamic scalar link checks passed");
    }

    // An unfitting argument is a MatchError naming the parameter (spec 5.1).
    static boolean mismatch(Throwable failure, String expected) {
        String message = failure.getMessage();
        return message.contains(expected) || failure instanceof able.prog.Dyn.ArgumentMismatch && message.startsWith("Parameter type mismatch");
    }
}
