import java.net.URLClassLoader;
import java.nio.file.Path;
import java.lang.ref.WeakReference;
import java.util.ArrayList;

/** Native module registration must not root every retired executable loader. */
public final class NativeModuleLifetimeCheck {
    private static final class Owner extends URLClassLoader {
        Owner(Path jar)throws Exception {
            super(new java.net.URL[]{jar.toUri().toURL()},NativeModuleLifetimeCheck.class.getClassLoader());
        }
        protected Class<?> loadClass(String name,boolean resolve)throws ClassNotFoundException {
            if(!name.equals("able.prog.Program"))return super.loadClass(name,resolve);
            synchronized(getClassLoadingLock(name)) {
                Class<?> known=findLoadedClass(name);
                if(known==null)known=findClass(name);
                if(resolve)resolveClass(known);
                return known;
            }
        }
    }
    private static WeakReference<ClassLoader> exercise(Path jar)throws Exception {
        try(var loader=new Owner(jar)) {
            Class<?> program=loader.loadClass("able.prog.Program");
            program.getMethod("$initialize").invoke(null);
            if((long)program.getMethod("probe").invoke(null)!=7L)throw new AssertionError("wrong native module state");
            return new WeakReference<>(loader);
        }
    }
    public static void main(String[] arguments)throws Exception {
        var owners=new ArrayList<WeakReference<ClassLoader>>();
        for(String argument:arguments)owners.add(exercise(Path.of(argument)));
        int live=owners.size();
        for(int attempt=0;attempt<10&&live>owners.size()/2;attempt++) {
            System.gc();Thread.sleep(20);live=0;
            for(var owner:owners)if(owner.get()!=null)live++;
        }
        if(live>owners.size()/2)throw new AssertionError("retained native module roots: "+live);
        System.out.println("native module roots released");
    }
}
