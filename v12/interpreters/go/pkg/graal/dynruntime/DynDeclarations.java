package able.prog;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Base64;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;
import java.util.zip.ZipFile;

/** Cold parser-owned declaration state; Java never lexes Able source. */
public final class DynDeclarations {
    private DynDeclarations() {}

    record Snapshot(String source, Set<String> functions, Set<String> globals, String interfaceDemands, String typeImports, List<Name> names) {}

    /**
     * A name that dynimport can ask for. With a pkg the package only exports
     * it: it is the original of that package, and `*` any public name of it.
     */
    record Name(String name, boolean isPrivate, String pkg, String original) {}

    static Snapshot read(Path jar) throws IOException {
        try (ZipFile archive = new ZipFile(jar.toFile())) {
            var entry = archive.getEntry("META-INF/able-jvm-declarations");
            if (entry == null) return null;
            String source;
            try (var stream = archive.getInputStream(entry)) {
                source = new String(stream.readAllBytes(), StandardCharsets.UTF_8);
            }
            String[] lines = source.split("\n", -1);
            if (!lines[0].equals("ABLE-JVM-DECLARATIONS-4") && !lines[0].equals("ABLE-JVM-DECLARATIONS-3") && !lines[0].equals("ABLE-JVM-DECLARATIONS-2"))
                throw new IOException("invalid dynamic declaration metadata");
            Set<String> functions = new LinkedHashSet<>();
            Set<String> globals = new LinkedHashSet<>();
            List<Name> names = new ArrayList<>();
            try {
                for (int i = 1; i < lines.length; i++) {
                    if (lines[i].isEmpty()) continue;
                    String[] fields = lines[i].split("\t", -1);
                    if (fields.length == 2 && fields[0].equals("F")) {
                        functions.add(new String(Base64.getDecoder().decode(fields[1]), StandardCharsets.UTF_8));
                    } else if (fields.length == 2 && fields[0].equals("C")) {
                        Base64.getDecoder().decode(fields[1]);
                    } else if (fields.length == 4 && (fields[0].equals("D") || fields[0].equals("T"))) {
                        for (int field = 1; field < fields.length; field++) Base64.getDecoder().decode(fields[field]);
                    } else if (fields.length == 5 && fields[0].equals("G")) {
                        for (int field = 1; field < fields.length; field++) Base64.getDecoder().decode(fields[field]);
                        globals.add(new String(Base64.getDecoder().decode(fields[3]), StandardCharsets.UTF_8));
                    } else if (fields.length == 5 && fields[0].equals("X")) {
                        for (int field = 1; field < fields.length; field++) fields[field] = new String(Base64.getDecoder().decode(fields[field]), StandardCharsets.UTF_8);
                        names.add(new Name(fields[1], fields[2].equals("private"), fields[3], fields[4]));
                    } else if (fields.length == 3 && (fields[0].equals("N") || fields[0].equals("P"))) {
                        for (int field = 1; field < fields.length; field++) Base64.getDecoder().decode(fields[field]);
                    } else throw new IOException("invalid dynamic declaration record");
                }
            } catch (IllegalArgumentException invalid) {
                throw new IOException("invalid dynamic declaration encoding", invalid);
            }
            String demands = "";
            var methods = archive.getEntry("META-INF/able-jvm-interface-demands");
            if (methods != null) {
                try (var stream = archive.getInputStream(methods)) {
                    demands = new String(stream.readAllBytes(), StandardCharsets.UTF_8);
                }
            }
            String typeImports = "";
            var types = archive.getEntry("META-INF/able-jvm-type-imports");
            if (types != null) {
                try (var stream = archive.getInputStream(types)) {
                    typeImports = new String(stream.readAllBytes(), StandardCharsets.UTF_8);
                }
            }
            return new Snapshot(source, Set.copyOf(functions), Set.copyOf(globals), demands, typeImports, List.copyOf(names));
        }
    }
}
