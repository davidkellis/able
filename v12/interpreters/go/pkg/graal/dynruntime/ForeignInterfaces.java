package able.prog;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.ref.WeakReference;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicReference;
import java.util.regex.Pattern;
import java.util.zip.ZipFile;

/** Cold proof selection and linking. Generated view methods invoke exact handles. */
public final class ForeignInterfaces {
    public interface Context { String ablePackage(); }
    public static final class Selection {
        public final View view;
        public final String failure;
        Selection(View view, String failure) { this.view = view; this.failure = failure; }
    }
    private record Proof(String target, String owner, Access access, String name,
                         String view, String identity, Set<String> dominates, String symbol) {}
    // Who uses an implementation (spec 13.5): its own package, the packages that
    // import it, or everyone, since it is declared with the interface or type.
    enum Access {
        PRIVATE, IMPORTED, HOME;
        boolean grants(String owner, String own, Set<String> visible) {
            return owner.isEmpty() || owner.equals(own) || this == HOME || this == IMPORTED && visible.contains(owner);
        }
    }
    private record Slot(String descriptor, String semantic, boolean self, String selfIdentity, String classes) {}
    private record Linked(String slots, WeakReference<Class<?>> target, WeakReference<Class<?>> caller, WeakReference<Plan> plan) {}
    private record Plan(MethodHandle[] methods, MethodHandle[] invokers, MethodHandle payload, MethodHandle carrier, MethodHandle identity) {}
    // One current executable owner per namespace declaration slot. Replacing
    // a slot releases its old owner; already captured views retain their own code.
    static record ProofHint(String carrier, String origin, String target, String owner,
                            Access access, String name, String identity, boolean unresolved,
                            String view, Set<String> dominates, String symbol,
                            WeakReference<Class<?>> type, Object program) {
        Class<?> source() { return (Class<?>) (program instanceof WeakReference<?> reference ? reference.get() : program); }
        /** Whether no value can ask for this proof any more. */
        boolean gone() { return type != null && type.get() == null; }
    }
    // A package's changed struct is another class. The values of the old one
    // need the proofs that the package gave it for as long as they live, and no
    // longer: the class keeps the program, the package's list only refers to both.
    // For the class of another package the list keeps the program.
    private static final Pattern declared = Pattern.compile("(?:able\\.prog\\.|able_prog_)[SIU]_(?!p61626c652e)"); // not of a package able.*
    private static final ClassValue<ConcurrentHashMap<String, Class<?>>> proving = new ClassValue<>() {
        protected ConcurrentHashMap<String, Class<?>> computeValue(Class<?> type) { return new ConcurrentHashMap<>(); }
    };
    private record Choice(Proof proof, ProofHint published) {}

    /** The rows of one program about its classes, by class, and all its proofs. */
    private static final class Metadata {
        final Map<String, List<String[]>> types = new HashMap<>();
        final List<String[]> proofs = new ArrayList<>();
        Metadata(Class<?> type) {
            try {
                var source = type.getProtectionDomain().getCodeSource();
                if (source == null) throw new IllegalStateException("missing nominal source archive");
                try (ZipFile archive = new ZipFile(Path.of(source.getLocation().toURI()).toFile())) {
                    var entry = archive.getEntry("META-INF/able-jvm-interface-proofs");
                    if (entry == null) throw new IllegalStateException("missing nominal interface proof metadata");
                    try (var reader = new BufferedReader(new InputStreamReader(archive.getInputStream(entry), StandardCharsets.UTF_8))) {
                        if (!"ABLE-JVM-INTERFACE-PROOFS-5".equals(reader.readLine())) throw new IllegalStateException("invalid nominal interface proof metadata");
                        String line;
                        while ((line = reader.readLine()) != null) {
                            if (line.startsWith("C\t") || line.startsWith("E\t")) continue; // the class images, for NominalClasses
                            String[] row = line.split("\t", -1);
                            if (row.length > 1) types.computeIfAbsent(row[1], name -> new ArrayList<>()).add(row);
                            if (row[0].equals("P") || row[0].equals("U")) proofs.add(row);
                        }
                    }
                }
            } catch (Exception exc) { throw new IllegalStateException(exc.getMessage(), exc); }
        }
    }
    // All classes of a program ask for it when they are first used, and seldom later.
    private static final ClassValue<AtomicReference<WeakReference<Metadata>>> read = new ClassValue<>() {
        protected AtomicReference<WeakReference<Metadata>> computeValue(Class<?> program) { return new AtomicReference<>(new WeakReference<>(null)); }
    };
    private static Metadata metadata(Class<?> type) {
        Class<?> owner = NominalClasses.program(type);
        var held = read.get(owner);
        Metadata known = held.get().get();
        if (known == null) held.set(new WeakReference<>(known = new Metadata(owner)));
        return known;
    }

