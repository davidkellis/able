package able.prog;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Base64;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;

/** Cold declaration capabilities. This wire format contains no Java-parsed Able. */
final class DynDeclarationImports {
    static final String HEADER = "ABLE-JVM-TYPE-IMPORTS-1\n";
    record Owner(DynDeclarations.Snapshot snapshot, Class<?> program) {}
    record Selection(Map<String, Class<?>> owners) {
        List<Class<?>> classes() { return new ArrayList<>(new LinkedHashSet<>(owners.values())); }
    }
    record Input(String wire, Map<String, Class<?>> owners) {
        void arguments(List<String> args, Path directory) throws IOException {
            Path path = directory.resolve("type-imports.txt");
            Files.writeString(path, wire, StandardCharsets.UTF_8);
            args.addAll(List.of("-dynamic-type-imports", path.toString()));
        }
        Selection select(DynDeclarations.Snapshot next) throws IOException {
            Map<String, Class<?>> selected = new HashMap<>();
            if (next != null && !next.typeImports().isEmpty()) {
                for (String[] row : records(next.typeImports())) {
                    String key = identity(row[3], row[4]);
                    Class<?> owner = owners.get(key);
                    if (owner == null) throw new IOException("retained type import lost its declaration owner");
                    selected.put(key, owner);
                }
            }
            return new Selection(Map.copyOf(selected));
        }
    }

    static Input capture(Map<String, Owner> current, DynDeclarations.Snapshot prior, Map<String, Class<?>> retained) throws IOException {
        StringBuilder wire = new StringBuilder(HEADER);
        Map<String, Class<?>> owners = new HashMap<>(retained);
        for (var entry : new java.util.TreeMap<>(current).entrySet()) {
            Owner owner = entry.getValue();
            if (owner.snapshot() == null) continue;
            String source = owner.snapshot().source(), imports = owner.snapshot().typeImports();
            wire.append("A");
            for (String field : List.of(entry.getKey(), entry.getKey(), source, imports))
                wire.append('\t').append(encode(field));
            wire.append('\n');
            if (wire.length() > 32 * 1024 * 1024)
                throw new IOException("dynamic type import graph exceeds the supported snapshot size");
            owners.put(identity(source, imports), owner.program());
        }
        if (prior != null && !prior.typeImports().isEmpty()) {
            records(prior.typeImports());
            wire.append(prior.typeImports().substring(HEADER.length()));
        }
        if (wire.length() > 32 * 1024 * 1024)
            throw new IOException("dynamic type import graph exceeds the supported snapshot size");
        return new Input(wire.toString(), Map.copyOf(owners));
    }

    private static final ClassValue<String> identities = new ClassValue<>() {
        protected String computeValue(Class<?> owner) {
            try {
                var snapshot = DynDeclarations.read(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()));
                return snapshot == null ? "" : identity(snapshot.source(),snapshot.typeImports());
            } catch (Exception failure) { throw new IllegalStateException("cannot read retained declaration identity",failure); }
        }
    };

    static Class<?> findOwner(List<Class<?>> owners, String identity) {
        var queue = new java.util.ArrayDeque<Class<?>>(owners);
        var seen = new java.util.HashSet<Class<?>>();
        while (!queue.isEmpty()) {
            Class<?> owner = queue.removeFirst();
            if (!seen.add(owner)) continue;
            if (identities.get(owner).equals(identity)) return owner;
            if (owner.getClassLoader() instanceof DynLocals.Context context)
                queue.addAll(context.declarationOwners());
        }
        return null;
    }

    private static String identity(String source, String imports) {
        try {
            MessageDigest hash = MessageDigest.getInstance("SHA-256");
            hash.update(source.getBytes(StandardCharsets.UTF_8));
            hash.update((byte)0);
            return java.util.HexFormat.of().formatHex(hash.digest(imports.getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException impossible) { throw new ExceptionInInitializerError(impossible); }
    }

    private static String encode(String value) {
        return Base64.getEncoder().withoutPadding().encodeToString(value.getBytes(StandardCharsets.UTF_8));
    }
    private static List<String[]> records(String wire) throws IOException {
        if (!wire.startsWith(HEADER) || wire.length() > 32 * 1024 * 1024)
            throw new IOException("invalid retained type import snapshot");
        List<String[]> result = new ArrayList<>();
        try {
            for (String line : wire.substring(HEADER.length()).split("\n")) {
                if (line.isEmpty()) continue;
                String[] fields = line.split("\t", -1);
                if (fields.length != 5 || !fields[0].equals("B"))
                    throw new IOException("invalid retained type import record");
                for (int i = 1; i < fields.length; i++)
                    fields[i] = new String(Base64.getDecoder().decode(fields[i]), StandardCharsets.UTF_8);
                result.add(fields);
            }
        } catch (IllegalArgumentException invalid) {
            throw new IOException("invalid retained type import encoding", invalid);
        }
        return result;
    }
}
