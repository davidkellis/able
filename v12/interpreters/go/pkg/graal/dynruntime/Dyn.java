package able.prog;

import java.io.IOException;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.MutableCallSite;
import java.lang.invoke.SwitchPoint;
import java.lang.reflect.Method;
import java.lang.reflect.Modifier;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.HashSet;
import java.util.concurrent.ConcurrentHashMap;
import java.util.zip.ZipFile;

public final class Dyn {
	private static final ConcurrentHashMap<String, DynPackage> packages = new ConcurrentHashMap<>();
	private static final MethodHandle failure, mismatch;

	static {
		try {
			failure = MethodHandles.lookup().findStatic(Dyn.class, "unavailable",
				MethodType.methodType(Object.class, String.class));
			mismatch = MethodHandles.lookup().findStatic(Dyn.class, "mismatched",
				MethodType.methodType(Object.class, String.class));
		} catch (ReflectiveOperationException exc) {
			throw new ExceptionInInitializerError(exc);
		}
	}

	private Dyn() {
	}

	static final class ImportContext {
		final LinkedHashSet<String> declarations = new LinkedHashSet<>();
		final Set<String> implementationImports = ConcurrentHashMap.newKeySet();
		final ConcurrentHashMap<String, ForeignInterfaces.ProofHint> proofs = new ConcurrentHashMap<>();
		DynDeclarations.Snapshot snapshot;
		Map<String, Class<?>> typeOwners = Map.of();
		// What the package's programs have published, and those programs: all
		// that are not ended.
		final Set<String> published = new HashSet<>();
		final List<java.lang.ref.WeakReference<DynLocals.Context>> versions = new ArrayList<>();
		Set<String> globals = Set.of();
		final java.util.LinkedHashMap<String, Class<?>> globalOwners = new java.util.LinkedHashMap<>();
        List<Class<?>> carrierOwners = List.of();
        List<Class<?>> owners() {
            var result = new LinkedHashSet<Class<?>>(globalOwners.values());
            result.addAll(carrierOwners);
            return new ArrayList<>(result);
        }
		void collect(List<ForeignInterfaces.ProofHint> sources) {
			proofs.values().removeIf(ForeignInterfaces.ProofHint::gone);
			sources.addAll(proofs.values());
		}
		String source() { return String.join("\n", declarations); }
	}

	static void noteImplementationImport(String owner, String imported, Class<?> caller) {
		if (DynSpace.of(caller, owner).imports.computeIfAbsent(owner, key -> new ImportContext()).implementationImports.add(imported)) { changedInterfaceProofs(); Evaluations.changed(); }
	}

	private static volatile SwitchPoint interfaceProofs = new SwitchPoint();
	static SwitchPoint interfaceProofs() { return interfaceProofs; }
	static synchronized void changedInterfaceProofs() {
		SwitchPoint previous = interfaceProofs;
		interfaceProofs = new SwitchPoint();
		SwitchPoint.invalidateAll(new SwitchPoint[] {previous});
		DeclaredUnions.forget();
	}

	static Set<String> implementationImports(String owner, Class<?> caller) {
		ImportContext context = DynSpace.of(caller, owner).imports.get(owner);
		return context == null ? Set.of() : context.implementationImports;
	}

	static void publishInterfaceProof(Class<?> program, String pkg, String key, ForeignInterfaces.ProofHint proof) {
		DynSpace.of(program).imports.computeIfAbsent(pkg, name -> new ImportContext()).proofs.put(key, proof);
	}

	/** The implementations that loaded packages declare, for values of this class: those of a removed package for its own. */
	static List<ForeignInterfaces.ProofHint> interfaceProofHints(Class<?> type) {
		List<ForeignInterfaces.ProofHint> sources = new ArrayList<>();
		DynSpace own = DynSpace.of(type, NominalClasses.packageOf(type));
		for (var entry : DynSpace.live.imports.entrySet())
			if (own.removed == null || !own.removed.name.equals(entry.getKey())) entry.getValue().collect(sources);
		if (own.removed != null) own.imports.get(own.removed.name).collect(sources);
		return sources;
	}

	public static DynPackage defPackage(String name) {
		for (;;) {
			ImportContext context = DynSpace.live.imports.computeIfAbsent(name, key -> new ImportContext());
			synchronized (context) {
				if (DynSpace.live.imports.get(name) == context) return packages.computeIfAbsent(name, DynPackage::new);
			}
		}
	}

	/** Takes a package that was made at run time out of the program, and those below it (spec 6.10). */
	public static void remove(DynPackage pkg) {
		if (pkg.removed()) return;
		if (DynSource.compiled(pkg.name) || pkg.source)
			throw new KernelFailure("PackageError", "the package " + pkg.name + " is part of the program and cannot be removed; what was defined in it at run time stays too");
		detach(pkg);
		for (;;) {
			// A definition that was running can have added one.
			var below = DynSpace.below(packages.keySet(), pkg.name);
			below.removeIf(name -> !(packages.get(name) instanceof DynPackage other) || other.source || DynSource.compiled(name));
			if (below.isEmpty()) break;
			for (String name : below) if (packages.get(name) instanceof DynPackage other) detach(other);
		}
		changedInterfaceProofs();
		CallCaches.ended();
		Evaluations.changed();
	}
	private static void detach(DynPackage pkg) {
		ImportContext context = DynSpace.live.imports.get(pkg.name);
		if (context == null) return;
		synchronized (context) { // a definition that is running ends first
			if (pkg.removed() || !packages.remove(pkg.name, pkg)) return;
			DynSpace.detach(pkg, context);
			for (var version : context.versions) if (version.get() instanceof DynLocals.Context known) known.end();
			context.versions.clear();
		}
	}
	private static IllegalStateException removed(DynPackage pkg) {
		return new IllegalStateException("the package " + pkg.name + " was removed");
	}

	public static DynPackage findPackage(String name) {
		return packages.get(name);
	}

