package able.prog;

import java.lang.invoke.*;
import java.lang.reflect.Modifier;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.*;
import java.util.concurrent.ConcurrentHashMap;
import java.util.zip.ZipFile;

/** Package-owned functions, including private declarations, linked natively. */
public final class DynLocals {
    private DynLocals() {}
    public interface Context extends ForeignInterfaces.Context {
        boolean published();
        void markPublished();
        List<Class<?>> declarationOwners();
        /** Whether another version of its package has replaced this program, or the one it was compiled for. */
        boolean ended();
        void end();
    }
    private static final ConcurrentHashMap<String,Dyn.Symbol> symbols = new ConcurrentHashMap<>();
    private static final ClassValue<Map<String,String>> declarations = new ClassValue<>() {
        protected Map<String,String> computeValue(Class<?> owner) {
            try (var jar = new ZipFile(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = jar.getEntry("META-INF/able-jvm-local-abi");
                if (entry == null) return Map.of();
                String text = new String(jar.getInputStream(entry).readAllBytes(),StandardCharsets.UTF_8);
                String header = "ABLE-JVM-ABI-1\n";
                if (!text.startsWith(header)) throw new IllegalStateException("invalid local function metadata");
                Map<String,String> result = new HashMap<>();
                for (String line : text.substring(header.length()).split("\n")) {
                    if (line.isEmpty()) continue;
                    String[] row = line.split("\t",-1);
                    if (row.length != 2 || result.putIfAbsent(row[0],row[1]) != null)
                        throw new IllegalStateException("invalid local function declaration");
                }
                return Map.copyOf(result);
            } catch (Exception failure) { throw new IllegalStateException("cannot read local function declarations",failure); }
        }
    };

    public static CallSite link(MethodHandles.Lookup caller, String name, MethodType type, String mode) {
        ClassLoader loader = ScopedGlobals.original(caller).lookupClass().getClassLoader();
        if (!(loader instanceof Context)) {
            try {
                Class<?> owner = Class.forName("able.prog.Program",false,loader);
                String shape = declarations.get(owner).get(name);
                if (shape == null) throw new IllegalStateException("missing root declaration "+name);
                return new Dyn.Symbol(name).linkInitial(type,mode,caller.lookupClass(),target(owner,name),shape.isEmpty()?null:shape,owner);
            } catch (ReflectiveOperationException failure) { throw new IllegalStateException("cannot link root declaration "+name,failure); }
        }
        Context context = (Context)loader;
        String key = context.ablePackage()+"."+name;
        Dyn.Symbol symbol = symbols.computeIfAbsent(key,Dyn.Symbol::new);
        if (context.published()) return symbol.linkOwned(type,mode,caller.lookupClass());
        try {
            Class<?> owner = Class.forName("able.prog.Program",false,loader);
            String shape = declarations.get(owner).get(name);
            // A retained stateful function keeps its producing loader. During a new
            // initializer it is already published, even though this unit is not.
            if (shape == null) return symbol.linkOwned(type,mode,caller.lookupClass());
            return symbol.linkInitial(type,mode,caller.lookupClass(),target(owner,name),shape.isEmpty()?null:shape,owner);
        } catch (ReflectiveOperationException failure) { throw new IllegalStateException("cannot link local declaration "+name,failure); }
    }

    /** Resolve a retained declaration capability, never the consumer namespace. */
    public static CallSite linkImported(MethodHandles.Lookup caller, String ignored, MethodType type,
            String identity, String name, String mode) {
        if (!(caller.lookupClass().getClassLoader() instanceof Context context))
            throw new IllegalStateException("imported producer requires its retained executable scope");
        Class<?> owner = DynDeclarationImports.findOwner(context.declarationOwners(),identity);
        if (owner == null || !(owner.getClassLoader() instanceof Context producer))
            throw new IllegalStateException("imported producer executable scope is unavailable");
        String key = producer.ablePackage()+"."+name;
        return symbols.computeIfAbsent(key,Dyn.Symbol::new).linkOwned(type,mode,caller.lookupClass());
    }

    public static CallSite functionValue(MethodHandles.Lookup caller, String ignored, MethodType type,
            String identity, String name, String key, String declaration, String descriptor, Class<?> facade)
            throws ReflectiveOperationException {
        if (!(caller.lookupClass().getClassLoader() instanceof Context context))
            throw new IllegalStateException("producer function value requires its retained executable scope");
        Class<?> owner=DynDeclarationImports.findOwner(context.declarationOwners(),identity);
        if (owner==null || !(owner.getClassLoader() instanceof Context producer))
            throw new IllegalStateException("producer function value executable scope is unavailable");
        var plan=new DynReferences.ValuePlan(type,facade,caller.lookupClass(),key,declaration,descriptor);
        return symbols.computeIfAbsent(producer.ablePackage()+"."+name,Dyn.Symbol::new)
            .linkFunctionValue(type,caller.lookupClass(),plan);
    }

    private static MethodHandle target(Class<?> owner, String name) throws IllegalAccessException {
        for (var method : ProgramParts.declaredMethods(owner))
            if (method.getName().equals(name) && Modifier.isStatic(method.getModifiers()))
                return MethodHandles.publicLookup().unreflect(method);
        throw new IllegalStateException("missing native local declaration "+name);
    }

    private static final ConcurrentHashMap<String,Set<String>> publishedNames = new ConcurrentHashMap<>();
    private record Definition(MethodHandle target, String shape) {}

    /** The programs whose functions the package's names stand for. */
    static List<Class<?>> owners(String pkg) {
        var result = new java.util.ArrayList<Class<?>>();
        for (String name : publishedNames.getOrDefault(pkg,Set.of())) {
            Dyn.Symbol symbol = symbols.get(pkg+"."+name);
            if (symbol != null && symbol.owner() != null) result.add(symbol.owner());
        }
        return result;
    }

    static final class Publication {
        private final Class<?> owner;
        private final Context context;
        private final Map<String,Definition> current;
        private final Set<String> replaced;
        Publication(Class<?> owner, Context context, Map<String,Definition> current, Set<String> replaced) {
            this.owner=owner;this.context=context;this.current=current;this.replaced=replaced;
        }
        void publish() {
            if (context == null) return;
            String pkg = context.ablePackage();
            Set<String> previous = publishedNames.getOrDefault(pkg,Set.of());
            Set<String> next = new HashSet<>(previous);
            for (String name : previous) {
                // Stateful declarations keep their original executable bodies.
                // Absence from a later unit does not remove their package binding.
                if (current.containsKey(name) || replaced != null && !replaced.contains(name)) continue;
                next.remove(name);
                Dyn.Symbol symbol = symbols.get(pkg+"."+name);
                if (symbol != null) symbol.update(null,null,null);
            }
            next.addAll(current.keySet());
            publishedNames.put(pkg,Set.copyOf(next));
            for (var entry : current.entrySet()) {
                Definition value = entry.getValue();
                symbols.computeIfAbsent(pkg+"."+entry.getKey(),Dyn.Symbol::new)
                    .update(value.target(),value.shape(),owner);
            }
            context.markPublished();
        }
    }

    // Resolve every native target before committing globals or changing sites.
    static Publication prepare(Class<?> owner, Set<String> replaced) {
        if (!(owner.getClassLoader() instanceof Context context)) return new Publication(owner,null,Map.of(),replaced);
        Map<String,Definition> targets = new HashMap<>();
        for (var entry : declarations.get(owner).entrySet()) {
            String name=entry.getKey(),shape=entry.getValue();
            try { targets.put(name,new Definition(target(owner,name),shape.isEmpty()?null:shape)); }
            catch (IllegalAccessException failure) { throw new IllegalStateException("cannot prepare local declaration "+name,failure); }
        }
        return new Publication(owner,context,Map.copyOf(targets),replaced);
    }
}
