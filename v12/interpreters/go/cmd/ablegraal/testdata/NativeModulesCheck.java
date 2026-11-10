package able.prog;

import java.lang.invoke.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

public final class NativeModulesCheck {
    static final String layout="count\tcount\ti64";
    static final AtomicInteger attempts=new AtomicInteger();
    static final CountDownLatch parkEntered=new CountDownLatch(1), parkRelease=new CountDownLatch(1);
    static final CountDownLatch entered=new CountDownLatch(1), release=new CountDownLatch(1);
    public static final class First {
        private static long count;
        private static boolean count$defined;
        static MethodHandles.Lookup lookup(){return MethodHandles.lookup();}
        private static void init()throws Throwable {
            attempts.incrementAndGet();entered.countDown();release.await();
            var write=NativeModules.bootstrap(lookup(),"write",MethodType.methodType(void.class,long.class),"shared","count").dynamicInvoker();
            // A callback can access the owner's storage while initialization is in progress.
            try(var tasks=Executors.newVirtualThreadPerTaskExecutor()) {
                tasks.submit(()->{try{write.invokeExact(7L);}catch(Throwable error){throw new RuntimeException(error);}}).get();
            }
        }
        private static void park()throws InterruptedException {attempts.incrementAndGet();parkEntered.countDown();parkRelease.await();}
        private static void fail(){attempts.incrementAndGet();throw new IllegalStateException("expected failure");}
        private static void $uninitialized(String name){throw new KernelFailure("CallError",name);}
    }
    public static final class Second {
        private static long count;
        private static boolean count$defined;
        static MethodHandles.Lookup lookup(){return MethodHandles.lookup();}
        private static void init(){attempts.incrementAndGet();count=99;count$defined=true;}
        private static void $uninitialized(String name){throw new KernelFailure("CallError",name);}
    }
    static void require(boolean value){if(!value)throw new AssertionError();}
    public static void main(String[] args)throws Throwable {
        NativeModules.bind(Second.class,First.class);
        try(var tasks=Executors.newVirtualThreadPerTaskExecutor()) {
            var one=tasks.submit(()->{try{NativeModules.initialize(First.lookup(),"shared","init",layout);}catch(Throwable e){throw new RuntimeException(e);}});
            entered.await();
            var two=tasks.submit(()->{try{NativeModules.initialize(Second.lookup(),"shared","init",layout);}catch(Throwable e){throw new RuntimeException(e);}});
            release.countDown();one.get();two.get();
        }
        require(attempts.get()==1);
        var read=NativeModules.bootstrap(Second.lookup(),"read",MethodType.methodType(long.class),"shared","count").dynamicInvoker();
        var write=NativeModules.bootstrap(Second.lookup(),"write",MethodType.methodType(void.class,long.class),"shared","count").dynamicInvoker();
        require((long)read.invokeExact()==7L);write.invokeExact(13L);require(First.count==13L&&Second.count==0L);
        try {NativeModules.initialize(Second.lookup(),"shared","init","count\tcount\tu64");throw new AssertionError();}
        catch(IllegalStateException expected){require(expected.getMessage().contains("contract changed"));}
        try {NativeModules.initialize(First.lookup(),"retry","fail",layout);throw new AssertionError();}
        catch(IllegalStateException expected){require(expected.getMessage().equals("expected failure"));}
        NativeModules.initialize(Second.lookup(),"retry","init",layout);
        require(attempts.get()==3);
        var retried=NativeModules.bootstrap(First.lookup(),"read",MethodType.methodType(long.class),"retry","count").dynamicInvoker();
        require((long)retried.invokeExact()==99L);
        var ownerError=new AtomicReference<Throwable>();
        Thread owner=Thread.ofVirtual().start(()->{try{NativeModules.initialize(First.lookup(),"cancel","park",layout);}catch(Throwable e){ownerError.set(e);}});
        parkEntered.await();
        var stopped=new CountDownLatch(1);var started=new CountDownLatch(1);var caught=new AtomicReference<Throwable>();
        Thread waiter=Thread.ofVirtual().start(()->{
            started.countDown();
            try{NativeModules.initialize(Second.lookup(),"cancel","init",layout);}
            catch(Throwable error){caught.set(error);}finally{stopped.countDown();}
        });
        boolean cancelled;
        try {started.await();waiter.interrupt();cancelled=stopped.await(2,TimeUnit.SECONDS);}
        finally {parkRelease.countDown();}
        owner.join();waiter.join();
        require(cancelled&&caught.get() instanceof InterruptedException&&ownerError.get()==null);
        NativeModules.initialize(Second.lookup(),"cancel","init",layout);
        require(attempts.get()==4);
        System.out.println("native module checks passed");
    }
}
