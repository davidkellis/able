package able.prog;

import java.lang.reflect.Field;
import java.util.Map;
import java.util.concurrent.CountDownLatch;

/** Independent registry/lifetime and exposure checks, without GC timing assumptions. */
public final class OwnedHashOracle {
    private static int roots() throws Exception {
        Field store=HashStorage.class.getDeclaredField("STORE");
        store.setAccessible(true);
        return ((Map<?,?>)store.get(null)).size();
    }
    private static void check(boolean condition) {
        if (!condition) throw new AssertionError("owned storage invariant");
    }
    public static void main(String[] args) throws Exception {
        int initial=roots();
        HashStorage.Ops keys=HashStorage.primitive(10);
        for (int i=0;i<10000;i++) {
            HashStorage.Data owned=HashStorage.createOwned(2);
            HashStorage.setLong(0,owned,keys,"a",i);
            check(HashStorage.get(0,owned,keys,"a").value.equals((long)i));
        }
        check(roots()==initial);
        HashStorage.Data owned=HashStorage.createOwned(2);
        HashStorage.setLong(0,owned,keys,"a",7);
        long exposed=HashStorage.expose(0,owned);
        check(exposed!=0 && roots()==initial+1 && HashStorage.expose(0,owned)==exposed);
        check(HashStorage.get(exposed,keys,"a").value.equals(7L));
        // A zero-token snapshot captured before exposure remains valid.
        HashStorage.setLong(0,owned,keys,"a",9);
        check(HashStorage.get(exposed,keys,"a").value.equals(9L));
        check(HashStorage.resolveCache(exposed,owned)==owned);
        check(HashStorage.expose(0,null)==0);
        HashStorage.Data other=HashStorage.createOwned(2);
        check(HashStorage.resolveCache(exposed,other)==owned);
        CountDownLatch start=new CountDownLatch(1);
        Thread[] threads=new Thread[16];long[] handles=new long[threads.length];
        for (int i=0;i<threads.length;i++) {
            final int index=i;
            threads[i]=Thread.ofVirtual().start(()->{
                try {start.await();handles[index]=HashStorage.expose(0,other);}
                catch (InterruptedException error) {throw new AssertionError(error);}
            });
        }
        start.countDown();
        for (Thread thread:threads) thread.join();
        for (long handle:handles) check(handle!=0 && handle==handles[0]);
        check(roots()==initial+2);
        try {HashStorage.size(0);throw new AssertionError("raw zero accepted");}
        catch (KernelFailure expected) {}
        HashStorage.Data callbackOwned=HashStorage.createOwned(2);
        HashStorage.Ops callbacks=new HashStorage.Ops() {
            public long hash(Object key) {check(HashStorage.expose(0,callbackOwned)!=0);return 0;}
            public boolean equal(Object stored,Object query) {return stored.equals(query);}
        };
        HashStorage.setLong(0,callbackOwned,callbacks,"a",11);
        check(HashStorage.get(0,callbackOwned,callbacks,"a").value.equals(11L));
        check(roots()==initial+3);
        long raw=HashStorage.create(2);
        check(raw!=0 && roots()==initial+4 && HashStorage.expose(raw,null)==raw);
        System.out.println("owned hash oracle passed 10000 unregistered tables and 16 concurrent exposures");
    }
}
