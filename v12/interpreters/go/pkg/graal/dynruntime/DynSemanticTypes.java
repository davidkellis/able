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
    private record TypeRecord(String description, String label, String origin) {}

    private static final ClassValue<Map<String,TypeRecord>> types = new ClassValue<>() {
        protected Map<String,TypeRecord> computeValue(Class<?> owner) {
            try (var jar = new ZipFile(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-semantic-types");
                if (entry == null) return Map.of();
                String text;
                try (var input = jar.getInputStream(entry)) {
                    text = new String(input.readAllBytes(), StandardCharsets.UTF_8);
                }
                String header = "ABLE-JVM-SEMANTIC-TYPES-1\n";
                if (!text.startsWith(header)) throw new IllegalStateException("invalid semantic type metadata");
                var result = new HashMap<String,TypeRecord>();
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t", -1);
                    if (row.length < 2 || row.length > 4) throw new IllegalStateException("invalid semantic type record");
                    Base64.getDecoder().decode(row[1]);
                    String label = row.length >= 3 ? row[2] : row[0];
                    String origin = row.length == 4 ? row[3] : "";
                    if (result.putIfAbsent(row[0], new TypeRecord(row[1], label, origin)) != null)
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

    /** The value's type for a compiled specialization, or null when its producer recorded none. */
    static String describe(FieldValue value) {
        TypeRecord type = types.get(owner(value)).get(value.identity);
        return type == null ? null : type.description();
    }

    public static String label(FieldValue value) {
        TypeRecord type = types.get(owner(value)).get(value.identity);
        return type == null ? value.identity : type.label();
    }

    /** Labels a value of a type other than the expected one, which may have the same name. */
    public static String rejectedLabel(FieldValue value, String expected) {
        TypeRecord type = types.get(owner(value)).get(value.identity);
        if (value.isTask() && !expected.startsWith("Future ")) return FieldValue.mismatch(label(value), value, null);
        if (type == null) return value.identity;
        if (type.origin().isEmpty() || !type.label().equals(expected)) return type.label();
        return type.label() + " (declared in " + type.origin() + ")";
    }

    /** Labels a value rejected by a boundary expecting an Array of user-defined elements. */
    public static String userArrayLabel(String expected, FieldValue value) {
        String got = label(value);
        if (!got.startsWith("Array ") || !(got.equals(expected) || got.contains("a dynamic value"))) return got;
        return got + " (arrays of user-defined element types cannot yet cross dynamic packages on the JVM)";
    }
}