	/** The functions, variables, types and implementations of a package; null when they are not known. */
	static List<DynDeclarations.Name> names(String pkg) {
		ImportContext context = DynSpace.live.imports.get(pkg);
		return context == null || context.snapshot == null ? null : context.snapshot.names();
	}

	// Null means success. The compiler turns failures into ordinary Able Errors,
	// so a failed definition can be inspected without leaving the dynamic API.
	public static Object tryDefine(DynPackage pkg, String source) {
		return tryDefine(pkg, source, null);
	}

	public static Object tryDefine(DynPackage pkg, String source, Class<?> caller) {
		try {
			define(pkg, source, caller);
			return null;
		} catch (RuntimeException exc) {
			if (exc instanceof DynParseFailure) return exc;
            if (exc.getClass().getName().equals("able.prog.Raised")) {
                try { return exc.getClass().getField("value").get(exc); }
                catch (ReflectiveOperationException failure) { return "dynamic definition error"; }
            }
			return exc.getMessage() == null ? "dynamic definition failed" : exc.getMessage();
		}
	}

	public static void define(DynPackage pkg, String source) {
		define(pkg, source, null);
	}

	public static void define(DynPackage pkg, String source, Class<?> caller) {
		compileDefinition(pkg, source, caller, false);
	}

	/**
	 * Compiles the constructor `$new$Struct$field...` that a literal of a
	 * dynimported struct calls. The package's retained source is unchanged.
	 */
	private static void construct(DynPackage pkg, String constructor, Class<?> caller) {
		String[] parts = constructor.substring(CONSTRUCTOR.length()).split("\\$");
		var params = new ArrayList<String>();
		var fields = new ArrayList<String>();
		for (int i = 1; i < parts.length; i++) {
			String field = parts[i];
			boolean named = !field.equals("+") && !Character.isDigit(field.charAt(0));
			String param = named ? field : "a" + i;
			params.add(param);
			fields.add(field.equals("+") ? "..." + param : !named ? "(" + param + ")" : field + ": " + param);
		}
		String name = entryName(constructor);
		compileDefinition(pkg, "fn " + name + "(" + String.join(", ", params) + ") { "
			+ parts[0] + " { " + String.join(", ", fields) + " } }", caller, false, constructor);
	}

	private static Class<?> compileDefinition(DynPackage pkg, String source, Class<?> caller, boolean evaluate) {
		return compileDefinition(pkg, source, caller, evaluate, null);
	}

	/** A definition that the runtime adds for a call: a removed package's own code can still need it. */
	private static void compileHelper(DynPackage pkg, String source, Class<?> caller) {
		compileDefinition(pkg, source, caller, false, "");
	}
	/** The package of a symbol; one that is still being loaded has no object yet. */
	private static DynPackage declaring(DynSpace space, String name) {
		DynPackage known = space.removed != null && space.removed.name.equals(name) ? space.removed : packages.get(name);
		if (known == null && !DynSpace.live.imports.containsKey(name)) throw new IllegalStateException("the package " + name + " is not defined");
		return known == null ? new DynPackage(name) : known;
	}

	// constructor names a literal that the unit is for, or is empty for another helper, and null for a definition of the program.
	private static Class<?> compileDefinition(DynPackage pkg, String source, Class<?> caller, boolean evaluate, String constructor) {
		if (pkg == null || pkg.name == null || pkg.name.isEmpty()) {
			throw new IllegalStateException("dyn.def requires a package");
		}
		try {
			if (pkg.removed() && constructor == null) throw removed(pkg);
			String destination = DynRouting.resolve(pkg.name, source);
			for (;;) {
			DynSpace space = pkg.space.of(destination);
			ImportContext context = space.imports.computeIfAbsent(destination, name -> new ImportContext());
			synchronized (context) {
				if (pkg.removed() && constructor == null) throw removed(pkg);
				if (pkg.space.of(destination) != space || space.imports.get(destination) != context) continue;
				DynPackage home = destination.equals(pkg.name) ? pkg : packages.get(destination);
				if (home == null) home = new DynPackage(destination);
				// Static imports are hoisted by the compiler. Appending them keeps
				// an optional source package declaration in its required first slot.
				String retainedSource = context.snapshot == null ? context.source() : "";
				String unit = retainedSource.isEmpty() ? source : source + "\n" + retainedSource;
				var typeImports = DynDeclarationImports.capture(space.visibleOwners(), context.snapshot, context.typeOwners);
				Path jar;
				Class<?> evaluated = evaluate && context.snapshot != null && space.owners.get(destination) instanceof DynDeclarationImports.Owner owner ? owner.program() : null;
				try { jar = DynCompiler.compile(destination, unit, caller, context.snapshot, evaluate, evaluated, null, null, typeImports); }
				catch (DynParseFailure failure) {
					// Its position must not count the retained imports.
					if (unit != source) DynRouting.parse(pkg.name, source);
					throw failure;
				}
				if (evaluated != null && DynDeclarations.evaluates(jar)) {
					var types = new ArrayList<>(context.owners());
					types.addAll(typeImports.select(context.snapshot).classes());
					return evaluation(home, jar, context, types, caller == null ? evaluated : caller, evaluated);
				}
				List<String> retained = DynDeclarations.readImports(jar);
				DynDeclarations.Snapshot next = DynDeclarations.read(jar);
				var selectedTypes = typeImports.select(next);
				var owners = new ArrayList<>(context.owners());
				owners.addAll(selectedTypes.classes());
				if (!home.removed()) packages.putIfAbsent(destination, home);
				Class<?> sourceOwner = caller;
                var previous = space.owners.get(destination);
                if (sourceOwner == null && previous != null) sourceOwner = previous.program();
                Class<?> program = register(home, jar, next, owners, sourceOwner, constructor);
				if (constructor == null && pkg.removed()) { detach(home); throw removed(pkg); }
				space = home.space;
				boolean imported = context.declarations.addAll(retained);
				commitGlobals(space, context, next, program);
				if (evaluate) Evaluations.compiled(program, context.snapshot, next, imported);
				else Evaluations.changed();
				if (constructor != null && !constructor.isEmpty()) return program;
				context.snapshot = next;
				context.typeOwners = selectedTypes.owners();
				if (next != null) space.owners.put(destination, new DynDeclarationImports.Owner(next, program));
				endVersions(space, destination, context, program);
				return program;
			}
			}
		} catch (RuntimeException exc) {
			throw exc;
		} catch (LinkageError exc) {
			Throwable reason = exc;
			while (reason.getCause() != null) reason = reason.getCause();
			String message = reason.getMessage();
			throw new IllegalStateException(message == null ? "dynamic definition linkage failed" : message, exc);
		} catch (Exception exc) {
			throw new IllegalStateException(exc.getMessage(), exc);
		}
	}

