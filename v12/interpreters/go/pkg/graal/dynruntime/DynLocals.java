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
        /** The package made at run time that it belongs to, or null. */
        DynPackage home();
    }
    private static final ClassValue<Map<String,String>> declarations = new ClassValue<>() {
        protected Map<String,String> computeValue(Class<?> owner) {
            try { return read(Path.of(owner.getProtectionDomain().getCodeSource().getLocation().toURI())); }
            catch (java.net.URISyntaxException failure) { throw new IllegalStateException("cannot read local function declarations",failure); }
        }
    };
    /** The functions of a program that only its package can name, with their signatures. */
    private static Map<String,String> read(Path archive) {
            try (var jar = new ZipFile(archive.toFile())) {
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
            } catch (java.io.IOException failure) { throw new IllegalStateException("cannot read local function declarations",failure); }
    }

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
        Dyn.Symbol symbol = DynSpace.of(ScopedGlobals.original(caller).lookupClass()).local(key);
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
        return imported(producer,caller).local(key).linkOwned(type,mode,caller.lookupClass());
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
        return imported(producer,caller).local(producer.ablePackage()+"."+name)
            .linkFunctionValue(type,caller.lookupClass(),plan);
    }

    // Only the code of a removed package still finds it (spec 6.10).
    private static DynSpace imported(Context producer, MethodHandles.Lookup caller) {
        return producer.home() != null && producer.home() == DynSpace.home(caller.lookupClass()) ? producer.home().space : DynSpace.live;
    }

    private static MethodHandle target(Class<?> owner, String name) throws IllegalAccessException {
        for (var method : ProgramParts.declaredMethods(owner))
            if (method.getName().equals(name) && Modifier.isStatic(method.getModifiers()))
                return MethodHandles.publicLookup().unreflect(method);
        throw new IllegalStateException("missing native local declaration "+name);
    }

    private record Definition(MethodHandle target, String shape) {}

    /** The programs whose functions the package's names stand for. */
    static List<Class<?>> owners(DynSpace space, String pkg) { return owners(space,pkg,Set.of()); }
    /** The same, for the names that the next program leaves as they are. */
    static List<Class<?>> owners(DynSpace space, String pkg, Path next, Set<String> replaced) {
        var names = new HashSet<>(replaced);
        names.addAll(read(next).keySet());
        return owners(space,pkg,names);
    }
    private static List<Class<?>> owners(DynSpace space, String pkg, Set<String> except) {
        var result = new java.util.ArrayList<Class<?>>();
        for (String name : space.localNames.getOrDefault(pkg,Set.of())) {
            if (except.contains(name)) continue;
            Dyn.Symbol symbol = space.locals.get(pkg+"."+name);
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
            DynSpace space = DynSpace.of(owner);
            Set<String> previous = space.localNames.getOrDefault(pkg,Set.of());
            Set<String> next = new HashSet<>(previous);
            for (String name : previous) {
                // Stateful declarations keep their original executable bodies.
                // Absence from a later unit does not remove their package binding.
                if (current.containsKey(name) || replaced != null && !replaced.contains(name)) continue;
                next.remove(name);
                Dyn.Symbol symbol = space.locals.get(pkg+"."+name);
                if (symbol != null) symbol.update(null,null,null);
            }
            next.addAll(current.keySet());
            space.localNames.put(pkg,Set.copyOf(next));
            for (var entry : current.entrySet()) {
                Definition value = entry.getValue();
                space.local(pkg+"."+entry.getKey())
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
            if (name.equals("$eval")) continue; // nothing calls it
            try { targets.put(name,new Definition(target(owner,name),shape.isEmpty()?null:shape)); }
            catch (IllegalAccessException failure) { throw new IllegalStateException("cannot prepare local declaration "+name,failure); }
        }
        return new Publication(owner,context,Map.copyOf(targets),replaced);
    }
}
