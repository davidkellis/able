package able.prog;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.lang.ref.WeakReference;
import java.net.URI;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.WeakHashMap;
import java.util.zip.ZipFile;

/** Verifies the runtime classes shared by a dynamic artifact. */
final class RuntimeABI {
    private static final String PATH = "META-INF/able-jvm-runtime";
    private static final String HEADER = "ABLE-JVM-RUNTIME-1";
    private static final String ARRAYS_PATH = "META-INF/able-jvm-kernel-arrays";
    private static final String ARRAYS_HEADER = "ABLE-JVM-KERNEL-ARRAYS-1";
    private static final ClassLoader application = RuntimeABI.class.getClassLoader();
    private static final Images parent = parent();
    private static final Map<ArrayImage, WeakReference<Class<?>>> generatedArrays = new WeakHashMap<>();

    private record Images(Map<String, String> classes, Map<String, String> arrays) {}
    record Shared(Set<String> classes, Map<String, Class<?>> arrays) {}
    private record ArrayImage(String name, String digest, Map<String, Class<?>> dependencies) {}

    private RuntimeABI() {}

    private static Images parent() {
        try {
            return new Images(read(RuntimeABI.class.getResourceAsStream("/" + PATH), HEADER),
                read(RuntimeABI.class.getResourceAsStream("/" + ARRAYS_PATH), ARRAYS_HEADER));
        } catch (IOException failure) { throw new ExceptionInInitializerError(failure); }
    }

    private static Map<String, String> read(InputStream input, String header) throws IOException {
        if (input == null) return Map.of();
        try (var reader = new BufferedReader(new InputStreamReader(input, StandardCharsets.UTF_8))) {
            if (!header.equals(reader.readLine())) throw new IOException("invalid Able runtime ABI metadata");
            Map<String, String> classes = new HashMap<>();
            String line;
            while ((line = reader.readLine()) != null) {
                String[] fields = line.split("\\t", -1);
                if (fields.length != 2) throw new IOException("invalid Able runtime ABI class");
                classes.put(fields[0], fields[1]);
            }
            return classes;
        }
    }

    static Shared shared(URL url) throws IOException {
        try (var archive = new ZipFile(Path.of(URI.create(url.toExternalForm())).toFile())) {
            var entry = archive.getEntry(PATH);
            if (entry == null) return new Shared(Set.of(), Map.of());
            Set<String> classes = new HashSet<>();
            read(archive.getInputStream(entry), HEADER).forEach((name, digest) -> {
                if (digest.equals(parent.classes().get(name))) classes.add(name);
            });
            var arrayEntry = archive.getEntry(ARRAYS_PATH);
            if (arrayEntry == null) return new Shared(Set.copyOf(classes), Map.of());
            Map<String, String> local = read(archive.getInputStream(arrayEntry), ARRAYS_HEADER);
            Map<String, Class<?>> arrays = new HashMap<>();
            Set<String> checking = new HashSet<>();
            for (String name : local.keySet()) {
                shareArray(name, local, archive, classes, arrays, checking);
            }
            return new Shared(Set.copyOf(classes), Map.copyOf(arrays));
        }
    }

    private static Class<?> shareArray(String name, Map<String, String> local, ZipFile archive,
            Set<String> runtime, Map<String, Class<?>> arrays, Set<String> checking) throws IOException {
        Class<?> known = arrays.get(name);
        if (known != null) return known;
        String digest = local.get(name);
        if (digest == null || !checking.add(name)) return null;
        try {
            var entry = archive.getEntry(name.replace('.', '/') + ".class");
            if (entry == null) return null;
            byte[] bytes;
            try (var input = archive.getInputStream(entry)) { bytes = input.readAllBytes(); }
            if (!NominalClasses.digest(bytes).equals(digest)) return null;
            Map<String, Class<?>> dependencies = new HashMap<>();
            for (String dependency : NominalClasses.dependencies(bytes)) {
                if (dependency.equals(name) || runtime.contains(dependency)) continue;
                Class<?> type = shareArray(dependency, local, archive, runtime, arrays, checking);
                if (type == null) return null;
                dependencies.put(dependency, type);
            }
            String parentDigest = parent.arrays().get(name);
            Class<?> shared;
            if (parentDigest != null) {
                if (!parentDigest.equals(digest)) return null;
                try { shared = Class.forName(name, false, application); }
                catch (ClassNotFoundException failure) { throw new IOException(failure); }
            } else {
                shared = generatedArray(new ArrayImage(name, digest, Map.copyOf(dependencies)), bytes);
            }
            arrays.put(name, shared);
            return shared;
        } finally { checking.remove(name); }
    }

    private static synchronized Class<?> generatedArray(ArrayImage image, byte[] bytes) {
        var reference = generatedArrays.get(image);
        Class<?> shared = reference == null ? null : reference.get();
        if (shared != null) return shared;
        shared = new ArrayLoader(image).define(bytes);
        generatedArrays.remove(image);
        generatedArrays.put(image, new WeakReference<>(shared));
        return shared;
    }

    // This loader owns a generated class and its verified kernel dependencies.
    // Its cache entry lives as long as the class.
    private static final class ArrayLoader extends ClassLoader {
        private final ArrayImage image;

        ArrayLoader(ArrayImage image) {
            super(application);
            this.image = image;
        }

        Class<?> define(byte[] bytes) {
            return defineClass(image.name(), bytes, 0, bytes.length);
        }

        @Override
        protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
            Class<?> dependency = image.dependencies().get(name);
            return dependency == null ? super.loadClass(name, resolve) : dependency;
        }
    }
}
