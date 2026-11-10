import java.net.URLClassLoader;
import java.nio.file.Path;

/** Equal source paths and JVM names must retain separate native module state. */
public final class ScopedOwnerGenerationsCheck {
    private static final class OwnerLoader extends URLClassLoader {
        OwnerLoader(Path jar) throws Exception {
            super(new java.net.URL[]{jar.toUri().toURL()},ScopedOwnerGenerationsCheck.class.getClassLoader());
        }
        protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
            if (!name.equals("able.prog.Program")) return super.loadClass(name,resolve);
            synchronized (getClassLoadingLock(name)) {
                Class<?> known = findLoadedClass(name);
                if (known == null) known = findClass(name);
                if (resolve) resolveClass(known);
                return known;
            }
        }
    }
    public static void main(String[] arguments) throws Exception {
        try (var first = new OwnerLoader(Path.of(arguments[0])); var second = new OwnerLoader(Path.of(arguments[1]))) {
            Class<?> a = first.loadClass("able.prog.Program"), b = second.loadClass("able.prog.Program");
            if (a == b) throw new AssertionError("owner identity collapsed");
            for (Class<?> owner : new Class<?>[]{a,b,a,b}) {
                owner.getMethod("$initialize").invoke(null);
                owner.getMethod("able_main").invoke(null);
            }
        }
    }
}
