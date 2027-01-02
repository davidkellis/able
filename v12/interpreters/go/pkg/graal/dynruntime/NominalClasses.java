package able.prog;

import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.io.IOException;
import java.lang.ref.WeakReference;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.util.HashMap;
import java.util.HashSet;
import java.util.HexFormat;
import java.util.Map;
import java.util.Set;
import java.util.regex.Pattern;
import java.util.zip.ZipFile;

/** Cold, declaration-checked reuse of an identical parent nominal representation. */
public final class NominalClasses {
    private record Candidate(String identity, String digest, boolean reference) {
        boolean sameImage(Candidate other) {
            return other != null && identity.equals(other.identity) && digest.equals(other.digest);
        }
    }
    private static final String metadata = "META-INF/able-jvm-interface-proofs";
    private static final ClassValue<Artifact> parents = new ClassValue<>() {
        protected Artifact computeValue(Class<?> anchor) {
            return new Artifact(anchor.getProtectionDomain().getCodeSource().getLocation(), !(anchor.getClassLoader() instanceof DynLoader.ChildFirst));
        }
    };
    /** The archive a class comes from, read once for all classes of a program. */
    private static Artifact artifact(Class<?> type) {
        Class<?> program = program(type);
        return program.getClassLoader() instanceof DynLoader.ChildFirst own ? own.nominals().local : parents.get(program);
    }
    /** The Program of the archive that a class comes from, or the class itself when it comes alone. */
    static Class<?> program(Class<?> type) {
        try {
            Class<?> program = Class.forName("able.prog.Program", false, type.getClassLoader());
            if (type.getClassLoader() == program.getClassLoader()
                    && type.getProtectionDomain().getCodeSource().getLocation().equals(program.getProtectionDomain().getCodeSource().getLocation()))
                return program;
        } catch (ClassNotFoundException | LinkageError alone) { }
        return type;
    }
    private static boolean digest(String text) {
        if (text.length() != 64) return false;
        for (int i = 0; i < 64; i++) {
            char c = text.charAt(i);
            if (!(c >= '0' && c <= '9' || c >= 'a' && c <= 'f')) return false;
        }
        return true;
    }
    private static final class Artifact {
        final URL source;
        private final Contents kept; // of the program itself, whose file may change while it runs
        private WeakReference<Contents> read = new WeakReference<>(null);
        Artifact(URL source, boolean keep) {
            this.source = source;
            kept = keep ? new Contents(source) : null;
        }
        /** Read again when needed: a loaded package seldom meets new classes after its start. */
        synchronized Contents contents() {
            if (kept != null) return kept;
            Contents known = read.get();
            if (known == null) read = new WeakReference<>(known = new Contents(source));
            return known;
        }
    }
    private static final class Contents {
        final URL source;
        final Map<String, Candidate> candidates = new HashMap<>();
        final Map<String, byte[]> images = new HashMap<>();
        String codeContext;
        final Set<String> libraryCallers = new HashSet<>(); // classes that call only library functions of Program
        String library = "";
        final Map<String, String> sharedCallers = new HashMap<>(); // what else calls Program, and the sources of the functions
        Contents(URL source) {
            this.source = source;
            try (ZipFile archive = open()) {
                var context = archive.getEntry("META-INF/able-jvm-code-context");
                if (context != null) {
                    String text = new String(archive.getInputStream(context).readAllBytes(), StandardCharsets.UTF_8);
                    if (text.matches("ABLE-JVM-CODE-CONTEXT-1\n[0-9a-f]{64}\n")) codeContext = text;
                }
                var functions = archive.getEntry("META-INF/able-jvm-library");
                if (functions != null) {
                    String[] rows = new String(archive.getInputStream(functions).readAllBytes(), StandardCharsets.UTF_8).split("\n");
                    library = rows[1]; // the compiler
                    for (String row : rows) if (row.startsWith("C\t")) libraryCallers.add(row.substring(2).replace('/', '.'));
                }
                var callers = archive.getEntry("META-INF/able-jvm-shared-callers");
                if (callers != null) for (String line : new String(archive.getInputStream(callers).readAllBytes(), StandardCharsets.UTF_8).split("\n")) {
                    String[] row = line.split("\t");
                    if (row.length == 2) sharedCallers.put(row[0], row[1]);
                }
                var entry = archive.getEntry(metadata);
                if (entry == null) return;
                String[] lines = new String(archive.getInputStream(entry).readAllBytes(), StandardCharsets.UTF_8).split("\n");
                if (!lines[0].equals("ABLE-JVM-INTERFACE-PROOFS-5")) return;
                for (String line : lines) {
                    String[] row = line.split("\t", -1);
                    if (row.length == 4 && (row[0].equals("C") || row[0].equals("E"))
                            && digest(row[3]))
                        candidates.put(row[1], new Candidate(row[2], row[3], row[0].equals("E")));
                }
            } catch (Exception ignored) { candidates.clear(); }
        }
        private ZipFile open() throws Exception {
            return new ZipFile(Path.of(source.toURI()).toFile());
        }
        synchronized byte[] image(String name) throws Exception {
            byte[] known = images.get(name);
            if (known != null) return known;
            try (ZipFile archive = open()) {
                var entry = archive.getEntry(name.replace('.', '/') + ".class");
                if (entry == null) throw new IOException("missing nominal class image");
                byte[] bytes = archive.getInputStream(entry).readAllBytes();
                images.put(name, bytes);
                return bytes;
            }
        }
    }

