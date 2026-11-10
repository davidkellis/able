import able.prog.CallProfiles;
import able.prog.Dyn;
import java.lang.invoke.*;
import java.lang.reflect.Modifier;
import java.util.concurrent.atomic.AtomicReference;

public final class CallProfileCheck {
    private static final ThreadLocal<Long> local = new ThreadLocal<>();
    private static long context(long n) { return local.get() + n; }
    private static void require(boolean value) { if (!value) throw new AssertionError(); }
    private static MethodHandle link(Class<?> program, String name, Class<?> result) throws Exception {
        return MethodHandles.publicLookup().findStatic(program, name, MethodType.methodType(result, long.class));
    }
    public static void main(String[] args) throws Throwable {
        Class<?> program = Class.forName("able.prog.Program");
        MethodHandles.publicLookup().findStatic(program, "$initialize", MethodType.methodType(void.class)).invokeExact();
        MethodHandle touch = link(program, "touch", long.class);
        for (int i=1; i<=2300; i++) require((long)touch.invokeExact(5L) == 5+i);
        require((long)touch.invokeExact(6L) == 2307);
        require((long)touch.invokeExact(7L) == 2309);
        MethodHandle unit = link(program, "unit", void.class);
        for (int i=0; i<80; i++) unit.invokeExact(9L);
        MethodHandle count = MethodHandles.publicLookup().findStatic(program, "count", MethodType.methodType(long.class));
        require((long)count.invokeExact() == 2382);
        MethodHandle paired = link(program, "paired", long.class);
        for (int i=0; i<2300; i++) require((long)paired.invokeExact(5L) == 10);
        require((long)paired.invokeExact(6L) == 15);
        require((long)paired.invokeExact(7L) == 21);

        MethodHandle fresh = MethodHandles.publicLookup().unreflect(program.getMethod("fresh", long.class))
            .asType(MethodType.methodType(Object.class,long.class));
        Object previous = null;
        for (int i=0; i<2300; i++) {
            Object value = (Object)fresh.invokeExact(5L);
            require(value != previous && value.getClass().getField("value").getLong(value) == 5);
            previous = value;
        }
        MethodHandle optional = MethodHandles.publicLookup().unreflect(program.getMethod("optional", long.class))
            .asType(MethodType.methodType(Object.class,long.class));
        MethodHandle bool = link(program,"boolean",boolean.class);
        MethodHandle single = link(program,"single",float.class);
        MethodHandle wide = link(program,"double",double.class);
        MethodHandle overflow = link(program,"overflow",long.class);
        MethodHandle recursive = link(program,"recursive",long.class);
        MethodHandle switching = link(program,"switch_value",long.class);
        MethodHandle protectedBody = link(program,"protected",long.class);
        MethodHandle closure = link(program,"closure",long.class);
        for (int i=0; i<100; i++) {
            Object value = (Object)optional.invokeExact(5L);
            require(((Number)value.getClass().getField("value").get(value)).longValue() == 5);
            require((boolean)bool.invokeExact(5L));
            require((float)single.invokeExact(5L) == 5.0f);
            require((double)wide.invokeExact(5L) == 5.0);
            require((long)recursive.invokeExact(4L) == 4);
            require((long)switching.invokeExact(5L) == 15);
            require((long)protectedBody.invokeExact(Long.MAX_VALUE) == -3);
            require((long)closure.invokeExact(5L) == 5);
            try { long ignored = (long)overflow.invokeExact(Long.MAX_VALUE); throw new AssertionError(); }
            catch (ArithmeticException expected) {}
        }
        require(!(boolean)bool.invokeExact(0L));
        require((float)single.invokeExact(-7L) == -7.0f);
        require((double)wide.invokeExact(-7L) == -7.0);
        require((long)overflow.invokeExact(7L) == 8);
        require((long)switching.invokeExact(14L) == 99);
        require((long)protectedBody.invokeExact(7L) == 8);
        require((long)closure.invokeExact(7L) == 7);
        for (var method : program.getMethods()) require(!method.getName().startsWith("$profileBody$"));
        for (var method : program.getDeclaredMethods())
            if (method.getName().startsWith("$profileBody$")) require(method.isSynthetic() && !Modifier.isPublic(method.getModifiers()) && !Modifier.isProtected(method.getModifiers()));

        // Stable argument, different thread-local context: every body runs in
        // its caller's thread. An argument cache must never become a value cache.
        MethodHandle body = MethodHandles.lookup().findStatic(CallProfileCheck.class,"context",MethodType.methodType(long.class,long.class));
        CallSite site = CallProfiles.bootstrap(MethodHandles.lookup(),"test",body.type(),body);
        MethodHandle initial = site.getTarget();
        MethodHandle contextual = site.dynamicInvoker();
        local.set(11L);
        // A single layout links directly after its stable-argument prefix.
        for (int i=0; i<40; i++) require((long)contextual.invokeExact(5L) == 16);
        require(site.getTarget() != initial && site.getTarget() != body);
        CallSite layouts = CallProfiles.bootstrap(MethodHandles.lookup(),"layouts",body.type(),body,1);
        MethodHandle comparing = layouts.getTarget(), adaptive = layouts.dynamicInvoker();
        for (int i=0; i<40; i++) require((long)adaptive.invokeExact(5L) == 16);
        require(layouts.getTarget() == comparing);
        for (int i=40; i<2300; i++) require((long)adaptive.invokeExact(5L) == 16);
        require(layouts.getTarget() != comparing && layouts.getTarget() != body);
        for (int invalid : new int[] {-1,2}) {
            try {
                CallProfiles.bootstrap(MethodHandles.lookup(),"invalid",body.type(),body,invalid);
                throw new AssertionError("accepted an invalid loop-layout capability");
            } catch (IllegalArgumentException expected) {}
        }
        MethodHandle echo = link(program,"echo",long.class);
        AtomicReference<Throwable> failed = new AtomicReference<>();
        Thread[] threads = new Thread[16];
        for (int t=0; t<threads.length; t++) {
            final long number = t;
            threads[t] = Thread.startVirtualThread(()->{
                try {
                    local.set(22L);
                    for (int i=0; i<100; i++) {
                        require((long)contextual.invokeExact(5L) == 27);
                        require((long)adaptive.invokeExact(5L) == 27);
                        long n = number+i;
                        require((long)echo.invokeExact(n) == n);
                    }
                } catch (Throwable error) { failed.compareAndSet(null,error); }
            });
        }
        for (Thread thread : threads) thread.join();
        if (failed.get()!=null) throw new AssertionError(failed.get());
        require((long)contextual.invokeExact(6L) == 17);
        require(site.getTarget() == body);
        require((long)contextual.invokeExact(7L) == 18 && site.getTarget() == body);
        require((long)adaptive.invokeExact(6L) == 17 && layouts.getTarget() == body);
        require((long)adaptive.invokeExact(7L) == 18 && layouts.getTarget() == body);

        var programLookup = MethodHandles.privateLookupIn(program, MethodHandles.lookup());
        MethodType freshType = MethodType.methodType(program.getMethod("fresh",long.class).getReturnType(),long.class);
        MethodHandle original = programLookup.findStatic(program,"$profileBody$fresh",freshType);
        MethodHandle copied = able.prog.ArgumentCode.specialize(programLookup,original,5L);
        Class<?> specialized = programLookup.revealDirect(copied).getDeclaringClass();
        require(specialized != program && !specialized.isHidden());
        copied = copied.asType(MethodType.methodType(Object.class,long.class));
        Object result = (Object)copied.invokeExact(6L);
        require(result.getClass().getField("value").getLong(result) == 5);

        var pkg = Dyn.defPackage("profile.check");
        Dyn.define(pkg,"fn value(n:i64)->i64 {i:=0_i64;while i < n {i=i+1};i+1}");
        MethodHandle dynamic = Dyn.bootstrap(MethodHandles.lookup(),"call",MethodType.methodType(long.class,long.class),pkg.name,"value").dynamicInvoker();
        for (int i=0; i<100; i++) require((long)dynamic.invokeExact(7L) == 8);
        Dyn.define(pkg,"fn value(n:i64)->i64 {i:=0_i64;while i < n {i=i+1};i+2}");
        for (int i=0; i<100; i++) require((long)dynamic.invokeExact(7L) == 9);
        require((long)dynamic.invokeExact(10L) == 12);
        System.out.println("call profile checks passed");
    }
}
