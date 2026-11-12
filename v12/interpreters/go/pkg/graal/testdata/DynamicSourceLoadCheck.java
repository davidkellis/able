import able.prog.Dyn;
import able.prog.DynSource;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.atomic.AtomicReference;

public final class DynamicSourceLoadCheck {
    static void missing(MethodHandle call) throws Throwable {
        try {
            String result = (String)call.invokeExact("probe");
            throw new AssertionError(result);
        } catch (IllegalStateException expected) {
            if (!expected.getMessage().contains("is not defined")) throw expected;
        }
    }
    public static void main(String[] args) throws Throwable {
        Path root = Path.of(args[0]);
        Class<?> program = Class.forName("able.prog.Program");
        var lookup = MethodHandles.privateLookupIn(program, MethodHandles.lookup());
        MethodHandle call = Dyn.bootstrap(lookup,"call",MethodType.methodType(String.class,String.class),"sourced.api","greet").dynamicInvoker();
        missing(call);
        Files.writeString(root.resolve("api.able"),"package api\nfn broken(");
        missing(call);
        Files.writeString(root.resolve("api.able"),"package api\nstate:i64:=100\nfn greet(text:String)->String {text+\"!\"}\nfn next()->i64 {state=state+1;state}\nprivate fn secret()->i64 {7}");
        CyclicBarrier start = new CyclicBarrier(8);
        AtomicReference<Throwable> failure = new AtomicReference<>();
        Thread[] workers = new Thread[8];
        for (int index=0;index<workers.length;index++) {
            final int id=index;
            workers[index]=Thread.startVirtualThread(()->{
                try {
                    start.await();
                    for(int i=0;i<1000;i++) {
                        String input=id+":"+i;
                        String result=(String)call.invokeExact(input);
                        if(!result.equals(input+"!")) throw new AssertionError(result);
                    }
                } catch(Throwable exc) {failure.compareAndSet(null,exc);}
            });
        }
        for(Thread worker:workers) worker.join();
        if(failure.get()!=null) throw new AssertionError("concurrent source load",failure.get());
        MethodHandle next=Dyn.bootstrap(lookup,"call",MethodType.methodType(long.class),"sourced.api","next").dynamicInvoker();
        if((long)next.invokeExact()!=101 || (long)next.invokeExact()!=102) throw new AssertionError("initializer/state");
        if(DynSource.lookup("sourced.api",program)!=null) throw new AssertionError("lookup");
        if((long)next.invokeExact()!=103) throw new AssertionError("lookup reset state");
        MethodHandle secret=Dyn.bootstrap(lookup,"call",MethodType.methodType(long.class),"sourced.api","secret").dynamicInvoker();
        try {long value=(long)secret.invokeExact();throw new AssertionError("private export "+value);}
        catch(IllegalStateException expected) {if(!expected.getMessage().contains("not defined"))throw expected;}
        Dyn.define(Dyn.findPackage("sourced.api"),"fn greet(text:String)->String {text+\" replaced\"}");
        if(!((String)call.invokeExact("after")).equals("after replaced")) throw new AssertionError("redefinition");
        if((long)next.invokeExact()!=104) throw new AssertionError("replacement reset unrelated state");
        System.out.println("source package load checks passed");
    }
}
