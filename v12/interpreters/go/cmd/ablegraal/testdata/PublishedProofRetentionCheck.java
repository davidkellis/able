package able.prog;

import java.lang.ref.WeakReference;
import java.net.URL;
import java.net.URLClassLoader;
import java.util.ArrayList;
import java.util.List;

public final class PublishedProofRetentionCheck {
    private static final class Source extends URLClassLoader {
        Source(URL archive) { super(new URL[] {archive}, ForeignInterfaces.class.getClassLoader()); }
        @Override protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
            if (!name.equals("able.prog.Program")) return super.loadClass(name, resolve);
            Class<?> type = findLoadedClass(name);
            if (type == null) type = findClass(name);
            if (resolve) resolveClass(type);
            return type;
        }
    }

    private static WeakReference<ClassLoader> publish(URL archive) throws Exception {
        try (Source source = new Source(archive)) {
            ForeignInterfaces.publish("retention.evidence", source.loadClass("able.prog.Program"));
            return new WeakReference<>(source);
        }
    }

    public static void main(String[] args) throws Exception {
        URL archive = Class.forName("able.prog.Program").getProtectionDomain().getCodeSource().getLocation();
        List<WeakReference<ClassLoader>> retired = new ArrayList<>();
        for (int i = 0; i < 48; i++) retired.add(publish(archive));
        int live = 48;
        for (int attempt = 0; attempt < 12 && live > 1; attempt++) {
            System.gc();
            Thread.sleep(20);
            live = 0;
            for (var source : retired) if (source.get() != null) live++;
        }
        System.out.println("live_publishers " + live);
        if (live != 1) throw new AssertionError("expected one current proof owner, got " + live);
    }
}
