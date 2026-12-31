package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.Base64;
import java.util.HashMap;
import java.util.Map;
import java.util.zip.ZipFile;

/** Cold selection of declaration-owned native semantic argument decoders. */
public final class DynArguments {
    private DynArguments() {}
    private record Decoder(String helper, String descriptor, String declaration) {}
    public record Completed(MethodHandle target, String declaration) {}
    private static final ClassValue<Map<String, Decoder>> decoders = new ClassValue<>() {
        protected Map<String, Decoder> computeValue(Class<?> owner) {
            try (var jar = new ZipFile(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-arguments");
                if (entry == null) return Map.of();
                String text = new String(jar.getInputStream(entry).readAllBytes(), StandardCharsets.UTF_8);
                String header = "ABLE-JVM-ARGUMENTS-1\n";
                if (!text.startsWith(header)) return Map.of();
                Map<String, Decoder> result = new HashMap<>();
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t", -1);
                    if (row.length != 4 || !row[1].matches("able\\.prog\\.DynArgument_[0-9a-f]{24}")) return Map.of();
                    Decoder decoder = new Decoder(row[1], row[2], new String(Base64.getUrlDecoder().decode(row[3]), StandardCharsets.UTF_8));
                    if (result.putIfAbsent(row[0], decoder) != null) return Map.of();
                }
                return Map.copyOf(result);
            } catch (Exception | LinkageError failure) { throw unlinked(owner, failure); }
        }
    };

    // The compiler emits this factory only for the final nullable parameter.
    // Collecting it keeps ordinary native carriers and creates nil after the
    // supplied arguments' checked projections, without a hot argument array.
    public static Completed omitLast(MethodHandle target, MethodType original,
            String publishedDeclaration, Class<?> owner, String name, int supplied, String declaration) {
        if (owner == null || target.type().parameterCount() != supplied + 1) return null;
        Decoder decoder = checkedDecoder(original, publishedDeclaration, owner, name);
        if (decoder == null) return null;
        if (declaration != null) {
            String[] shape = DynScalars.declaredShape(declaration, target.type());
            if (shape == null || shape.length != supplied + 2) return null;
            int end = declaration.indexOf(")->"), comma = declaration.lastIndexOf(',', end);
            declaration = "(" + (comma < 0 ? "" : declaration.substring(1, comma)) + declaration.substring(end);
        }
        try {
            Class<?> helper = ownedHelper(decoder, owner);
            MethodHandle factory = MethodHandles.publicLookup().findStatic(helper, "omitted$" + supplied,
                MethodType.methodType(target.type().parameterType(supplied)));
            return new Completed(MethodHandles.collectArguments(target, supplied, factory), declaration);
        } catch (NoSuchMethodException absent) { return null; }
        catch (ReflectiveOperationException | LinkageError failure) { throw unlinked(owner, failure); }
    }

    private static Decoder checkedDecoder(MethodType original, String declaration, Class<?> owner, String name) {
        Decoder decoder = decoders.get(owner).get(name);
        return decoder != null && decoder.descriptor().equals(original.toMethodDescriptorString())
            && decoder.declaration().equals(declaration == null ? "" : declaration) ? decoder : null;
    }

    /** The declared name of parameter index, for mismatch messages, or null. */
    static String parameterName(MethodType original, String declaration, Class<?> owner, String name, int index) {
        if (owner == null) return null;
        Decoder decoder = checkedDecoder(original, declaration, owner, name);
        if (decoder == null) return null;
        try {
            MethodHandle names = MethodHandles.publicLookup().findStatic(ownedHelper(decoder, owner), "names$",
                MethodType.methodType(String.class));
            String[] all = ((String) names.invoke()).split(",", -1);
            return index < all.length && !all[index].isEmpty() ? all[index] : null;
        } catch (Throwable failure) { return null; }
    }

    static IllegalStateException unlinked(Class<?> owner, Throwable failure) {
        String pkg = NominalClasses.packageOf(owner);
        return new IllegalStateException("code of " + (pkg == null ? "a runtime package" : "package " + pkg) + " cannot be linked: " + failure, failure);
    }