    // Read the defining archive, never a parent's resource of the same name.
    // An older producer without this optional inventory proves no defaults.
    private static final ClassValue<Map<String, String>> defaults = new ClassValue<>() {
        protected Map<String, String> computeValue(Class<?> type) {
            try {
                var source = type.getProtectionDomain().getCodeSource();
                if (source == null) return Map.of();
                try (ZipFile archive = new ZipFile(Path.of(source.getLocation().toURI()).toFile())) {
                    var entry = archive.getEntry("META-INF/able-jvm-generic-defaults");
                    if (entry == null) return Map.of();
                    try (var reader = new BufferedReader(new InputStreamReader(archive.getInputStream(entry), StandardCharsets.UTF_8))) {
                        if (!"ABLE-JVM-GENERIC-DEFAULTS-1".equals(reader.readLine())) throw new IllegalStateException("invalid captured generic default metadata");
                        Map<String, String> found = new HashMap<>();
                        String line;
                        while ((line = reader.readLine()) != null) {
                            if (line.isEmpty()) continue;
                            String[] row = line.split("\t", -1);
                            if (row.length != 3) throw new IllegalStateException("invalid captured generic default record");
                            if (!row[0].equals(type.getName())) continue;
                            String prior = found.putIfAbsent(row[1], row[2]);
                            if (prior != null && !prior.equals(row[2])) throw new IllegalStateException("conflicting captured generic default proofs");
                        }
                        return Map.copyOf(found);
                    }
                }
            } catch (Exception exc) { throw new IllegalStateException(exc.getMessage(), exc); }
        }
    };

    // ClassValue ownership lets an old source snapshot and its dictionaries die
    // with its loader. No global registry retains every dynamic generation.
    private static final ClassValue<Inventory> inventories = new ClassValue<>() {
        protected Inventory computeValue(Class<?> type) { return new Inventory(type); }
    };
    private static final class Inventory {
        final Class<?> type;
        final Set<String> captured = new HashSet<>();
        final List<Proof> proofs = new ArrayList<>();
        final List<Proof> unresolved = new ArrayList<>();
        final Map<String, Slot> slots = new HashMap<>();
        // A plan lives as long as a view or a call site uses it. Its consumer
        // can be of another loader, which this class must not keep.
        private final ArrayDeque<Linked> plans = new ArrayDeque<>();
        final ConcurrentHashMap<String, MethodHandle> constructors = new ConcurrentHashMap<>();
        boolean nominal;
        String origin;
        String failure;

        Inventory(Class<?> type) {
            this.type = type;
            try {
                for (String[] row : metadata(type).types.getOrDefault(type.getName(), List.of())) {
                    switch (row[0]) {
                        case "N" -> { nominal = true; origin = row[2]; }
                        case "C" -> { }
                        case "V" -> captured.add(row[2]);
                        case "P" -> proofs.add(new Proof(row[2], row[3], Access.valueOf(row[4]), row[5], row[6], row[7], Set.of(row[8].split(",")), row[10]));
                        case "U" -> unresolved.add(new Proof(row[2], row[3], Access.valueOf(row[4]), row[5], "", "", Set.of(), row[7]));
                        case "S" -> {
                            Slot slot = new Slot(row[3], row[4], Boolean.parseBoolean(row[5]), row[6], row[7]);
                            slots.put(row[2] + row[3], slot);
                            if (slot.self()) slots.put(selfSlotKey(row[2], row[3], slot.selfIdentity()), slot);
                        }
                        default -> throw new IllegalStateException("invalid nominal interface proof record");
                    }
                }
            } catch (Exception exc) { failure = exc.getMessage(); }
        }

        Object construct(Proof proof, Object value) throws Throwable {
            return construct(proof, type, type.getClassLoader(), value);
        }

