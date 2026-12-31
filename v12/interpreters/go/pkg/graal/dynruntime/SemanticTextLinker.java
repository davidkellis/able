package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/** Links a producer-owned formatter once, without a hot registry lookup. */
public final class SemanticTextLinker {
    private SemanticTextLinker() {}

    private static final java.util.Map<ClassLoader, java.util.Map<String, String>> nominalViews = new java.util.WeakHashMap<>();

    /** The class that this program gives a key named by a nominal class's code, or null. */
    static String nominalView(Class<?> owner, String key) {
        synchronized (nominalViews) {
            return nominalViews.computeIfAbsent(owner.getClassLoader(), loader -> read(owner)).get(key);
        }
    }

    // The defining archive, not a parent-first resource lookup.
    private static java.util.Map<String, String> read(Class<?> owner) {
        if (NativeImage.IMAGE) {
            try (var input = SemanticTextLinker.class.getResourceAsStream("/META-INF/able-jvm-nominal-views")) {
                return views(input);
            } catch (java.io.IOException failure) {
                throw new IllegalStateException("cannot read nominal views", failure);
            }
        }
        try (var jar = new java.util.zip.ZipFile(java.nio.file.Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile());
                var input = jar.getInputStream(jar.getEntry("META-INF/able-jvm-nominal-views"))) {
            return views(input);
        } catch (java.io.IOException | java.net.URISyntaxException failure) {
            throw new IllegalStateException("cannot read nominal views", failure);
        }
    }

    private static java.util.Map<String, String> views(java.io.InputStream input) throws java.io.IOException {
        var views = new java.util.HashMap<String, String>();
        for (String line : new String(input.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8).split("\n"))
            if (!line.isEmpty()) views.put(line.substring(0, line.indexOf('\t')), line.substring(line.indexOf('\t') + 1));
        return views;
    }

    public static CallSite bootstrap(MethodHandles.Lookup caller, String name,
                                     MethodType type, String provider) throws Throwable {
        if (name.equals("$project")) {
            // A nominal class projects an open value to its field's type.
            Class<?> projection = Class.forName(nominalView(caller.lookupClass(), provider), true, caller.lookupClass().getClassLoader());
            return new ConstantCallSite(MethodHandles.publicLookup().findStatic(projection, "project", type));
        }
        if (type.parameterCount() != 0 || type.returnType() != FieldValue.TextView.class)
            throw new IllegalArgumentException("invalid semantic formatter site");
        if (provider.startsWith("#")) provider = nominalView(caller.lookupClass(), provider);
        Class<?> owner = Class.forName(provider.replace('/', '.'), true,
                                       caller.lookupClass().getClassLoader());
        FieldValue.TextView formatter = (FieldValue.TextView)caller.findStaticGetter(
            owner, "INSTANCE", owner).invoke();
        return new ConstantCallSite(MethodHandles.constant(FieldValue.TextView.class, formatter));
    }
}
