package able.prog;

import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.util.Map;
import java.lang.reflect.Modifier;
import java.util.concurrent.CountDownLatch;

public final class OwnedCompilerOracle {
    private static int roots() throws Exception {
        Field field=HashStorage.class.getDeclaredField("STORE");field.setAccessible(true);
        return ((Map<?,?>)field.get(null)).size();
    }
    private static Method method(String name) throws Exception {
        for (Method method:Class.forName("able.prog.Program").getDeclaredMethods())
            if (method.getName().contains(name)) return method;
        throw new AssertionError("missing generated method "+name);
    }
    private static void check(boolean valid) {if (!valid) throw new AssertionError("compiled ownership invariant");}
    public static void main(String[] args) throws Exception {
        boolean owned=args[0].equals("owned");
        Method factory=method("owned_factory"),clone=method("owned_copy"),expose=method("owned_token");
        int initial=roots();Object last=null;
        for (int i=0;i<10000;i++) last=factory.invoke(null);
        check(roots()==initial+(owned?0:10000));
        Object copy=clone.invoke(null,last);
        check(roots()==initial+(owned?0:10001));
        Field handle=last.getClass().getField("handle");
        check(Modifier.isVolatile(handle.getModifiers()));
        check((handle.getLong(last)==0)==owned);
        long token=(long)expose.invoke(null,last);
        check(token!=0 && roots()==initial+(owned?1:10001));
        check(HashStorage.get(token,HashStorage.primitive(10),"a").value.equals(7L));
        CountDownLatch start=new CountDownLatch(1);long[] observed=new long[16];Thread[] threads=new Thread[16];
        for (int i=0;i<threads.length;i++) {
            final int index=i;
            threads[i]=Thread.ofVirtual().start(()->{
                try {start.await();observed[index]=(long)expose.invoke(null,copy);}
                catch (Exception error) {throw new AssertionError(error);}
            });
        }
        start.countDown();for (Thread thread:threads) thread.join();
        long second=observed[0];for (long observedHandle:observed) check(observedHandle==second);
        check(second!=0 && token!=second && roots()==initial+(owned?2:10001));
        check(HashStorage.get(second,HashStorage.primitive(10),"a").value.equals(7L));
        System.out.println("compiled hash ownership oracle passed mode="+args[0]);
    }
}
