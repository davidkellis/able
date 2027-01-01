package able.prog;

import java.io.IOException;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Base64;
import java.util.HashMap;
import java.util.Map;
import java.util.LinkedHashMap;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.zip.ZipFile;

/** Cold producer-owned specialization. Installed calls use ordinary native targets. */
public final class DynGenerics {
    private DynGenerics() {}
    record Target(MethodHandle method, String declaration, Class<?> owner, String entry) {}
    record Request(String body, List<Integer> open) {}

    private static final ClassValue<Map<String,Request>> requests = new ClassValue<>() {
        protected Map<String,Request> computeValue(Class<?> caller) {
            try (var jar = new ZipFile(Path.of(caller.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-generic-requests");
                if (entry == null) return Map.of();
                String text;
                try (var input = jar.getInputStream(entry)) {
                    text = new String(input.readAllBytes(), StandardCharsets.UTF_8);
                }
                String header = "ABLE-JVM-GENERIC-REQUESTS-2\n";
                if (!text.startsWith(header)) throw new IOException("invalid generic request metadata");
                var result = new HashMap<String,Request>();
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t", -1);
                    if (row.length != 3) throw new IOException("invalid generic request record");
                    var open = new ArrayList<Integer>();
                    if (!row[2].isEmpty()) for (String index : row[2].split(",")) open.add(Integer.valueOf(index));
                    var request = new Request(new String(Base64.getDecoder().decode(row[1]), StandardCharsets.UTF_8), List.copyOf(open));
                    if (result.putIfAbsent(row[0], request) != null)
                        throw new IOException("invalid generic request record");
                }
                return Map.copyOf(result);
            } catch (IOException | java.net.URISyntaxException | IllegalArgumentException failure) {
                throw new IllegalStateException("cannot read generic call context", failure);
            }
        }
    };

    static Request request(Class<?> caller, String key) {
        if (key == null) return null;
        Request result = requests.get(caller).get(key);
        if (result == null) throw new IllegalStateException("generic call context is unavailable");
        return result;
    }

    // Late callable values supply the symbol, while the compiler owns every
    // argument/result graph. No source-name selection consults the result.
    static String forSymbol(String body, String name) {
        String prefix = "{\"version\":1,";
        if (body == null || !body.startsWith(prefix))
            throw new IllegalStateException("invalid retained call context");
        if (body.startsWith(prefix + "\"name\":")) return body;
        String escaped = name.replace("\\", "\\\\").replace("\"", "\\\"");
        return prefix + "\"name\":\"" + escaped + "\"," + body.substring(prefix.length());
    }

    /** The call context body for a call of name instead. */
    static String renamed(String body, String name) {
        String prefix = "{\"version\":1,";
        if (!body.startsWith(prefix+"\"name\":")) return forSymbol(body,name);
        int start = prefix.length()+7, end = start+1;
        while (end < body.length() && body.charAt(end)!='\"') {
            if (body.charAt(end)=='\\') end++;
            end++;
        }
        if (end >= body.length()) throw new KernelFailure("CallError","invalid call context");
        return body.substring(0,start)+"\""+name+"\""+body.substring(end+1);
    }

    /** method: a public method shares the name. contracts: `interface package:struct`, for a method of implementations. */
    record Export(boolean method, List<String> contracts) {}

    /** Exported pool names. */
    static java.util.Map<String,Export> exports(Path jar) throws IOException {
        try (var archive = new ZipFile(jar.toFile())) {
            var entry = archive.getEntry("META-INF/able-jvm-generic-exports");
            if (entry == null) return java.util.Map.of();
            String text;
            try (var input = archive.getInputStream(entry)) {
                text = new String(input.readAllBytes(), StandardCharsets.UTF_8);
            }
            String header = "ABLE-JVM-GENERIC-EXPORTS-1\n";
            if (!text.startsWith(header)) throw new IOException("invalid dynamic generic exports");
            var names = new java.util.TreeMap<String,Export>();
            for (String name : text.substring(header.length()).split("\n"))
                if (!name.isEmpty()) {
                    String[] row = name.split("\t");
                    names.put(row[0], new Export(row.length > 1, row.length > 2 ? List.of(row[2].split(",")) : List.of()));
                }
            return names;
        }
    }

    static final class Template implements DynGenericProfiles.Specializer {
        final String pkg, name;
        boolean method;
        List<String> contracts = List.of();
        final DynDeclarations.Snapshot snapshot;
        final Class<?> source;
        final List<Class<?>> owners;
        Template(String pkg, String name, DynDeclarations.Snapshot snapshot,
                Class<?> source, List<Class<?>> previousOwners) {
            if (snapshot == null) throw new IllegalStateException("generic definition lacks declarations");
            this.pkg = pkg; this.name = name; this.snapshot = snapshot; this.source = source;
            var retained = new LinkedHashSet<Class<?>>();
            retained.add(source); retained.addAll(previousOwners);
            owners = new ArrayList<>(retained);
        }

        Target specialize(String request, Class<?> caller) {
            return specialize(request, "", caller, List.of());
        }

        public Target specialize(String request, String arguments, Class<?> caller, List<Class<?>> carriers) {
            if (request == null || request.isEmpty())
                throw new IllegalStateException("dynimport " + pkg + "." + name + " needs a generic call context");
            return Specializations.of(caller).get(request, arguments, this, source, carriers,
                () -> compile(request, arguments, caller, carriers),
                (what, cause) -> new IllegalStateException("dynamic specialization " + what + (cause == null ? "" : ": " + cause.getMessage()), cause));
        }

        private Target compile(String request, String arguments, Class<?> caller, List<Class<?>> argumentOwners) throws Exception {
            Path jar = Dyn.compileSpecialization(snapshot, request, arguments, source);
            try (var transaction = DynGlobals.begin(DynSpace.of(source))) {
                var carriers = new ArrayList<>(owners);
                carriers.add(caller);
                carriers.addAll(argumentOwners);
                Class<?> owner = DynLoader.loadHelper(jar, pkg, carriers, source);
                String entry = "$dynamic_generic_entry";
                String declaration = DynDeclarations.readABI(jar).get(entry);
                if (declaration == null) throw new IllegalStateException("specialization lacks native export " + name);
                for (var method : ProgramParts.declaredMethods(owner)) {
                    if (!method.getName().equals(entry)) continue;
                    MethodHandle target = MethodHandles.publicLookup().unreflect(method);
                    transaction.commit();
                    // Helper functions keep their live package bindings. Merely
                    // specializing must not publish a second namespace version.
                    if (owner.getClassLoader() instanceof DynLocals.Context context) context.markPublished();
                    return new Target(target, declaration.isEmpty() ? null : declaration, owner, entry);
                }
                throw new IllegalStateException("specialization lacks native method " + name);
            }
        }
    }
}