    // Retain actual canonical carrier owners, rather than chaining every
    // preceding Program loader. Identical declaration graphs can then preserve
    // live values across a namespace update, including private call boundaries.
    static java.util.List<Class<?>> signatureOwners(Class<?> program) {
        Set<Class<?>> owners = new HashSet<>();
        for (var method : ProgramParts.declaredMethods(program)) {
            if (!java.lang.reflect.Modifier.isStatic(method.getModifiers())) continue;
            var types = new java.util.ArrayList<Class<?>>(java.util.List.of(method.getParameterTypes()));
            types.add(method.getReturnType());
            for (Class<?> type : types) {
                if (!type.isPrimitive() && type.getClassLoader() != null
                        && artifact(type).contents().candidates.containsKey(type.getName())) owners.add(type);
            }
        }
        return owners.stream().sorted(java.util.Comparator.comparing(Class::getName)).toList();
    }

    private final Artifact local;
    private final Artifact inherited;
    private final boolean linked; // the anchor is a program local links to
    private final ClassLoader parent;
    private final Set<String> runtime;
    private final Map<String, Class<?>> sharedArrays;
    private final Set<String> approved = new HashSet<>();
    private final Set<String> rejected = new HashSet<>();

    public NominalClasses(URL source, Class<?> anchor, ClassLoader parent, Set<String> runtime,
            Map<String, Class<?>> sharedArrays) {
        this(new Artifact(source, false), anchor, parent, runtime, sharedArrays, false);
    }

    /** The same archive's classes, looked up in another anchor's program. */
    NominalClasses against(Class<?> anchor, boolean linked) {
        return new NominalClasses(local, anchor, anchor.getClassLoader(), runtime, sharedArrays, linked);
    }

    private NominalClasses(Artifact local, Class<?> anchor, ClassLoader parent, Set<String> runtime,
            Map<String, Class<?>> sharedArrays, boolean linked) {
        this.linked = linked;
        this.local = local;
        inherited = artifact(anchor);
        this.parent = parent;
        this.runtime = runtime;
        this.sharedArrays = sharedArrays;
    }

    /**
     * Where to look for a class: a library's in the linked programs first,
     * whose code uses them; another in the owners of the values at hand.
     */
    static java.util.List<NominalClasses> inOrder(String name, java.util.List<NominalClasses> owners, java.util.List<NominalClasses> libraries) {
        if (libraries.isEmpty()) return owners;
        boolean library = libraryName.matcher(name).lookingAt();
        var result = new java.util.ArrayList<>(library ? libraries : owners);
        result.addAll(library ? owners : libraries);
        return result;
    }
    private static final Pattern libraryName = Pattern.compile("able\\.prog\\.[SIU]_p61626c652e");

    public synchronized Class<?> sharedClass(String name) {
        Map<String, Class<?>> graph = sharedGraph(name);
        return graph == null ? null : graph.get(name);
    }

    public synchronized Map<String, Class<?>> sharedGraph(String name) {
        if (!local.contents().candidates.containsKey(name) || rejected.contains(name)) return null;
        try {
            if (requiresOriginal(name)) {
                if (linked) return null; // equal images can belong to different definitions
                var graph = new HashMap<String,Class<?>>();
                Class<?> original = Class.forName(name, false, parent);
                if (!originalGraph(original, graph)) { rejected.add(name); return null; }
                return graph;
            }
            Set<String> pending = new HashSet<>();
            if (!verify(name, pending, inherited.contents())) { rejected.add(name); return null; }
            Class<?> result = Class.forName(name, false, parent);
            var source = result.getProtectionDomain().getCodeSource();
            if (source == null) return null;
            Contents actual = artifact(result).contents();
            Set<String> verified = new HashSet<>();
            if (!verify(name, verified, actual)) return null;
            Map<String, Class<?>> graph = new HashMap<>();
            for (String dependency : verified) {
                Class<?> value = Class.forName(dependency, false, result.getClassLoader());
                if (!verifiedOwner(dependency, value)) return null;
                graph.put(dependency, value);
            }
            approved.addAll(pending);
            return graph;
        } catch (Exception | LinkageError exc) { rejected.add(name); return null; }
    }