    private static Class<?> ownedHelper(Decoder decoder, Class<?> owner) throws ClassNotFoundException {
        Class<?> helper = Class.forName(decoder.helper(), false, owner.getClassLoader());
        if (helper.getClassLoader() != owner.getClassLoader()) throw new ClassNotFoundException(decoder.helper());
        return helper;
    }

    public static MethodHandle[] projectors(MethodHandle target, MethodType original,
            String publishedDeclaration, Class<?> owner, String name, MethodType site) {
        return projectors(target, original, publishedDeclaration, owner, name, site, "call");
    }

    public static MethodHandle[] projectors(MethodHandle target, MethodType original,
            String publishedDeclaration, Class<?> owner, String name, MethodType site, String mode) {
        if (owner == null || target.type().parameterCount() != site.parameterCount()) return null;
        String[] supplied = DynScalars.suppliedShape(mode, site);
        if (supplied == null) return null;
        boolean needed = false;
        for (int i = 0; i < site.parameterCount(); i++)
            needed |= needsProjection(site.parameterType(i), target.type().parameterType(i));
        if (!needed) return null;
        Decoder decoder = checkedDecoder(original, publishedDeclaration, owner, name);
        if (decoder == null) return null;
        try {
            Class<?> helper = ownedHelper(decoder, owner);
            MethodHandle[] projections = new MethodHandle[site.parameterCount()];
            for (int i = 0; i < site.parameterCount(); i++) {
                Class<?> from = site.parameterType(i), to = target.type().parameterType(i);
                if (!needsProjection(from, to)) continue;
                MethodHandle projector = to == FieldValue.class ? MethodHandles.identity(FieldValue.class)
                    : MethodHandles.publicLookup().findStatic(helper, "argument$" + i,
                        MethodType.methodType(to, FieldValue.class));
                if (from != FieldValue.class) {
                    MethodHandle pack = MethodHandles.publicLookup().findStatic(helper, "scalar$" + supplied[i],
                        MethodType.methodType(FieldValue.class, from));
                    projector = MethodHandles.filterArguments(projector, 0, pack);
                }
                projections[i] = projector;
            }
            return projections;
        } catch (NoSuchMethodException absent) { return null; }
        catch (ReflectiveOperationException | LinkageError failure) { throw unlinked(owner, failure); }
    }

    private static boolean needsProjection(Class<?> from, Class<?> to) {
        if (from == FieldValue.class) return to != FieldValue.class;
        return !to.isPrimitive() && to != String.class && to != WideInteger.class
            && to != java.util.concurrent.FutureTask.class && to != Object.class && !DynScalars.isUnit(to);
    }

    static MethodHandle prepare(MethodType original, String declaration, Class<?> owner, String name, int arity) {
        if (owner == null || arity < 0 || arity > original.parameterCount()) return null;
        Decoder decoder = checkedDecoder(original, declaration, owner, name);
        if (decoder == null) return null;
        try {
            Class<?>[] parameters = new Class<?>[arity];
            java.util.Arrays.fill(parameters, FieldValue.class);
            return MethodHandles.publicLookup().findStatic(ownedHelper(decoder, owner), "prepare$" + arity,
                MethodType.methodType(java.util.concurrent.Callable.class, parameters));
        } catch (NoSuchMethodException absent) { return null; }
        catch (ReflectiveOperationException | LinkageError failure) { throw unlinked(owner, failure); }
    }
    public static Completed partial(MethodType original, String publishedDeclaration,
            Class<?> owner, String name, int supplied) {
        if (owner == null || supplied >= original.parameterCount()) return null;
        Decoder decoder = checkedDecoder(original, publishedDeclaration, owner, name);
        if (decoder == null) return null;
        try {
            Class<?> helper = ownedHelper(decoder, owner);
            Class<?>[] parameters = new Class<?>[supplied];
            java.util.Arrays.fill(parameters, FieldValue.class);
            MethodHandle factory = MethodHandles.publicLookup().findStatic(helper, "partial$" + supplied,
                MethodType.methodType(FieldValue.class, parameters));
            return new Completed(factory, "(" + String.join(",", java.util.Collections.nCopies(supplied, "encoded")) + ")->encoded");
        } catch (NoSuchMethodException absent) { return null; }
        catch (ReflectiveOperationException | LinkageError failure) { throw unlinked(owner, failure); }
    }

}
