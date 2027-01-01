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
	private static final ConcurrentHashMap<String, Symbol> symbols = new ConcurrentHashMap<>();
	private static final ConcurrentHashMap<String, ImportContext> imports = new ConcurrentHashMap<>();
	private static final ConcurrentHashMap<String, DynPackage> packages = new ConcurrentHashMap<>();
	private static final ConcurrentHashMap<String, DynDeclarationImports.Owner> declarationOwners = new ConcurrentHashMap<>();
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

	private static final class ImportContext {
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
		String source() { return String.join("\n", declarations); }
	}

	static void noteImplementationImport(String owner, String imported) {
		if (imports.computeIfAbsent(owner, key -> new ImportContext()).implementationImports.add(imported)) changedInterfaceProofs();
	}

	private static volatile SwitchPoint interfaceProofs = new SwitchPoint();
	static SwitchPoint interfaceProofs() { return interfaceProofs; }
	static synchronized void changedInterfaceProofs() {
		SwitchPoint previous = interfaceProofs;
		interfaceProofs = new SwitchPoint();
		SwitchPoint.invalidateAll(new SwitchPoint[] {previous});
	}

	static Set<String> implementationImports(String owner) {
		ImportContext context = imports.get(owner);
		return context == null ? Set.of() : context.implementationImports;
	}

	static void publishInterfaceProof(String pkg, String key, ForeignInterfaces.ProofHint proof) {
		imports.computeIfAbsent(pkg, name -> new ImportContext()).proofs.put(key, proof);
	}

	static List<ForeignInterfaces.ProofHint> interfaceProofHints() {
		List<ForeignInterfaces.ProofHint> sources = new ArrayList<>();
		for (ImportContext context : imports.values()) {
			context.proofs.values().removeIf(ForeignInterfaces.ProofHint::gone);
			sources.addAll(context.proofs.values());
		}
		return sources;
	}

	public static DynPackage defPackage(String name) {
		synchronized (imports.computeIfAbsent(name, key -> new ImportContext())) {
			return packages.computeIfAbsent(name, DynPackage::new);
		}
	}

	public static DynPackage findPackage(String name) {
		return packages.get(name);
	}

	/** The functions, variables, types and implementations of a package; null when they are not known. */
	static List<DynDeclarations.Name> names(String pkg) {
		ImportContext context = imports.get(pkg);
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
	private static void construct(String pkg, String constructor, Class<?> caller) {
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
		compileDefinition(new DynPackage(pkg), "fn " + name + "(" + String.join(", ", params) + ") { "
			+ parts[0] + " { " + String.join(", ", fields) + " } }", caller, false, constructor);
	}

	private static Class<?> compileDefinition(DynPackage pkg, String source, Class<?> caller, boolean evaluate) {
		return compileDefinition(pkg, source, caller, evaluate, null);
	}

	private static Class<?> compileDefinition(DynPackage pkg, String source, Class<?> caller, boolean evaluate, String constructor) {
		if (pkg == null || pkg.name == null || pkg.name.isEmpty()) {
			throw new IllegalStateException("dyn.def requires a package");
		}
		try {
			String destination = DynRouting.resolve(pkg.name, source);
			ImportContext context = imports.computeIfAbsent(destination, name -> new ImportContext());
			synchronized (context) {
				// Static imports are hoisted by the compiler. Appending them keeps
				// an optional source package declaration in its required first slot.
				String retainedSource = context.snapshot == null ? context.source() : "";
				String unit = retainedSource.isEmpty() ? source : source + "\n" + retainedSource;
				var typeImports = DynDeclarationImports.capture(declarationOwners, context.snapshot, context.typeOwners);
				Path jar;
				try { jar = DynCompiler.compile(unit, caller, context.snapshot, evaluate, null, null, typeImports); }
				catch (DynParseFailure failure) {
					// Its position must not count the retained imports.
					if (unit != source) DynRouting.parse(pkg.name, source);
					throw failure;
				}
				List<String> retained = readImports(jar);
				DynDeclarations.Snapshot next = DynDeclarations.read(jar);
				var selectedTypes = typeImports.select(next);
				var owners = new ArrayList<>(context.owners());
				owners.addAll(selectedTypes.classes());
				defPackage(destination);
				Class<?> sourceOwner = caller;
                var previous = declarationOwners.get(destination);
                if (sourceOwner == null && previous != null) sourceOwner = previous.program();
                Class<?> program = register(destination, jar, next, owners, sourceOwner, constructor);
				context.declarations.addAll(retained);
				commitGlobals(context, next, program);
				if (constructor != null) return program;
				context.snapshot = next;
				context.typeOwners = selectedTypes.owners();
				if (next != null) declarationOwners.put(destination, new DynDeclarationImports.Owner(next, program));
				endVersions(destination, context, program);
				return program;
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

	private static List<String> readImports(Path jar) throws IOException {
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

	// The producer owns the semantic encoder. Evaluation never guesses a scalar
	// ABI and never publishes its synthetic entry as a package-level symbol.
	public static Object tryEval(DynPackage pkg, String source, Class<?> caller) {
		try {
			Class<?> program = compileDefinition(pkg, source, caller, true);
			for (Method method : ProgramParts.declaredMethods(program)) {
				if (!method.getName().equals("$eval")) continue;
				String declaration = readABI(Path.of(program.getProtectionDomain().getCodeSource().getLocation().toURI())).get("$eval");
				if (declaration != null && declaration.isEmpty()) declaration = null;
				MethodHandle target = MethodHandles.publicLookup().unreflect(method);
				DynResults.Encoded encoded = DynResults.encode(target, declaration, program, "$eval");
				if (encoded == null) throw new IllegalStateException("dynamic eval result has unsupported shape");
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
		return symbols.computeIfAbsent(pkg + "." + name, Symbol::new).link(type, mode, caller.lookupClass(), DynGenerics.request(caller.lookupClass(), request));
	}

	/**
	 * A public method of the package that declares the value's type: its method
	 * set is visible wherever the value is (spec 9.4), whether or not the
	 * calling code could name it when it was compiled. A package that cannot be
	 * read has none; missingField says so where that ends in an error.
	 */
	static FieldValue declaredMethod(Object value, String name) {
		Class<?> type = value.getClass();
		var known = declaredMethods.get(type);
		FieldValue method = known.get(name);
		if (method != null) return method;
		String pkg = NominalClasses.packageOf(type);
		if (pkg == null) return null;
		try { DynSource.load(type, pkg); }
		catch (IllegalStateException unavailable) {
			unreadable.put(pkg, String.valueOf(unavailable.getMessage()));
			return null;
		}
		unreadable.remove(pkg);
		Symbol symbol = symbols.get(pkg + "." + name);
		method = symbol == null ? null : symbol.method(type);
		if (method == null) return null; // A later definition can add it.
		FieldValue first = known.putIfAbsent(name, method);
		return first == null ? method : first;
	}

	/** Why the package of a type could not be read when a method was looked up. */
	private static final Map<String, String> unreadable = new ConcurrentHashMap<>();

	static KernelFailure missingField(Object value, String name) {
		String pkg = NominalClasses.packageOf(value.getClass()), reason = pkg == null ? null : unreadable.get(pkg);
		return new KernelFailure("FieldError", "missing field '" + name + "'"
			+ (reason == null ? "" : "; the methods of package " + pkg + " cannot be used: " + reason.strip()));
	}

	/** Exported name of a method that a package's implementations give to values. */
	private static final String IMPLEMENTATION = "$impl$";
	/** Prefix of the compiled methods of implementations. */
	private static final String IMPLEMENTATION_BODY = "impl_";

	/**
	 * A method that the implementations of the value's own package give it, for
	 * an interface of one of the packages in contracts (spec 13.5).
	 */
	static FieldValue implementationMethod(Object value, String name, String contracts) {
		Class<?> type = value.getClass();
		String pkg = NominalClasses.packageOf(type), exported = IMPLEMENTATION + name;
		if (pkg == null) return null;
		declaredMethod(value, exported); // loads the package and keeps the reference
		Symbol symbol = symbols.get(pkg + "." + exported);
		return symbol != null && symbol.offered(contracts, NominalClasses.localName(type)) ? declaredMethod(value, exported) : null;
	}
	private static final ClassValue<ConcurrentHashMap<String, FieldValue>> declaredMethods = new ClassValue<>() {
		protected ConcurrentHashMap<String, FieldValue> computeValue(Class<?> type) { return new ConcurrentHashMap<>(); }
	};

	/** The function of a union's package that calls a method with a value of the union, or null. */
	static FieldValue unionMethod(String union, String name, String contracts) {
		int dot = union.lastIndexOf('.');
		Symbol own = symbols.get(union.substring(0, dot + 1) + name), impl = symbols.get(union.substring(0, dot + 1) + IMPLEMENTATION + name);
		boolean known = own != null && own.isMethod() || impl != null && impl.offered(contracts, "*" + union.substring(dot + 1));
		return known ? unionMember(union, RECEIVER + name) : null;
	}

	/** The function of a union's package that converts a value of the union to an interface, or null. */
	static FieldValue unionView(String union, String iface) {
		var owner = declarationOwners.get(union.substring(0, union.lastIndexOf('.')));
		if (owner == null) return null;
		try { symbols.computeIfAbsent(union + VIEW + iface, Symbol::new).variableCaller(1, owner.program()); }
		catch (IllegalStateException absent) { return null; }
		return unionMember(union, VIEW + iface);
	}

	private static FieldValue unionMember(String union, String member) {
		var owner = declarationOwners.get(union.substring(0, union.lastIndexOf('.')));
		return owner == null ? null : symbols.computeIfAbsent(union + member, Symbol::new).reference(owner.program());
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

	/** Prefix of the compiler's function that reads a package variable. */
	private static final String READER = "__able_read_";
	/** Prefix of the function that calls the value a package variable holds. */
	private static final String CALLER = "__able_call_";
	private static final String MEMBER = "#";
	private static final String RECEIVER = MEMBER + "^", VIEW = MEMBER + ">";
	private static final String CONSTRUCTOR = "$new$", CONSTRUCTOR_SOURCE = "__able_new_";

	static final class Symbol {
		private final String name;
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
        private static final class OwnedSite extends MutableCallSite {
            final Site site;
            final DynReferences.ValuePlan value;
            OwnedSite(Site site, MethodHandle target) {this(site,target,null);}
            OwnedSite(Site site, MethodHandle target, DynReferences.ValuePlan value) {super(target);this.site=site;this.value=value;}
        }
        private final List<java.lang.ref.WeakReference<OwnedSite>> ownedSites = new ArrayList<>();

        synchronized CallSite linkOwned(MethodType type, String mode, Class<?> caller) {
            if (mode.equals("reference")) {
                var capture=linkOwned(MethodType.methodType(DynSpawns.Target.class),"capture",caller).dynamicInvoker();
                return new ConstantCallSite(MethodHandles.constant(FieldValue.class,DynReferences.reference(this,capture,caller)).asType(type));
            }
            ownedSites.removeIf(reference -> reference.get()==null);
            Site key = new Site(type,mode,caller,null);
            var site = new OwnedSite(key,targetFor(key));
            ownedSites.add(new java.lang.ref.WeakReference<>(site));
            return site;
        }

        synchronized CallSite linkFunctionValue(MethodType type, Class<?> caller, DynReferences.ValuePlan plan) {
            ownedSites.removeIf(reference -> reference.get()==null);
            Site key=new Site(type,"function_value",caller,null);
            var site=new OwnedSite(key,plan.getter(name,target,ambiguousShape,targetOwner),plan);
            ownedSites.add(new java.lang.ref.WeakReference<>(site));
            return site;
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
			this.name = name;
		}

		synchronized CallSite link(MethodType type, String mode, Class<?> caller) {
			return link(type, mode, caller, null);
		}

		synchronized CallSite link(MethodType type, String mode, Class<?> caller, DynGenerics.Request request) {
			Site key = new Site(type, mode, caller, request);
			OwnedSite call = site(key);
			return call == null ? site(key, targetFor(key)) : call;
		}

        synchronized CallSite linkInitial(MethodType type, String mode, Class<?> caller,
                MethodHandle initial, String shape, Class<?> owner) {
            if (mode.equals("reference")) {
                var capture = linkInitial(MethodType.methodType(DynSpawns.Target.class), "capture", caller, initial, shape, owner).dynamicInvoker();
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
			if (site.mode().equals("capture") && (target != null || template != null)) {
				var selected = new DynSpawns.Target(name, target, ambiguousShape, targetOwner, target == null ? template : null);
				return MethodHandles.constant(DynSpawns.Target.class, selected).asType(type);
			}
			if (site.mode().equals("capture") && target == null && called())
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
			var capture = link(MethodType.methodType(DynSpawns.Target.class), "capture", site.caller()).dynamicInvoker();
			return MethodHandles.constant(FieldValue.class, DynReferences.reference(this, capture, site.caller())).asType(site.type());
		}

		// The first read of a name nothing has defined yet loads its source
		// package. A name still undefined is a reference that fails when called.
		private MethodHandle resolveReference(Site site) {
			try {
				DynSource.load(site.caller(), name.substring(0, name.lastIndexOf('.')));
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
			if (called() || !packages.containsKey(name.substring(0, name.lastIndexOf('.')))) return null;
			Symbol callee = symbols.computeIfAbsent(name + MEMBER + member, Symbol::new);
			var capture = callee.link(MethodType.methodType(DynSpawns.Target.class), "capture", caller).dynamicInvoker();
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
			return symbols.computeIfAbsent(origin.substring(0, dot) + local.substring(0, start) + origin.substring(dot) + local.substring(end), Symbol::new);
		}

		/** The program whose function this name stands for, or null. */
		synchronized Class<?> owner() { return targetOwner; }

		private FieldValue method(Class<?> caller) {
			return isMethod() ? reference(caller) : null;
		}

		private synchronized boolean isMethod() { return template != null && template.method; }

		private FieldValue reference(Class<?> caller) {
			var capture = link(MethodType.methodType(DynSpawns.Target.class), "capture", caller).dynamicInvoker();
			return DynReferences.reference(this, capture, caller);
		}

		private synchronized boolean offered(String contracts, String type) {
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
		private Symbol variableCaller(int arity, Class<?> caller) {
			int dot = name.lastIndexOf('.');
			String owner = name.substring(0, dot), callee = name.substring(dot + 1);
			String entry = CALLER + arity + "_" + callee.replace(VIEW, "__as_").replace(RECEIVER, "__with_").replace(MEMBER, "__");
			Symbol forward = symbols.computeIfAbsent(owner + "." + entry, Symbol::new);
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
				compileDefinition(new DynPackage(owner), "fn " + entry + "(" + typed + ") " + result + "{ " + body + " }", caller, false);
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
				if (variable) return site.mode().equals("capture") ? targetFor(site) : callVariable(site);
				synchronized (this) {
					if (site.mode().equals("capture") && template != null) return targetFor(site);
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
					construct(owner, local, site.caller());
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
		return DynCompiler.compile("", caller, snapshot, false, request, arguments,
			DynDeclarationImports.capture(declarationOwners, snapshot, Map.of()));
	}

	static void loadSourcePackage(String pkg, Path jar, Class<?> caller) throws Exception {
		ImportContext context = imports.computeIfAbsent(pkg, key -> new ImportContext());
		synchronized (context) {
			if (packages.containsKey(pkg)) return;
			List<String> retained = readImports(jar);
			DynDeclarations.Snapshot snapshot = DynDeclarations.read(jar);
			Class<?> program = register(pkg, jar, snapshot, List.of(), caller, null);
			context.declarations.addAll(retained);
			commitGlobals(context, snapshot, program);
			context.snapshot = snapshot;
			if (snapshot != null) declarationOwners.put(pkg, new DynDeclarationImports.Owner(snapshot, program));
			packages.put(pkg, new DynPackage(pkg));
		}
	}

	private static void commitGlobals(ImportContext context, DynDeclarations.Snapshot next, Class<?> program) {
        context.carrierOwners = NominalClasses.signatureOwners(program);
		if (next == null) return;
		DynGlobals.release(context.globals, next.globals());
		context.globals = next.globals();
		context.globalOwners.keySet().retainAll(next.globals());
		// A value whose type every program has needs no class of the program
		// that declared the variable.
		var loader = (DynLoader.ChildFirst) program.getClassLoader();
		for (var variable : next.globalClasses().entrySet())
			if (!variable.getValue().stream().allMatch(loader::common)) context.globalOwners.putIfAbsent(variable.getKey(), program);
	}

	private static Class<?> register(String pkg, Path jar, DynDeclarations.Snapshot snapshot, List<Class<?>> owners, Class<?> sourceOwner, String constructor) throws Exception {
		try (var transaction = DynGlobals.begin()) {
		HashMap<String, String> ambiguous = readABI(jar);
		Map<String, DynGenerics.Export> generics = DynGenerics.exports(jar);
		Class<?> program = DynLoader.load(jar, pkg, owners, sourceOwner);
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
		if (constructor == null) for (var entry : symbols.entrySet())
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
			Symbol symbol = symbols.computeIfAbsent(pkg + "." + exported(name, constructor), Symbol::new);
			symbol.update(entry.getValue(), shape.isEmpty() ? null : shape, program);
			if (name.startsWith(READER))
				symbols.computeIfAbsent(pkg + "." + name.substring(READER.length()), Symbol::new).updateVariable(symbol);
		}
		var published = new HashSet<String>();
		for (String name : targets.keySet()) published.add(exported(name, constructor));
		for (String name : generics.keySet()) published.add(exported(name, constructor));
		for (String name : generics.keySet()) {
			var template = new DynGenerics.Template(pkg, name, snapshot, program, kept);
			template.method = generics.get(name).method();
			template.contracts = generics.get(name).contracts();
			symbols.computeIfAbsent(pkg + "." + exported(name, constructor), Symbol::new).updateGeneric(template);
		}
		ForeignInterfaces.publish(pkg, program);
		ImportContext context = imports.get(pkg);
		if (constructor == null && snapshot != null) withdraw(pkg, context, published, snapshot);
		context.published.addAll(published);
		context.versions.add(new java.lang.ref.WeakReference<>(version));
		return program;
		}
	}

	/**
	 * Every unit compiles the package's declarations again, so a name that the
	 * last one lacks is of an earlier version: a method of a struct that has
	 * changed since, say. Only variables and the functions that came with them
	 * stay where they are.
	 */
	private static void withdraw(String pkg, ImportContext context, Set<String> current, DynDeclarations.Snapshot snapshot) {
		for (var names = context.published.iterator(); names.hasNext();) {
			String name = names.next();
			if (current.contains(name) || snapshot.callables().contains(name)
					|| name.startsWith(READER) && snapshot.variables().containsKey(name.substring(READER.length()))) continue;
			names.remove();
			Symbol symbol = symbols.get(pkg + "." + name);
			if (symbol != null) symbol.update(null, null, null);
			if (name.startsWith(IMPLEMENTATION_BODY)) symbols.remove(pkg + "." + name); // no source can name it
		}
	}

	/** Ends the programs of a package that the current one uses nothing of. */
	private static void endVersions(String pkg, ImportContext context, Class<?> program) {
		var used = new HashSet<ClassLoader>();
		used.add(program.getClassLoader());
		for (Class<?> owner : ((DynLocals.Context) program.getClassLoader()).declarationOwners()) used.add(owner.getClassLoader());
		for (Class<?> owner : context.owners()) used.add(owner.getClassLoader());
		for (String name : context.published) {
			Symbol symbol = symbols.get(pkg + "." + name);
			if (symbol != null && symbol.owner() instanceof Class<?> owner) used.add(owner.getClassLoader());
		}
		DynLocals.owners(pkg).forEach(owner -> used.add(owner.getClassLoader()));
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
		return constructor != null && name.startsWith(CONSTRUCTOR_SOURCE) ? constructor : name;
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