        Object construct(Proof proof, Class<?> carrierType, ClassLoader loader, Object value) throws Throwable {
            if (proof.view().isEmpty()) throw new IllegalStateException("foreign interface dictionary requires an unsupported nominal carrier");
            MethodHandle constructor = constructors.get(proof.view());
            if (constructor == null) {
                Class<?> view = Class.forName(proof.view(), true, loader);
                constructor = MethodHandles.publicLookup().findConstructor(view, MethodType.methodType(void.class, carrierType))
                    .asType(MethodType.methodType(Object.class, Object.class));
                MethodHandle prior = constructors.putIfAbsent(proof.view(), constructor);
                if (prior != null) constructor = prior;
            }
            return (Object) constructor.invokeExact(value);
        }

        Plan link(String requested, Class<?> target, Class<?> caller) throws ReflectiveOperationException {
            Plan known = known(requested, target, caller);
            if (known != null) return known;
            List<MethodHandle> methods = new ArrayList<>();
            List<MethodHandle> invokers = new ArrayList<>();
            var lookup = MethodHandles.publicLookup();
            MethodHandle receiver = lookup.findGetter(View.class, "receiver", Object.class);
            if (!requested.isEmpty()) for (String line : requested.split("\n")) {
                String[] row = line.split("\t", -1);
                Slot slot = slots.get(row[0] + row[1]);
                boolean self = Boolean.parseBoolean(row[3]);
                String selfIdentity = row.length > 4 ? row[4] : "";
                if (self && (slot == null || !slot.selfIdentity().equals(selfIdentity))) {
                    slot = slots.get(selfSlotKey(row[0], row[1], selfIdentity));
                }
                String classes = row.length > 5 ? row[5] : "";
                if (slot == null && !self && classes.isEmpty() && row.length >= 9 && !row[6].isEmpty()
                        && row[7].equals(defaults.get(type).get(row[6]))) {
                    MethodType targetType = MethodType.fromMethodDescriptorString(row[1], target.getClassLoader());
                    Class<?> helper = Class.forName(row[8], false, caller.getClassLoader());
                    invokers.add(lookup.findStatic(helper, "invoke", targetType.insertParameterTypes(0, View.class)));
                    methods.add(null);
                    continue;
                }
                if (slot == null && !self && classes.isEmpty() && row.length == 11 && !row[9].isEmpty()) {
                    MethodType targetType = MethodType.fromMethodDescriptorString(row[1], target.getClassLoader());
                    MethodHandle specialized = ForeignGenericSlots.link(type, row[9], row[10], targetType);
                    if (specialized != null) {
                        invokers.add(specialized); methods.add(null); continue;
                    }
                }
                if (slot == null || !slot.semantic().equals(row[2]) || slot.self() != self) {
                    throw new IllegalStateException("foreign interface slot is unavailable: " + row[0] + row[1]);
                }
                MethodType sourceType = MethodType.fromMethodDescriptorString(slot.descriptor(), type.getClassLoader());
                MethodType targetType = MethodType.fromMethodDescriptorString(row[1], target.getClassLoader());
                if (!slot.classes().equals(classes)) throw new IllegalStateException("foreign nominal interface slot conversion is not lowered yet");
                if (!classes.isEmpty()) for (String name : classes.split(",")) {
                    if (Class.forName(name, false, type.getClassLoader()) != Class.forName(name, false, target.getClassLoader())) {
                        throw new IllegalStateException("foreign nominal interface slot conversion is not lowered yet");
                    }
                }
                for (int i = 0; i < sourceType.parameterCount(); i++) {
                    if (sourceType.parameterType(i) != targetType.parameterType(i)) {
                        throw new IllegalStateException("foreign nominal interface argument conversion is not lowered yet");
                    }
                }
                if (self) targetType = targetType.changeReturnType(Object.class);
                else if (sourceType.returnType() != targetType.returnType()) {
                    throw new IllegalStateException("foreign nominal interface result conversion is not lowered yet");
                }
                MethodHandle method = MethodHandles.publicLookup().findVirtual(type, row[0], sourceType);
                method = method.asType(targetType.insertParameterTypes(0, Object.class));
                methods.add(method);
                invokers.add(MethodHandles.filterArguments(method, 0, receiver));
            }
            Plan plan = new Plan(methods.toArray(MethodHandle[]::new), invokers.toArray(MethodHandle[]::new),
                lookup.findVirtual(type, "$payload", MethodType.methodType(Object.class)).asType(MethodType.methodType(Object.class, Object.class)),
                lookup.findVirtual(type, "$carrier", MethodType.methodType(Object.class)).asType(MethodType.methodType(Object.class, Object.class)),
                lookup.findVirtual(type, "$typeIdentity", MethodType.methodType(String.class)).asType(MethodType.methodType(String.class, Object.class)));
            synchronized (plans) {
                Plan prior = known(requested, target, caller);
                if (prior != null) return prior;
                plans.addFirst(new Linked(requested, new WeakReference<>(target), new WeakReference<>(caller), new WeakReference<>(plan)));
                if (plans.size() > 16) plans.removeLast();
                return plan;
            }
        }