    /**
     * Whether this archive's program can need the archive of type: always, when
     * type only stands for its archive; else when the program has the class too.
     */
    boolean uses(Class<?> type) {
        if (ProgramParts.programClass(type.getName())) return true;
        Candidate theirs = artifact(type).contents().candidates.get(type.getName());
        if (theirs == null) return true;
        Candidate mine = local.contents().candidates.get(type.getName());
        return mine != null && (mine.reference() || mine.sameImage(theirs));
    }

    public boolean requiresOriginal(String name) {
        Candidate value = local.contents().candidates.get(name);
        return value != null && value.reference();
    }

    // An explicit foreign reference retains the defining object's behavior.
    // Its body keeps its own loader; only checked ABI dependencies enter this
    // loader. In particular, do not substitute the helper's Program for the
    // original Error implementation's private functions or global state.
    private boolean originalGraph(Class<?> value, Map<String,Class<?>> graph) throws Exception {
        String name = value.getName();
        if (runtime.contains(name) || !name.startsWith("able.prog.")) return true;
        if (sharedArrays.containsKey(name)) return sharedArrays.get(name) == value;
        Class<?> previous = graph.get(name);
        if (previous != null) return previous == value;
        Candidate expected = local.contents().candidates.get(name);
        Contents actual = artifact(value).contents();
        Candidate defined = actual.candidates.get(name);
        if (expected == null || !expected.sameImage(defined) || defined.reference()
                || !digest(actual.image(name)).equals(expected.digest())) return false;
        if (!expected.reference()) {
            Set<String> verified = new HashSet<>();
            if (!verify(name, verified, actual)) return false;
            for (String dependency : verified) {
                Class<?> type = Class.forName(dependency, false, value.getClassLoader());
                if (!verifiedOwner(dependency, type)) return false;
                Class<?> conflict = graph.putIfAbsent(dependency, type);
                if (conflict != null && conflict != type) return false;
            }
            return true;
        }
        graph.put(name, value);
        Set<Class<?>> dependencies = new HashSet<>();
        if (value.getSuperclass() != null) dependencies.add(value.getSuperclass());
        dependencies.addAll(java.util.List.of(value.getInterfaces()));
        for (var field : value.getDeclaredFields()) dependencies.add(field.getType());
        for (var method : value.getDeclaredMethods()) {
            dependencies.add(method.getReturnType());
            dependencies.addAll(java.util.List.of(method.getParameterTypes()));
        }
        for (var constructor : value.getDeclaredConstructors())
            dependencies.addAll(java.util.List.of(constructor.getParameterTypes()));
        for (Class<?> type : dependencies)
            if (local.contents().candidates.containsKey(type.getName()) && !originalGraph(type, graph)) return false;
        return true;
    }

    private boolean verifiedOwner(String name, Class<?> value) throws Exception {
        Class<?> array = sharedArrays.get(name);
        if (array != null) return array == value;
        Candidate expected = local.contents().candidates.get(name);
        Contents owner = artifact(value).contents();
        return expected != null && borrowable(expected, owner.candidates.get(name))
            && digest(owner.image(name)).equals(expected.digest());
    }

    // A reference row asks for the ancestor's own class. Inside a checked graph
    // (a retained struct's interface field, say) the identical image the
    // ancestor defined itself is exactly that class.
    private static boolean borrowable(Candidate mine, Candidate theirs) {
        return mine.equals(theirs) || mine.reference() && theirs != null && !theirs.reference() && mine.sameImage(theirs);
    }

