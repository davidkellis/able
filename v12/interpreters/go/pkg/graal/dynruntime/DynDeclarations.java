package able.prog;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Base64;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.regex.Pattern;
import java.util.zip.ZipFile;

/** Cold parser-owned declaration state; Java never lexes Able source. */
public final class DynDeclarations {
    private DynDeclarations() {}

    /**
     * functions: the names that this unit replaced. callables: all functions of
     * the package. variables: the key of each variable's storage.
     * globalClasses: the classes in the type of the variable with a key.
     */
    record Snapshot(String source, Set<String> functions, Set<String> callables, Map<String, String> variables,
            Map<String, List<String>> globalClasses, String interfaceDemands, String typeImports, List<Name> names) {
        Set<String> globals() { return globalClasses.keySet(); }
        /** What the package has, without the names that the last unit replaced. */
        List<String> declares() { return source.lines().filter(line -> !line.startsWith("F\t")).toList(); }
    }
    private static final Pattern typeClass = Pattern.compile("\"class\":\"(able/prog/[^\"]+)\"");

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
            Set<String> callables = new LinkedHashSet<>();
            Map<String, String> variables = new HashMap<>();
            Map<String, List<String>> globalClasses = new HashMap<>();
            List<Name> names = new ArrayList<>();
            try {
                for (int i = 1; i < lines.length; i++) {
                    if (lines[i].isEmpty()) continue;
                    String[] fields = lines[i].split("\t", -1);
                    if (fields.length == 2 && fields[0].equals("F")) {
                        functions.add(new String(Base64.getDecoder().decode(fields[1]), StandardCharsets.UTF_8));
                    } else if (fields.length == 2 && (fields[0].equals("U") || fields[0].equals("V"))) {
                        Base64.getDecoder().decode(fields[1]);
                    } else if (fields.length == 2 && fields[0].equals("C")) {
                        callables.add(new String(Base64.getDecoder().decode(fields[1]), StandardCharsets.UTF_8));
                    } else if ((fields.length == 4 || fields.length == 5) && (fields[0].equals("D") || fields[0].equals("T"))) {
                        for (int field = 1; field < fields.length; field++) Base64.getDecoder().decode(fields[field]);
                    } else if (fields.length == 5 && fields[0].equals("G")) {
                        for (int field = 1; field < fields.length; field++) fields[field] = new String(Base64.getDecoder().decode(fields[field]), StandardCharsets.UTF_8);
                        variables.put(fields[1], fields[3]);
                        globalClasses.put(fields[3], typeClass.matcher(fields[4]).results().map(type -> type.group(1).replace('/', '.')).toList());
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
            return new Snapshot(source, Set.copyOf(functions), Set.copyOf(callables), Map.copyOf(variables), Map.copyOf(globalClasses), demands, typeImports, List.copyOf(names));
        }
    }

	/** Whether the jar is an evaluation that declares nothing, and has only what its expression reaches. */
	static boolean evaluates(Path jar) throws IOException {
		try (ZipFile archive = new ZipFile(jar.toFile())) { return archive.getEntry("META-INF/able-jvm-evaluation") != null; }
	}

	static List<String> readImports(Path jar) throws IOException {
		try (ZipFile archive = new ZipFile(jar.toFile())) {
			var entry = archive.getEntry("META-INF/able-jvm-imports");
			if (entry == null) return List.of();
			try (var reader = new BufferedReader(new InputStreamReader(archive.getInputStream(entry), StandardCharsets.UTF_8))) {
				if (!"ABLE-JVM-IMPORTS-1".equals(reader.readLine())) throw new IOException("invalid Able import metadata");
				List<String> declarations = new ArrayList<>();
				String declaration;
				while ((declaration = reader.readLine()) != null) {
					if (!declaration.isEmpty()) declarations.add(declaration);
				}
				return declarations;
			}
		}
	}

	static HashMap<String, String> readABI(Path jar) throws IOException {
		try (ZipFile archive = new ZipFile(jar.toFile())) {
			var entry = archive.getEntry("META-INF/able-jvm-abi");
			if (entry == null) throw new IOException("dynamic artifact lacks Able ABI metadata");
			String metadata;
			try (var input = archive.getInputStream(entry)) {
				metadata = new String(input.readAllBytes(), StandardCharsets.UTF_8);
			}
			if (!metadata.startsWith("ABLE-JVM-ABI-1\n")) throw new IOException("invalid Able ABI metadata");
			HashMap<String, String> ambiguous = new HashMap<>();
			for (String line : metadata.substring("ABLE-JVM-ABI-1\n".length()).split("\n")) {
				if (line.isEmpty()) continue;
				String[] fields = line.split("\t", 2);
				if (fields.length != 2) throw new IOException("invalid Able ABI shape");
				ambiguous.put(fields[0], fields[1]);
			}
			return ambiguous;
		}
	}
}