        private Plan known(String requested, Class<?> target, Class<?> caller) {
            synchronized (plans) {
                for (var each = plans.iterator(); each.hasNext();) {
                    Linked linked = each.next();
                    Plan plan = linked.plan().get();
                    if (plan == null) { each.remove(); continue; }
                    if (linked.target().get() != target || linked.caller().get() != caller || !linked.slots().equals(requested)) continue;
                    each.remove();
                    plans.addFirst(linked);
                    return plan;
                }
                return null;
            }
        }
    }

    /** Whether a view class has the default body of a generic interface method. */
    static boolean hasDefault(Class<?> type, String method) { return defaults.get(type).containsKey(method); }

    /** The method of one slot request for receivers of a view class. */
    static MethodHandle slot(Class<?> type, String request, Class<?> target, Class<?> caller) throws ReflectiveOperationException {
        Inventory inventory = inventories.get(type);
        if (inventory.failure != null) throw new IllegalStateException(inventory.failure);
        Plan plan = inventory.link(request, target, caller);
        if (plan.methods()[0] != null) return plan.methods()[0];
        MethodHandle view = MethodHandles.lookup().findConstructor(View.class, MethodType.methodType(void.class, Object.class, Plan.class));
        return MethodHandles.filterArguments(plan.invokers()[0], 0, MethodHandles.insertArguments(view, 1, plan));
    }

    private static String selfSlotKey(String name, String descriptor, String identity) {
        return "$Self$" + name + descriptor.substring(0, descriptor.indexOf(')') + 1) + identity;
    }

    public static final class View {
        public final Object receiver;
        private final Plan plan;
        View(Object receiver, Plan plan) { this.receiver = receiver; this.plan = plan; }
        public MethodHandle slot(int index) {
            MethodHandle method = plan.methods()[index];
            return method != null ? method : MethodHandles.dropArguments(plan.invokers()[index].bindTo(this), 0, Object.class);
        }
        public MethodHandle invoker(int index) { return plan.invokers()[index]; }
        public Object dictionary() { return plan; }
        public View withReceiver(Object next) { return new View(next, plan); }
        public void close() {
            if (receiver instanceof AutoCloseable closeable) {
                try { closeable.close(); }
                catch (Throwable exc) { ForeignInterfaces.<Object, RuntimeException>rethrow(exc); }
            }
        }
        public Object payload() {
            try { return (Object) plan.payload().invokeExact(receiver); }
            catch (Throwable exc) { return rethrow(exc); }
        }
        public Object carrier() {
            try { return (Object) plan.carrier().invokeExact(receiver); }
            catch (Throwable exc) { return rethrow(exc); }
        }
        public String identity() {
            try { return (String) plan.identity().invokeExact(receiver); }
            catch (Throwable exc) { return rethrow(exc); }
        }
    }

    private static String owner(String name, Class<?> source) {
        if (name.equals("@dynamic") && source.getClassLoader() instanceof Context context) return context.ablePackage();
        return name;
    }

    // The packages whose implementations the calling package imports: those its
    // compiled scope lists and those it imported at run time.
    private static Set<String> visiblePackages(String scope, String own, Class<?> caller) {
        Set<String> visible = new HashSet<>();
        for (String imported : scope.split("\n", -1)) visible.add(owner(imported, caller));
        visible.addAll(Dyn.implementationImports(own, caller));
        return visible;
    }

