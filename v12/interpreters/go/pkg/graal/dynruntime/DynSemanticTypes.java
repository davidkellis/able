package able.prog;

import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.Base64;
import java.util.HashMap;
import java.util.Map;
import java.util.zip.ZipFile;

/** Compiler-owned type descriptions for semantic values crossing open calls. */
public final class DynSemanticTypes {
    private DynSemanticTypes() {}
    private static final ClassValue<Map<String,String>> types = new ClassValue<>() {
        protected Map<String,String> computeValue(Class<?> owner) {
            try (var jar = new ZipFile(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-semantic-types");
                if (entry == null) return Map.of();
                String text;
                try (var input = jar.getInputStream(entry)) {
                    text = new String(input.readAllBytes(), StandardCharsets.UTF_8);
                }
                String header = "ABLE-JVM-SEMANTIC-TYPES-1\n";
                if (!text.startsWith(header)) throw new IllegalStateException("invalid semantic type metadata");
                var result = new HashMap<String,String>();
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t", -1);
                    if (row.length != 2) throw new IllegalStateException("invalid semantic type record");
                    Base64.getDecoder().decode(row[1]);
                    if (result.putIfAbsent(row[0], row[1]) != null)
                        throw new IllegalStateException("duplicate semantic type record");
                }
                return Map.copyOf(result);
            } catch (Exception failure) {
                throw new IllegalStateException("cannot read runtime argument type", failure);
            }
        }
    };

    static Class<?> owner(FieldValue value) {
        if (value.typeOwner() != null) return value.typeOwner();
        NominalFields owner = value.transportOwner();
        // Core nil snapshots (for example an absent Error payload) have no
        // nominal owner. Their type record is emitted in every root archive.
        return owner == null ? DynSemanticTypes.class : owner.getClass();
    }

    static String describe(FieldValue value) {
        String description = types.get(owner(value)).get(value.identity);
        if (description == null) throw new IllegalStateException("runtime generic argument type is unavailable");
        return description;
    }
}