    private boolean verify(String name, Set<String> pending, Contents ancestor) throws Exception {
        if (runtime.contains(name) || !name.startsWith("able.prog.")) return true;
        Contents own = local.contents();
        if (name.equals("able.prog.Program") || name.startsWith("able.prog.Program$"))
            return own.codeContext != null && own.codeContext.equals(ancestor.codeContext);
        if (pending.contains(name)) return true;
        Candidate mine = own.candidates.get(name), theirs = ancestor.candidates.get(name);
        if (mine == null || !borrowable(mine, theirs)) return false;
        byte[] bytes = own.image(name);
        if (!digest(bytes).equals(mine.digest()) || !digest(ancestor.image(name)).equals(mine.digest())) return false;
        pending.add(name);
        // Equal functions of the library or of source packages can run in either Program.
        boolean library = linked && own.library.equals(ancestor.library)
            && own.libraryCallers.contains(name) && ancestor.libraryCallers.contains(name)
            || own.sharedCallers.containsKey(name) && own.sharedCallers.get(name).equals(ancestor.sharedCallers.get(name));
        for (String dependency : dependencies(bytes)) {
            if (library && (dependency.equals("able.prog.Program") || dependency.startsWith("able.prog.Program$"))) continue;
            if (!verify(dependency, pending, ancestor)) return false;
        }
        return true;
    }

    /**
     * The package that declares a nominal class. A class of an imported package
     * names it (`S_p<hex>_Name`); the others belong to the loader's own package.
     */
    static String packageOf(Class<?> type) { return packages.get(type).orElse(null); }
    private static final ClassValue<java.util.Optional<String>> packages = new ClassValue<>() {
        protected java.util.Optional<String> computeValue(Class<?> type) {
            return java.util.Optional.ofNullable(declaringPackage(type));
        }
    };

    /** The end of the package's hex name in an imported package's class name, or 0. */
    private static int packageEnd(String name) {
        if (!name.startsWith("S_p")) return 0;
        int end = 3;
        while (end + 1 < name.length() && Character.digit(name.charAt(end), 16) >= 0 && Character.digit(name.charAt(end + 1), 16) >= 0) end += 2;
        return end > 3 && end < name.length() && (name.charAt(end) == '_' || name.charAt(end) == 'd') ? end : 0;
    }

    /** A nominal class's name within its package: the type's name, then `_` and its arguments. */
    static String localName(Class<?> type) {
        String name = type.getSimpleName();
        int end = packageEnd(name);
        if (end != 0) return name.substring(end + 1);
        if (!name.startsWith("S_")) return name;
        // A package that a program defined has the digest of its declaration there.
        return name.length() > 68 && name.charAt(2) == 'd' && name.charAt(67) == '_' && digest(name.substring(3, 67)) ? name.substring(68) : name.substring(2);
    }

    private static String declaringPackage(Class<?> type) {
        String name = type.getSimpleName();
        int end = packageEnd(name);
        if (end != 0) return new String(HexFormat.of().parseHex(name.substring(3, end)), java.nio.charset.StandardCharsets.UTF_8);
        if (type.getClassLoader() instanceof DynLocals.Context context && !context.ablePackage().isEmpty()) return context.ablePackage();
        return DynSource.entryPackage(type);
    }

    static String digest(byte[] bytes) {
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes));
        } catch (java.security.NoSuchAlgorithmException impossible) { throw new AssertionError(impossible); }
    }

    // Descriptors contain dependencies even when there is no CONSTANT_Class
    // entry (notably abstract methods). Check both forms before sharing a graph.
    static Set<String> dependencies(byte[] bytes) throws IOException {
        var input = new DataInputStream(new ByteArrayInputStream(bytes));
        if (input.readInt() != 0xcafebabe) throw new IOException("invalid nominal class");
        input.readInt();
        int count = input.readUnsignedShort();
        String[] text = new String[count];
        int[] names = new int[count];
        for (int i = 1; i < count; i++) {
            switch (input.readUnsignedByte()) {
                case 1 -> text[i] = input.readUTF();
                case 3, 4, 9, 10, 11, 12, 17, 18 -> input.skipNBytes(4);
                case 5, 6 -> { input.skipNBytes(8); i++; }
                case 7 -> names[i] = input.readUnsignedShort();
                case 8, 16, 19, 20 -> input.skipNBytes(2);
                case 15 -> input.skipNBytes(3);
                default -> throw new IOException("invalid nominal constant pool");
            }
        }
        Set<String> result = new HashSet<>();
        Pattern descriptors = Pattern.compile("L(able/prog/[^;]+);");
        for (int i = 1; i < count; i++) {
            if (names[i] != 0 && text[names[i]].startsWith("able/prog/")) result.add(text[names[i]].replace('/', '.'));
            if (text[i] != null) {
                var matcher = descriptors.matcher(text[i]);
                while (matcher.find()) result.add(matcher.group(1).replace('/', '.'));
            }
        }
        return result;
    }
}