    public static void importPackage(String scope, String imported, Class<?> caller) {
        Dyn.noteImplementationImport(owner(scope, caller), imported, caller);
    }

    public static CallSite bootstrapImport(MethodHandles.Lookup caller, String name, MethodType type,
                                           String scope, String imported) {
        importPackage(scope, imported, caller.lookupClass());
        return new ConstantCallSite(MethodHandles.empty(type));
    }

    /** An evaluation has proofs only for types that no program of its package has. */
    static void publishEvaluation(String pkg, Class<?> source) {
        if (!metadata(source).proofs.isEmpty()) publish(pkg, source);
    }

    static void publish(String pkg, Class<?> source) {
        for (String[] row : metadata(source).proofs) {
            boolean unresolved = row[0].equals("U");
            String home = owner(row[3], source);
            String origin = row[unresolved ? 6 : 9];
            String symbol = row[unresolved ? 7 : 10];
            String key = row[0] + "\n" + home + "\n" + row[1] + "\n" + symbol + "\n" + row[5];
            Class<?> carrier = declared.matcher(row[1]).find() ? carrier(row[1], source) : null;
            if (carrier != null && (DynSpace.home(carrier) == null || DynSpace.home(carrier) != DynSpace.home(source))) carrier = null;
            if (carrier != null) proving.get(carrier).put(pkg + "\n" + key, source);
            Dyn.publishInterfaceProof(source, pkg, key, new ProofHint(row[1], origin, row[2], home,
                Access.valueOf(row[4]), row[5], unresolved ? "" : row[7], unresolved,
                unresolved ? "" : row[6], unresolved ? Set.of() : Set.of(row[8].split(",")), symbol,
                carrier == null ? null : new WeakReference<>(carrier), carrier == null ? source : new WeakReference<>(source)));
        }
        Dyn.changedInterfaceProofs();
    }

    /** The class that a proof is for; the program itself when it cannot be loaded. */
    private static Class<?> carrier(String name, Class<?> source) {
        try { return Class.forName(name, false, source.getClassLoader()); }
        catch (ClassNotFoundException | LinkageError absent) { return source; }
    }

    public static boolean captures(FieldValue value, String identity) {
        Object captured = value.capturedView();
        return captured != null && inventories.get(captured.getClass()).captured.contains(identity);
    }

    public static Selection select(FieldValue value, String identity, String scope, String slots, Class<?> target, Class<?> caller) {
        try {
            Object captured = value.capturedView();
            if (captured != null) {
                Inventory inventory = inventories.get(captured.getClass());
                if (inventory.captured.contains(identity)) return selected(captured, inventory, slots, target, caller);
            }
            if (value.value instanceof java.util.concurrent.FutureTask<?>) return new Selection(null, null);
            Object payload = value.value;
            if (payload == null || value.kind != 0) return new Selection(null, null);
            Inventory inventory = inventories.get(payload.getClass());
            if (inventory.failure != null) throw new IllegalStateException(inventory.failure);
            if (!inventory.nominal) throw new IllegalStateException("foreign value lacks a nominal interface proof inventory");
            String own = owner(scope.split("\n", -1)[0], caller);
            Set<String> visible = visiblePackages(scope, own, caller);
            // The public impls of the value's own dynamic package count too,
            // with no dynimport (owner decision 2026-12-16).
            if (payload.getClass().getClassLoader() instanceof Context context) visible.add(context.ablePackage());
            List<Proof> candidates = new ArrayList<>();
            String family = identity.substring(0, identity.indexOf(':'));
            for (Proof proof : inventory.unresolved) {
                String home = owner(proof.owner(), payload.getClass());
                if ((proof.target().equals("*") || proof.target().equals(family)) && proof.name().isEmpty()
                        && proof.access().grants(home, own, visible)) {
                    throw new IllegalStateException("foreign interface proof requires an unmaterialized generic implementation");
                }
            }
            for (Proof proof : inventory.proofs) {
                String home = owner(proof.owner(), payload.getClass());
                if (proof.target().equals(identity) && proof.name().isEmpty()
                        && proof.access().grants(home, own, visible)) candidates.add(proof);
            }
            List<Choice> choices = publishedProofs(inventory, identity, family, own, visible, candidates);
            Set<String> dominated = new HashSet<>();
            for (Choice choice : choices) dominated.addAll(choice.proof().dominates());
            choices.removeIf(choice -> dominated.contains(choice.proof().identity()));
            if (choices.isEmpty()) return new Selection(null, null);
            if (choices.size() != 1) throw new IllegalStateException("ambiguous implementations of foreign interface " + target.getName());
            Choice choice = choices.getFirst();
            Object view;
            if (choice.published() == null) view = inventory.construct(choice.proof(), payload);
            else {
                ProofHint hint = choice.published();
                ClassLoader loader = hint.source().getClassLoader();
                Class<?> carrier = Class.forName(hint.carrier(), false, loader);
                if (carrier != payload.getClass()) throw new IllegalStateException("foreign interface proof from a separate artifact requires shared nominal conversion");
                view = inventories.get(hint.source()).construct(choice.proof(), carrier, loader, payload);
            }
            return selected(view, inventories.get(view.getClass()), slots, target, caller);
        } catch (Throwable exc) {
            if (exc instanceof java.lang.Error error) throw error;
            return new Selection(null, exc.getMessage() == null ? exc.toString() : exc.getMessage());
        }
    }

