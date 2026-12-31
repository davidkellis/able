package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.util.Base64;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.Map;
import java.util.zip.ZipFile;

/** Cold selection of declaration-owned encoders for open call results. */
public final class DynResults {
    private DynResults() {}
    private record Encoder(String name, boolean observe, String declaration) {}
    public record Encoded(MethodHandle target, String declaration) {}
    private static final ClassValue<Map<String, Encoder>> encoders = new ClassValue<>() {
        protected Map<String, Encoder> computeValue(Class<?> owner) {
            Map<String, Encoder> result = new HashMap<>();
            try (var jar = new ZipFile(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-results");
                if (entry == null) return Map.of();
                String text = new String(jar.getInputStream(entry).readAllBytes(), StandardCharsets.UTF_8);
                if (!text.startsWith("ABLE-JVM-RESULTS-1\n")) return Map.of();
                for (String line : text.substring("ABLE-JVM-RESULTS-1\n".length()).split("\n")) {
                    String[] row = line.split("\t", -1);
                    if (row.length != 4 || !row[1].startsWith("able.prog.SemanticPack_")
                            || !(row[2].equals("0") || row[2].equals("1"))) return Map.of();
                    result.put(row[0], new Encoder(row[1], row[2].equals("1"), new String(Base64.getUrlDecoder().decode(row[3]), StandardCharsets.UTF_8)));
                }
                return Map.copyOf(result);
            } catch (Exception | LinkageError failure) { throw DynArguments.unlinked(owner, failure); }
        }
    };

    public static Encoded encode(MethodHandle target, String declaration, Class<?> owner, String name) {
        if (owner == null) return null;
        Encoder encoder = encoders.get(owner).get(name);
        if (encoder == null || !encoder.declaration().equals(declaration == null ? "" : declaration)) return null;
        return encode(target, declaration, owner, encoder);
    }

    // A complete Future tag includes its payload graph and private evidence.
    // Its raw encoder depends only on that result, even after argument filters
    // or an omitted nullable parameter have changed the native input shape.
    static MethodHandle encodeFuture(MethodHandle target, String result, Class<?> owner) {
        if (owner == null || !result.startsWith("future:")) return null;
        for (Encoder encoder : encoders.get(owner).values()) {
            if (encoder.observe()) continue;
            String[] shape = DynScalars.declaredShape(encoder.declaration(), target.type());
            if (shape == null || !shape[shape.length-1].equals(result)) continue;
            Encoded encoded = encode(target, encoder.declaration(), owner, encoder);
            if (encoded != null) return encoded.target();
        }
        return null;
    }

    private static Encoded encode(MethodHandle target, String declaration, Class<?> owner, Encoder encoder) {
        try {
            Class<?> helper = Class.forName(encoder.name(), false, owner.getClassLoader());
            java.lang.reflect.Method method = null;
            for (var candidate : helper.getDeclaredMethods())
                if (candidate.getName().equals("pack") && candidate.getParameterCount() == 1
                        && candidate.getReturnType() == FieldValue.class) method = candidate;
            if (method == null) return null;
            MethodHandle pack = MethodHandles.publicLookup().unreflect(method);
            Class<?> payload = pack.type().parameterType(0);
            if (encoder.observe()) {
                if (declaration == null) return null;
                String tag = declaration.substring(declaration.indexOf(")->") + 3);
                MethodHandle observer = DynFutures.observer(tag, owner, payload);
                if (observer == null) return null;
                target = MethodHandles.filterReturnValue(target, observer);
            }
            if (target.type().returnType() == void.class) {
                if (!DynScalars.isUnit(payload)) return null;
                pack = MethodHandles.insertArguments(pack, 0, payload.getField("INSTANCE").get(null));
            } else if (target.type().returnType() != payload) return null;
            target = MethodHandles.filterReturnValue(target, pack);
            if (declaration != null) declaration = declaration.substring(0, declaration.indexOf(")->") + 3) + "encoded";
            return new Encoded(target, declaration);
        } catch (ReflectiveOperationException absent) { return null;
        } catch (LinkageError failure) { throw DynArguments.unlinked(owner, failure); }
    }
}