	// The producer owns the semantic encoder. Evaluation never guesses a scalar
	// ABI and never publishes its synthetic entry as a package-level symbol.
	public static Object tryEval(DynPackage pkg, String source, Class<?> caller) {
		try {
			MethodHandle known = Evaluations.find(pkg, source, caller);
			if (known != null) return ((FieldValue) known.invokeExact()).asOutcome();
			Class<?> program = compileDefinition(pkg, source, caller, true);
			for (Method method : ProgramParts.declaredMethods(program)) {
				if (!method.getName().equals("$eval")) continue;
				String declaration = DynDeclarations.readABI(Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI())).get("$eval");
				if (declaration != null && declaration.isEmpty()) declaration = null;
				MethodHandle target = MethodHandles.publicLookup().unreflect(method);
				DynResults.Encoded encoded = DynResults.encode(target, declaration, program, "$eval");
				if (encoded == null) throw new IllegalStateException("dynamic eval result has unsupported shape");
				Evaluations.keep(pkg, source, caller, program, encoded.target());
				return ((FieldValue) encoded.target().invokeExact()).asOutcome();
			}
			throw new IllegalStateException("dynamic eval artifact lacks its entry");
		} catch (Throwable exc) {
			if (exc instanceof DynParseFailure) return exc;
			// Raised user Errors retain their original payload. Reflection is
			// restricted to this cold API failure edge, not compiled execution.
			if (exc.getClass().getName().equals("able.prog.Raised")) {
				try {
					Object error = exc.getClass().getField("value").get(exc);
					// A String or a union that is an error is one only in a view; its value alone is none.
					Object value = error instanceof InterfaceView ? null : error.getClass().getMethod("$errorValue").invoke(error);
					if (value instanceof FieldValue field && field.kind != 6) return field.asOutcome();
					return error.getClass().getMethod("message").invoke(error);
				} catch (ReflectiveOperationException failure) { return "dynamic eval error"; }
			}
			if (exc instanceof InterruptedException) Thread.currentThread().interrupt();
			if (exc instanceof VirtualMachineError fatal) throw fatal;
			return exc.getMessage() == null ? "dynamic eval failed" : exc.getMessage();
		}
	}

	public static CallSite bootstrap(MethodHandles.Lookup caller, String callName,
			MethodType type, String pkg, String name) {
		return bootstrapGeneric(caller, callName, type, pkg, name, null);
	}

	public static CallSite bootstrapGeneric(MethodHandles.Lookup caller, String callName,
			MethodType type, String pkg, String name, String request) {
		String mode = callName.equals("$able$format") ? "format" : callName.equals("$able$discard") ? "discard" : callName.equals("$able$truth") ? "truth" : "call";
		if (callName.equals("$able$capture")) mode = "capture";
		if (callName.equals("$able$reference")) mode = "reference";
		if (callName.startsWith("$able$value$") || callName.startsWith("$able$call$") || callName.startsWith("$able$format$") || callName.startsWith("$able$discard$") || callName.startsWith("$able$truth$")) mode = callName;
		if (pkg.equals("$local")) return DynLocals.link(caller, name, type, mode);
        if (pkg.startsWith("$producer$")) return DynLocals.linkImported(caller,callName,type,pkg.substring("$producer$".length()),name,mode);
		return DynSpace.of(caller.lookupClass(), pkg).symbol(pkg + "." + name).link(type, mode, caller.lookupClass(), DynGenerics.request(caller.lookupClass(), request));
	}

	private static Object unavailable(String message) {
		throw new IllegalStateException(message);
	}

	/** An argument that does not fit its parameter; the call site raises MatchError (spec 5.1). */
	public static final class ArgumentMismatch extends IllegalStateException {
		ArgumentMismatch(String message) { super(message); }
	}

	private static Object mismatched(String message) {
		throw new ArgumentMismatch(message);
	}

	/** Exported name of a method that a package's implementations give to values. */
	static final String IMPLEMENTATION = "$impl$";
	/** Prefix of the compiled methods of implementations. */
	static final String IMPLEMENTATION_BODY = "impl_";
	/** Prefix of the compiler's function that reads a package variable. */
	private static final String READER = "__able_read_";
	/** Prefix of the function that calls the value a package variable holds. */
	private static final String CALLER = "__able_call_";
	private static final String MEMBER = "#";
	static final String RECEIVER = MEMBER + "^", VIEW = MEMBER + ">";
	private static final String CONSTRUCTOR = "$new$", CONSTRUCTOR_SOURCE = "__able_new_";

	static final class Symbol {
		private final String name;
		// Where the code of its package finds names; not live once that is removed.
		private DynSpace space;
		private record Site(MethodType type, String mode, Class<?> caller, DynGenerics.Request request) {}
		private static final MethodHandle resolver, referenceResolver;
		static {
			try {
				resolver = MethodHandles.lookup().findVirtual(Symbol.class, "resolve",
					MethodType.methodType(MethodHandle.class, Site.class));
				referenceResolver = MethodHandles.lookup().findVirtual(Symbol.class, "resolveReference",
					MethodType.methodType(MethodHandle.class, Site.class));
			} catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
		}
		// A site belongs to the class that it is linked in, or to the function
		// value that calls it, and refers to its key: neither map entry keeps
		// it, or a retired importer's classes, loaded.
		private final java.util.WeakHashMap<Site, java.lang.ref.WeakReference<OwnedSite>> sites = new java.util.WeakHashMap<>();
		private OwnedSite site(Site key) {
			var known = sites.get(key);
			return known == null ? null : known.get();
		}
		private OwnedSite site(Site key, MethodHandle target) {
			var site = new OwnedSite(key, target);
			sites.remove(key); // an equal key would stay, and go without this site
			sites.put(key, new java.lang.ref.WeakReference<>(site));
			return site;
		}
        static final class OwnedSite extends MutableCallSite {
            final Site site;
            final DynReferences.ValuePlan value;
            boolean shared; // found by its key
            OwnedSite(Site site, MethodHandle target) {this(site,target,null);}
            OwnedSite(Site site, MethodHandle target, DynReferences.ValuePlan value) {super(target);this.site=site;this.value=value;}
        }
        private final List<java.lang.ref.WeakReference<OwnedSite>> ownedSites = new ArrayList<>();

        synchronized CallSite linkOwned(MethodType type, String mode, Class<?> caller) {
            if (left(mode,caller)) return outside().linkOwned(type,mode,caller);
            if (mode.equals("reference") && DynSpace.home(caller) == packages.get(DynSpace.packageOf(name))) {
                var capture=linkOwned(MethodType.methodType(DynSpawns.Target.class),"held",caller).dynamicInvoker();
                return new ConstantCallSite(MethodHandles.constant(FieldValue.class,DynReferences.reference(this,capture,caller)).asType(type));
            }
            ownedSites.removeIf(reference -> reference.get()==null);
            Site key = new Site(type,mode,caller,null);
            var site = new OwnedSite(key,targetFor(key));
            ownedSites.add(new java.lang.ref.WeakReference<>(site));
            return site;
        }

        synchronized CallSite linkFunctionValue(MethodType type, Class<?> caller, DynReferences.ValuePlan plan) {
            if (left("function_value",caller)) return outside().linkFunctionValue(type,caller,plan);
            ownedSites.removeIf(reference -> reference.get()==null);
            Site key=new Site(type,"function_value",caller,null);
            var site=new OwnedSite(key,plan.getter(name,target,ambiguousShape,targetOwner),plan);
            ownedSites.add(new java.lang.ref.WeakReference<>(site));
            return site;
        }

        // A call of another package's code never finds a removed one, a function
        // value that it holds does.
        private boolean stays(String mode, Class<?> caller) {
            return mode.equals("held") || space.removed == null || DynSpace.home(caller) == space.removed;
        }
        private boolean left(String mode, Class<?> caller) { return !stays(mode,caller); }
        /** What the name stands for in other packages' code now. */
        private Symbol outside() {
            return space.locals.get(name) == this ? DynSpace.live.local(name) : DynSpace.live.symbol(name);
        }

        /** Its package is removed: gives away the sites of other packages' code. */
        synchronized List<OwnedSite> leave(DynSpace own) {
            space = own;
            var result = new ArrayList<OwnedSite>();
            for (var entries = sites.entrySet().iterator(); entries.hasNext();) {
                OwnedSite site = entries.next().getValue().get();
                if (site != null && stays(site.site.mode(),site.site.caller())) continue;
                entries.remove();
                if (site != null) { site.shared = true; result.add(site); }
            }
            for (var references = ownedSites.iterator(); references.hasNext();) {
                OwnedSite site = references.next().get();
                if (site != null && stays(site.site.mode(),site.site.caller())) continue;
                references.remove();
                if (site != null) result.add(site);
            }
            return result;
        }
        synchronized void adopt(List<OwnedSite> moved) {
            if (space.removed != null) { outside().adopt(moved); return; }
            for (OwnedSite site : moved) {
                var reference = new java.lang.ref.WeakReference<>(site);
                // One that was linked meanwhile has the key already.
                if (site.shared && site(site.site) == null) { sites.remove(site.site); sites.put(site.site, reference); }
                else ownedSites.add(reference);
            }
            MutableCallSite.syncAll(retargetSites());
        }

        private MutableCallSite[] retargetSites() {
            // Retargeting a reference can add its capture site to the map.
            var linked = new ArrayList<OwnedSite>();
            for (var reference : sites.values()) if (reference.get() instanceof OwnedSite site) linked.add(site);
            for (OwnedSite site : linked) site.setTarget(targetFor(site.site));
            var changed = new ArrayList<MutableCallSite>(linked);
            var iterator = ownedSites.iterator();
            while (iterator.hasNext()) {
                OwnedSite site=iterator.next().get();
                if (site==null) {iterator.remove();continue;}
                site.setTarget(site.value==null ? targetFor(site.site) : site.value.getter(name,target,ambiguousShape,targetOwner));
                changed.add(site);
            }
            return changed.toArray(new MutableCallSite[0]);
        }

		private MethodHandle target;
		private String ambiguousShape;
		private Class<?> targetOwner;
		private DynGenerics.Template template;
		// Reads the package variable of this name; null when it names a function.
		private Symbol reader;

		synchronized void updateVariable(Symbol next) {
			reader = next;
			target = null; ambiguousShape = null; targetOwner = null; template = null;
			MutableCallSite.syncAll(retargetSites());
		}

		Symbol(String name) {
			this(name, DynSpace.live);
		}
		Symbol(String name, DynSpace space) {
			this.name = name;
			this.space = space;
		}

		synchronized CallSite link(MethodType type, String mode, Class<?> caller) {
			return link(type, mode, caller, null);
		}

		synchronized CallSite link(MethodType type, String mode, Class<?> caller, DynGenerics.Request request) {
			if (left(mode, caller)) return outside().link(type, mode, caller, request);
			Site key = new Site(type, mode, caller, request);
			OwnedSite call = site(key);
			return call == null ? site(key, targetFor(key)) : call;
		}

        synchronized CallSite linkInitial(MethodType type, String mode, Class<?> caller,
                MethodHandle initial, String shape, Class<?> owner) {
            if (mode.equals("reference")) {
                var capture = linkInitial(MethodType.methodType(DynSpawns.Target.class), "held", caller, initial, shape, owner).dynamicInvoker();
                return new ConstantCallSite(MethodHandles.constant(FieldValue.class, DynReferences.reference(this, capture, caller)).asType(type));
            }
            Site key = new Site(type, mode, caller, null);
            OwnedSite call = site(key);
            return call == null ? site(key, targetFor(key, initial, shape, owner)) : call;
        }

		synchronized void update(MethodHandle next, String ableShape, Class<?> owner) {
			template = null;
			if (next != null) reader = null;
			target = next;
			ambiguousShape = ableShape;
			targetOwner = next == null ? null : owner;
			MutableCallSite.syncAll(retargetSites());
		}

		synchronized void updateGeneric(DynGenerics.Template next) {
			target = null; ambiguousShape = null; targetOwner = next.source; template = next; reader = null;
			MutableCallSite.syncAll(retargetSites());
		}

		private MethodHandle targetFor(Site site) {
            return targetFor(site, target, ambiguousShape, targetOwner);
        }

        private MethodHandle targetFor(Site site, MethodHandle target, String ambiguousShape, Class<?> targetOwner) {
            return targetFor(site,target,ambiguousShape,targetOwner,entryName(name.substring(name.lastIndexOf('.')+1)));
        }

        private MethodHandle targetFor(Site site, MethodHandle target, String ambiguousShape, Class<?> targetOwner, String exportName) {
			MethodType type = site.type();
			if (site.mode().equals("reference")) {
				if (reader != null) return reader.link(type, "$able$value$encoded", site.caller()).dynamicInvoker();
				if (target != null || template != null) return functionReference(site);
				return MethodHandles.foldArguments(MethodHandles.exactInvoker(type),
					MethodHandles.insertArguments(referenceResolver.bindTo(this), 0, site));
			}
			boolean capture = site.mode().equals("capture") || site.mode().equals("held");
			if (capture && (target != null || template != null)) {
				var selected = new DynSpawns.Target(name, target, ambiguousShape, targetOwner, target == null ? template : null);
				return MethodHandles.constant(DynSpawns.Target.class, selected).asType(type);
			}
			if (capture && target == null && called())
				return MethodHandles.constant(DynSpawns.Target.class,
					new DynSpawns.Target(name, null, null, null, null, this)).asType(type);
			if (target == null) {
				MethodHandle fetch = MethodHandles.insertArguments(resolver.bindTo(this), 0, site);
				return MethodHandles.foldArguments(MethodHandles.exactInvoker(type), fetch);
			}
            MethodHandle candidate = target;
            String declaration = ambiguousShape, mode = site.mode();
            boolean value = mode.startsWith("$able$value$");
            boolean format = mode.startsWith("$able$format$") && DynFormatting.adapt(target,declaration) == null;
            boolean truth = mode.startsWith("$able$truth$");
            if (value || format || truth) {
                DynResults.Encoded encoded = DynResults.encode(target, declaration, targetOwner, exportName);
                if (encoded != null) {
                    candidate = encoded.target(); declaration = encoded.declaration();
                    if (value) mode = "$able$call$" + mode.substring("$able$value$".length());
                }
            }
            DynArguments.Completed completed = DynArguments.omitLast(candidate, target.type(), ambiguousShape,
                targetOwner, exportName, type.parameterCount(), declaration);
            if (completed == null) completed = DynArguments.partial(target.type(), ambiguousShape,
                targetOwner, exportName, type.parameterCount());
            if (completed != null) {
                candidate = completed.target(); declaration = completed.declaration();
            }
            MethodHandle[] projections = DynArguments.projectors(candidate, target.type(), ambiguousShape,
                targetOwner, exportName, type, mode);
            MethodHandle adapted = DynScalars.adapt(candidate, declaration, type, mode, site.caller(), targetOwner, projections);
			if (adapted != null) return adapted;
			String message = "dynimport " + name;
			if (target == null) {
				message += " is not defined";
			} else if (target.type().parameterCount() != type.parameterCount()) {
				message += " expects " + target.type().parameterCount() + " arguments";
			} else {
				message += " has incompatible shape: expected " + type + ", got " + target.type();
				if (ambiguousShape != null) message += "; unsupported Able shape " + ambiguousShape;
			}
			String argument = candidate.type().parameterCount() != type.parameterCount() ? null
				: DynScalars.argumentMismatch(mode, type, declaration, candidate.type(),
					index -> DynArguments.parameterName(target.type(), ambiguousShape, targetOwner, exportName, index));
			if (argument != null) {
				MethodHandle throwing = MethodHandles.insertArguments(mismatch, 0, argument)
					.asType(MethodType.methodType(type.returnType()));
				return MethodHandles.dropArguments(throwing, 0, type.parameterList());
			}
			MethodHandle throwing = MethodHandles.insertArguments(failure, 0, message)
				.asType(MethodType.methodType(type.returnType()));
			return MethodHandles.dropArguments(throwing, 0, type.parameterList());
		}

		private MethodHandle functionReference(Site site) {
			var capture = link(MethodType.methodType(DynSpawns.Target.class), "held", site.caller()).dynamicInvoker();
			return MethodHandles.constant(FieldValue.class, DynReferences.reference(this, capture, site.caller())).asType(site.type());
		}

		// The first read of a name nothing has defined yet loads its source
		// package. A name still undefined is a reference that fails when called.
		private MethodHandle resolveReference(Site site) {
			try {
				if (removed() == null) DynSource.load(site.caller(), DynSpace.packageOf(name));
				Symbol exported = exported(site.caller());
				if (exported != null) return exported.link(site.type(), site.mode(), site.caller()).dynamicInvoker();
			} catch (IllegalStateException absent) {}
			synchronized (this) {
				if (reader != null) return targetFor(site);
				MethodHandle reference = functionReference(site);
				MutableCallSite call = site(site);
				if (call != null) {
					call.setTarget(reference);
					MutableCallSite.syncAll(new MutableCallSite[] {call});
				}
				return reference;
			}
		}

		/** `T.make` of a type T this name imports; it is called as a variable is. */
		FieldValue member(String member, Class<?> caller) {
			DynSpace space = space();
			if (called() || space.removed == null && !packages.containsKey(DynSpace.packageOf(name))) return null;
			Symbol callee = space.symbol(name + MEMBER + member);
			var capture = callee.link(MethodType.methodType(DynSpawns.Target.class), "held", caller).dynamicInvoker();
			return DynReferences.reference(callee, capture, caller);
		}

		/** The symbol of the package that declares a name this one only exports; null when it is no such name. */
		private Symbol exported(Class<?> caller) {
			int dot = name.lastIndexOf('.');
			String local = name.substring(dot + 1);
			boolean literal = local.startsWith(CONSTRUCTOR);
			int start = literal ? CONSTRUCTOR.length() : 0, end = local.indexOf(literal ? "$" : MEMBER, start);
			if (end < 0) end = local.length();
			String origin = DynImports.origin(name.substring(0, dot), local.substring(start, end), caller);
			if (origin == null) return null;
			dot = origin.lastIndexOf('.') + 1;
			return DynSpace.live.symbol(origin.substring(0, dot) + local.substring(0, start) + origin.substring(dot) + local.substring(end));
		}

		private synchronized DynSpace space() { return space; }
		private DynPackage removed() { return space().removed; }

		/** The program whose function this name stands for, or null. */
		synchronized Class<?> owner() { return targetOwner; }

		FieldValue method(Class<?> caller) {
			return isMethod() ? reference(caller) : null;
		}

		synchronized boolean isMethod() { return template != null && template.method; }

		FieldValue reference(Class<?> caller) {
			var capture = link(MethodType.methodType(DynSpawns.Target.class), "held", caller).dynamicInvoker();
			return DynReferences.reference(this, capture, caller);
		}

		synchronized boolean offered(String contracts, String type) {
			return template != null && template.contracts.stream().anyMatch(contract -> {
				int colon = contract.lastIndexOf(':');
				String target = contract.substring(colon + 1), owner = contract.substring(0, colon);
				if (owner.equals("$own")) owner = name.substring(0, name.indexOf("." + IMPLEMENTATION));
				return contracts.contains("\n" + owner + "\n")
					&& (target.equals("*") || type.equals(target) || type.startsWith(target + "_"));
			});
		}

		// A name that only a function of its package can call: a variable's
		// value, or a member of a type.
		private boolean called() { return reader != null || name.contains(MEMBER); }

		// `f(x)` where f is a variable calls a function that the package defines
		// for that arity, `fn (a0) { f(a0) }`, so the call converts as any other.
		Symbol variableCaller(int arity, Class<?> caller) {
			int dot = name.lastIndexOf('.');
			String owner = name.substring(0, dot), callee = name.substring(dot + 1);
			String entry = CALLER + arity + "_" + callee.replace(VIEW, "__as_").replace(RECEIVER, "__with_").replace(MEMBER, "__");
			DynSpace space = space();
			Symbol forward = space.symbol(owner + "." + entry);
			boolean defined;
			synchronized (forward) { defined = forward.target != null || forward.template != null; }
			if (!defined) {
				String params = java.util.stream.IntStream.range(0, arity).mapToObj(i -> "a" + i)
					.collect(java.util.stream.Collectors.joining(", "));
				String typed = params, body = callee.replace(MEMBER, ".") + "(" + params + ")", result = "";
				int member = callee.indexOf(MEMBER);
				boolean view = member > 0 && callee.startsWith(VIEW, member);
				if (view || member > 0 && callee.startsWith(RECEIVER, member)) {
					typed = "a0: " + callee.substring(0, member) + params.substring(2);
					result = view ? "-> " + callee.substring(member + VIEW.length()) + " " : "";
					body = view ? "a0" : "a0." + callee.substring(member + RECEIVER.length()) + "(" + (arity > 1 ? params.substring(4) : "") + ")";
				}
				compileHelper(declaring(space, owner), "fn " + entry + "(" + typed + ") " + result + "{ " + body + " }", caller);
			}
			return forward;
		}

		DynSpawns.Target caller(int arity, Class<?> caller) {
			Symbol forward = variableCaller(arity, caller);
			synchronized (forward) {
				return new DynSpawns.Target(forward.name, forward.target, forward.ambiguousShape, forward.targetOwner,
					forward.target == null ? forward.template : null);
			}
		}

		private MethodHandle callVariable(Site site) {
			Symbol forward = variableCaller(site.type().parameterCount(), site.caller());
			var request = site.request() == null ? null
				: new DynGenerics.Request(DynGenerics.renamed(site.request().body(), forward.name.substring(forward.name.lastIndexOf('.') + 1)), site.request().open());
			return forward.link(site.type(), site.mode(), site.caller(), request).dynamicInvoker();
		}

		private MethodHandle resolve(Site site) {
			for (;;) {
				DynGenerics.Template current;
				boolean variable;
				synchronized (this) { variable = called() && target == null && template == null; }
				boolean capture = site.mode().equals("capture") || site.mode().equals("held");
				if (variable) return capture ? targetFor(site) : callVariable(site);
				synchronized (this) {
					if (capture && template != null) return targetFor(site);
					if (target != null) return targetFor(site);
					current = template;
				}
				if (current != null) {
					// Compilation can acquire declaration/global locks. Never hold
					// the symbol monitor across that cold operation or user code.
					MethodHandle adapted;
					if (site.request() != null && !site.request().open().isEmpty()) {
						adapted = DynGenericProfiles.target(current, site.request(), site.type(), site.caller(),
							compiled -> targetFor(site, compiled.method(), compiled.declaration(), compiled.owner(), compiled.entry()));
					} else {
						DynGenerics.Target compiled = current.specialize(site.request() == null ? null : site.request().body(), site.caller());
						adapted = targetFor(site, compiled.method(), compiled.declaration(), compiled.owner(), compiled.entry());
					}
					synchronized (this) {
						if (template != current) continue;
						MutableCallSite call = site(site);
						if (call == null) return adapted;
						call.setTarget(adapted);
						MutableCallSite.syncAll(new MutableCallSite[] {call});
						return adapted;
					}
				}
				try {
					DynSource.load(site.caller(), name.substring(0, name.lastIndexOf('.')));
				} catch (IllegalStateException exc) {
					throw new IllegalStateException("dynimport " + name + " is not defined: " + exc.getMessage(), exc);
				}
				Symbol exported = exported(site.caller());
				if (exported != null) {
					var request = site.request() == null ? null
						: new DynGenerics.Request(DynGenerics.renamed(site.request().body(), exported.name.substring(exported.name.lastIndexOf('.') + 1)), site.request().open());
					MethodHandle forward = exported.link(site.type(), site.mode(), site.caller(), request).dynamicInvoker();
					synchronized (this) {
						if (target != null || template != null || reader != null) continue;
						MutableCallSite call = site(site);
						if (call != null) call.setTarget(forward);
					}
					return forward;
				}
				String local = name.substring(name.lastIndexOf('.') + 1), owner = name.substring(0, name.lastIndexOf('.'));
				if (local.startsWith(CONSTRUCTOR)) {
					if (!packages.containsKey(owner)) throw new IllegalStateException("dynimport package " + owner + " is not defined");
					construct(declaring(space(), owner), local, site.caller());
				}
				synchronized (this) {
					if (target == null && template == null) throw new IllegalStateException("dynimport " + name + " is not defined");
				}
			}
		}
	}

	private static String ensureMain(String source) {
		if (source.contains("fn main")) {
			return source;
		}
		return source + "\nfn main() {}\n";
	}

	static Path compileSpecialization(DynDeclarations.Snapshot snapshot, String request, String arguments, Class<?> caller) throws IOException, InterruptedException {
		return DynCompiler.compile(null, "", caller, snapshot, false, null, request, arguments,
			DynDeclarationImports.capture(DynSpace.of(caller).visibleOwners(), snapshot, Map.of()));
	}

	static void loadSourcePackage(String pkg, Path jar, Class<?> caller) throws Exception {
		ImportContext context = DynSpace.live.imports.computeIfAbsent(pkg, key -> new ImportContext());
		synchronized (context) {
			if (packages.containsKey(pkg)) return;
			List<String> retained = DynDeclarations.readImports(jar);
			DynDeclarations.Snapshot snapshot = DynDeclarations.read(jar);
			DynPackage home = new DynPackage(pkg, true);
			Class<?> program = register(home, jar, snapshot, List.of(), caller, null);
			context.declarations.addAll(retained);
			commitGlobals(DynSpace.live, context, snapshot, program);
			context.snapshot = snapshot;
			if (snapshot != null) DynSpace.live.owners.put(pkg, new DynDeclarationImports.Owner(snapshot, program));
			packages.put(pkg, home);
			Evaluations.changed();
		}
	}

	/** Loads an evaluation that declares nothing: its package stays what it is. */
	private static Class<?> evaluation(DynPackage home, Path jar, ImportContext context, List<Class<?>> types, Class<?> sourceOwner, Class<?> evaluated) throws Exception {
		DynSpace space = home.space;
		var owners = new LinkedHashSet<>(types);
		owners.add(evaluated);
		for (String name : context.published)
			if (space.symbols.get(home.name + "." + name) instanceof Symbol symbol && symbol.owner() != null) owners.add(symbol.owner());
		owners.addAll(DynLocals.owners(space, home.name));
		Class<?> program;
		try (var transaction = DynGlobals.begin(space)) {
			program = DynLoader.loadEvaluation(jar, home, new ArrayList<>(owners), sourceOwner, evaluated);
			transaction.commit();
		}
		var version = (DynLocals.Context) program.getClassLoader();
		version.markPublished();
		ForeignInterfaces.publishEvaluation(home.name, program);
		context.versions.add(new java.lang.ref.WeakReference<>(version));
		Evaluations.compiled(program);
		endVersions(space, home.name, context, program);
		return program;
	}

	private static void commitGlobals(DynSpace space, ImportContext context, DynDeclarations.Snapshot next, Class<?> program) {
        context.carrierOwners = NominalClasses.signatureOwners(program);
		if (next == null) return;
		DynGlobals.release(space.slots, context.globals, next.globals());
		context.globals = next.globals();
		context.globalOwners.keySet().retainAll(next.globals());
		// A value whose type every program has needs no class of the program
		// that declared the variable.
		var loader = (DynLoader.ChildFirst) program.getClassLoader();
		for (var variable : next.globalClasses().entrySet())
			if (!variable.getValue().stream().allMatch(loader::common)) context.globalOwners.putIfAbsent(variable.getKey(), program);
	}

	private static Class<?> register(DynPackage home, Path jar, DynDeclarations.Snapshot snapshot, List<Class<?>> owners, Class<?> sourceOwner, String constructor) throws Exception {
		String pkg = home.name;
		try (var transaction = DynGlobals.begin(home.space)) {
		HashMap<String, String> ambiguous = DynDeclarations.readABI(jar);
		Map<String, DynGenerics.Export> generics = DynGenerics.exports(jar);
		ImportContext context = home.space.imports.get(pkg);
		if (snapshot != null) {
			// A function that stays in an earlier program still meets the new ones.
			var retained = new LinkedHashSet<>(owners);
			for (String name : context.published) {
				if (ambiguous.containsKey(name) || generics.containsKey(name) || !retains(snapshot, name)) continue;
				if (home.space.symbols.get(pkg + "." + name) instanceof Symbol symbol && symbol.owner() != null) retained.add(symbol.owner());
			}
			retained.addAll(DynLocals.owners(home.space, pkg, jar, snapshot.functions()));
			owners = new ArrayList<>(retained);
		}
		Class<?> program = DynLoader.load(jar, home, owners, sourceOwner);
		// Its initializers can have removed the package.
		DynSpace space = home.space;
		var symbols = space.symbols;
		var version = (DynLocals.Context) program.getClassLoader();
		List<Class<?>> kept = version.declarationOwners();
		HashMap<String, MethodHandle> targets = new HashMap<>();
		for (Method method : ProgramParts.declaredMethods(program)) {
			if (!Modifier.isStatic(method.getModifiers())) {
				continue;
			}
			String name = method.getName();
			if (name.equals("main") || name.equals("able_main") || name.equals("$eval")) {
				continue;
			}
			if (!ambiguous.containsKey(name)) continue;
			MethodHandle target = MethodHandles.publicLookup().unreflect(method);
			targets.put(name, target);
		}
        DynLocals.Publication local = DynLocals.prepare(program, snapshot == null ? null : snapshot.functions());
		transaction.commit();
        local.publish();
		// A definition can change a struct its literals already construct.
		if (constructor == null || constructor.isEmpty()) for (var entry : symbols.entrySet())
			if (entry.getKey().startsWith(pkg + "." + CONSTRUCTOR)) entry.getValue().update(null, null, null);
		if (snapshot != null) {
			for (String name : snapshot.functions()) {
				if (name.equals("main") || targets.containsKey(name) || generics.containsKey(name)) continue;
				Symbol previous = symbols.get(pkg + "." + name);
				if (previous != null) previous.update(null, null, null);
			}
		}
		for (var entry : targets.entrySet()) {
			String name = entry.getKey();
			String shape = ambiguous.get(name);
			Symbol symbol = space.symbol(pkg + "." + exported(name, constructor));
			symbol.update(entry.getValue(), shape.isEmpty() ? null : shape, program);
			if (name.startsWith(READER))
				space.symbol(pkg + "." + name.substring(READER.length())).updateVariable(symbol);
		}
		var published = new HashSet<String>();
		for (String name : targets.keySet()) published.add(exported(name, constructor));
		for (String name : generics.keySet()) published.add(exported(name, constructor));
		for (String name : generics.keySet()) {
			var template = new DynGenerics.Template(pkg, name, snapshot, program, kept);
			template.method = generics.get(name).method();
			template.contracts = generics.get(name).contracts();
			space.symbol(pkg + "." + exported(name, constructor)).updateGeneric(template);
		}
		ForeignInterfaces.publish(pkg, program);
		if ((constructor == null || constructor.isEmpty()) && snapshot != null) withdraw(space, pkg, context, published, snapshot);
		context.published.addAll(published);
		if (space.removed == null) context.versions.add(new java.lang.ref.WeakReference<>(version));
		else version.end();
		return program;
		}
	}

	/**
	 * Every unit compiles the package's declarations again, so a name that the
	 * last one lacks is of an earlier version: a method of a struct that has
	 * changed since, say. Only variables and the functions that came with them
	 * stay where they are.
	 */
	private static void withdraw(DynSpace space, String pkg, ImportContext context, Set<String> current, DynDeclarations.Snapshot snapshot) {
		for (var names = context.published.iterator(); names.hasNext();) {
			String name = names.next();
			if (current.contains(name) || retains(snapshot, name)) continue;
			names.remove();
			Symbol symbol = space.symbols.get(pkg + "." + name);
			if (symbol != null) symbol.update(null, null, null);
			if (name.startsWith(IMPLEMENTATION_BODY)) space.symbols.remove(pkg + "." + name); // no source can name it
		}
	}

	private static boolean retains(DynDeclarations.Snapshot snapshot, String name) {
		return !snapshot.functions().contains(name) && snapshot.callables().contains(name)
			|| name.startsWith(READER) && snapshot.variables().containsKey(name.substring(READER.length()));
	}

	/** Ends the programs of a package that the current one uses nothing of. */
	private static void endVersions(DynSpace space, String pkg, ImportContext context, Class<?> program) {
		var used = new HashSet<ClassLoader>();
		used.add(program.getClassLoader());
		Evaluations.addLoaders(used);
		for (Class<?> owner : ((DynLocals.Context) program.getClassLoader()).declarationOwners()) used.add(owner.getClassLoader());
		for (Class<?> owner : context.owners()) used.add(owner.getClassLoader());
		for (String name : context.published) {
			Symbol symbol = space.symbols.get(pkg + "." + name);
			if (symbol != null && symbol.owner() instanceof Class<?> owner) used.add(owner.getClassLoader());
		}
		DynLocals.owners(space, pkg).forEach(owner -> used.add(owner.getClassLoader()));
		if (space.owners.get(pkg) instanceof DynDeclarationImports.Owner owner) used.add(owner.program().getClassLoader());
		boolean ended = false;
		for (var versions = context.versions.iterator(); versions.hasNext();) {
			DynLocals.Context version = versions.next().get();
			if (used.contains(version)) continue;
			versions.remove();
			if (version == null) continue;
			version.end();
			ended = true;
		}
		if (ended) CallCaches.ended();
	}

	// The compiled function of an exported name.
	private static String entryName(String name) {
		return name.startsWith(CONSTRUCTOR)
			? CONSTRUCTOR_SOURCE + name.substring(CONSTRUCTOR.length()).replace("+", "").replace('$', '_') : name;
	}

	private static String exported(String name, String constructor) {
		return constructor != null && !constructor.isEmpty() && name.startsWith(CONSTRUCTOR_SOURCE) ? constructor : name;
	}
}