    // A carrier's own archive cannot prove absence of later, visible impls.
    private static List<Choice> publishedProofs(Inventory inventory, String identity, String family,
                                                String own, Set<String> visible, List<Proof> candidates) {
        List<Choice> choices = new ArrayList<>();
        Set<String> existing = new HashSet<>();
        for (Proof proof : candidates) { existing.add(proof.identity()); choices.add(new Choice(proof, null)); }
        for (ProofHint hint : Dyn.interfaceProofHints(inventory.type)) {
            if (!hint.name().isEmpty() || !hint.origin().equals(inventory.origin)) continue;
            if (hint.unresolved()) {
                if (!hint.target().equals("*") && !hint.target().equals(family)) continue;
            } else if (!hint.target().equals(identity) || existing.contains(hint.identity())) continue;
            String home = hint.owner();
            choices.removeIf(choice -> owner(choice.proof().owner(), inventory.type).equals(home) && choice.proof().symbol().equals(hint.symbol()));
            if (hint.access().grants(home, own, visible)) {
                if (hint.unresolved()) throw new IllegalStateException("foreign interface proof requires an unmaterialized generic implementation");
                Proof proof = new Proof(hint.target(), home, hint.access(), hint.name(), hint.view(), hint.identity(), hint.dominates(), hint.symbol());
                choices.add(new Choice(proof, hint));
                existing.add(hint.identity());
            }
        }
        return choices;
    }

    static boolean hasSupplementalProof(Class<?> actual, String identity, String scope, Class<?> caller) {
        Inventory inventory = inventories.get(actual);
        String family = identity.substring(0, identity.indexOf(':'));
        String own = owner(scope.split("\n", -1)[0], caller);
        Set<String> visible = visiblePackages(scope, own, caller);
        Set<String> known = new HashSet<>();
        Set<String> knownSlots = new HashSet<>();
        for (String[] row : metadata(caller).proofs) {
            if (row[0].equals("P") && row[2].equals(identity) && row[9].equals(inventory.origin)) {
                known.add(row[7]);
                knownSlots.add(owner(row[3], caller) + "\n" + row[10]);
            }
        }
        for (ProofHint hint : Dyn.interfaceProofHints(actual)) {
            if (!hint.name().isEmpty() || !hint.origin().equals(inventory.origin)) continue;
            if (hint.unresolved() ? !hint.target().equals("*") && !hint.target().equals(family) : !hint.target().equals(identity) || known.contains(hint.identity())) continue;
            if (knownSlots.contains(hint.owner() + "\n" + hint.symbol())) return true;
            if (hint.access().grants(hint.owner(), own, visible)) return true;
        }
        return false;
    }

    private static Selection selected(Object receiver, Inventory inventory, String slots, Class<?> target, Class<?> caller) throws ReflectiveOperationException {
        if (inventory.failure != null) throw new IllegalStateException(inventory.failure);
        return new Selection(new View(receiver, inventory.link(slots, target, caller)), null);
    }

    @SuppressWarnings("unchecked")
    private static <T, E extends Throwable> T rethrow(Throwable exc) throws E { throw (E) exc; }
}
