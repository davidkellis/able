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
import java.net.URL;
import java.net.URLClassLoader;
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
	private static synchronized void changedInterfaceProofs() {
		SwitchPoint previous = interfaceProofs;
		interfaceProofs = new SwitchPoint();
		SwitchPoint.invalidateAll(new SwitchPoint[] {previous});
	}

	static Set<String> implementationImports(String owner) {
		ImportContext context = imports.get(owner);
		return context == null ? Set.of() : context.implementationImports;
	}

	static void publishInterfaceProof(String pkg, String key, ForeignInterfaces.ProofHint proof) {
		var previous = imports.computeIfAbsent(pkg, name -> new ImportContext()).proofs.put(key, proof);
		if (!proof.equals(previous)) changedInterfaceProofs();
	}

	static List<ForeignInterfaces.ProofHint> interfaceProofHints() {
		List<ForeignInterfaces.ProofHint> sources = new ArrayList<>();
		for (ImportContext context : imports.values()) {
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
				try { jar = compile(unit, caller, context.snapshot, evaluate, null, null, typeImports); }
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
		private final HashMap<Site, MutableCallSite> sites = new HashMap<>();
        private static final class OwnedSite extends MutableCallSite {
            final Site site;
            final DynReferences.ValuePlan value;
            OwnedSite(Site site, MethodHandle target) {this(site,target,null);}
            OwnedSite(Site site, MethodHandle target, DynReferences.ValuePlan value) {super(target);this.site=site;this.value=value;}
        }
        private final List<java.lang.ref.WeakReference<OwnedSite>> ownedSites = new ArrayList<>();

        // The defining constant pool owns these sites and their caller classes.
        // A namespace must not keep every retired importing loader alive.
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
            var changed = new ArrayList<MutableCallSite>(sites.values());
            // Retargeting a reference can add its capture site to the map.
            for (var entry : List.copyOf(sites.entrySet())) entry.getValue().setTarget(targetFor(entry.getKey()));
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
			MutableCallSite call = sites.get(key);
			if (call == null) {
				call = new MutableCallSite(targetFor(key));
				sites.put(key, call);
			}
			return call;
		}

        synchronized CallSite linkInitial(MethodType type, String mode, Class<?> caller,
                MethodHandle initial, String shape, Class<?> owner) {
            if (mode.equals("reference")) {
                var capture = linkInitial(MethodType.methodType(DynSpawns.Target.class), "capture", caller, initial, shape, owner).dynamicInvoker();
                return new ConstantCallSite(MethodHandles.constant(FieldValue.class, DynReferences.reference(this, capture, caller)).asType(type));
            }
            Site key = new Site(type, mode, caller, null);
            return sites.computeIfAbsent(key, site -> new MutableCallSite(targetFor(site, initial, shape, owner)));
        }

		synchronized void update(MethodHandle next, String ableShape, Class<?> owner) {
			template = null;
			if (next != null) reader = null;
			target = next;
			ambiguousShape = ableShape;
			targetOwner = owner;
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
				MutableCallSite call = sites.get(site);
				if (reader != null) return targetFor(site);
				call.setTarget(functionReference(site));
				MutableCallSite.syncAll(new MutableCallSite[] {call});
				return call.getTarget();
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

		private FieldValue method(Class<?> caller) {
			synchronized (this) { if (template == null || !template.method) return null; }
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
			String owner = name.substring(0, dot), callee = name.substring(dot + 1).replace(MEMBER, ".");
			String entry = CALLER + arity + "_" + callee.replace(".", "__");
			Symbol forward = symbols.computeIfAbsent(owner + "." + entry, Symbol::new);
			boolean defined;
			synchronized (forward) { defined = forward.target != null || forward.template != null; }
			if (!defined) {
				String params = java.util.stream.IntStream.range(0, arity).mapToObj(i -> "a" + i)
					.collect(java.util.stream.Collectors.joining(", "));
				compileDefinition(new DynPackage(owner), "fn " + entry + "(" + params + ") { "
					+ callee + "(" + params + ") }", caller, false);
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
						MutableCallSite call = sites.get(site);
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
						MutableCallSite call = sites.get(site);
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

	private static Path compile(String source, Class<?> caller) throws IOException, InterruptedException {
		return compile(source, caller, null);
	}

	private static Path compile(String source, Class<?> caller, DynDeclarations.Snapshot snapshot) throws IOException, InterruptedException {
		return compile(source, caller, snapshot, false);
	}

	private static Path compile(String source, Class<?> caller, DynDeclarations.Snapshot snapshot, boolean evaluate) throws IOException, InterruptedException {
		return compile(source, caller, snapshot, evaluate, null, null);
	}

	static Path compileSpecialization(DynDeclarations.Snapshot snapshot, String request, String arguments, Class<?> caller) throws IOException, InterruptedException {
		return compile("", caller, snapshot, false, request, arguments);
	}

	private static Path compile(String source, Class<?> caller, DynDeclarations.Snapshot snapshot, boolean evaluate, String request, String genericArguments) throws IOException, InterruptedException {
		return compile(source, caller, snapshot, evaluate, request, genericArguments,
			DynDeclarationImports.capture(declarationOwners, snapshot, Map.of()));
	}

	private static Path compile(String source, Class<?> caller, DynDeclarations.Snapshot snapshot, boolean evaluate, String request, String genericArguments, DynDeclarationImports.Input typeImports) throws IOException, InterruptedException {

		String compiler = ProcessState.environment("ABLEGRAAL");
		if (compiler == null || compiler.isEmpty()) {
			throw new IllegalStateException(DynCompiler.missing());
		}
		Path dir = DynArtifacts.directory("source-");
		boolean retained = false;
		try {
			Path src = dir.resolve("dyn.able");
			Path jar = dir.resolve("dyn.jar");
			Path diagnostic = dir.resolve("parse-error.txt");
			Files.writeString(src, source, StandardCharsets.UTF_8);
			List<String> args = new ArrayList<>(List.of(compiler, "-dynamic-source", "-dynamic-diagnostic", diagnostic.toString(), "-o", jar.toString()));
			typeImports.arguments(args, dir);
			if (evaluate) args.add("-dynamic-eval");
			if (request != null) {
				Path demand = dir.resolve("generic-request.json");
				Files.writeString(demand, request, StandardCharsets.UTF_8);
				args.addAll(List.of("-dynamic-generic", demand.toString()));
			}
			if (genericArguments != null && !genericArguments.isEmpty()) {
				Path types = dir.resolve("generic-arguments.txt");
				Files.writeString(types, genericArguments, StandardCharsets.UTF_8);
				args.addAll(List.of("-dynamic-generic-arguments", types.toString()));
			}
			if (snapshot != null) {
				Path prior = dir.resolve("declarations.txt");
				Files.writeString(prior, snapshot.source(), StandardCharsets.UTF_8);
				args.addAll(List.of("-dynamic-state", prior.toString()));
			}
			DynSource.arguments(args, caller);
			String anchor = DynSource.context(caller);
			if (anchor != null) args.addAll(List.of("-context-entry", anchor));
			try {
				InterfaceDemands.arguments(args, caller, dir);
				InterfaceDemands.retained(args, snapshot, dir);
			}
			catch (Exception exc) { throw new IOException("interface method requests: " + exc.getMessage(), exc); }
			args.add(src.toString());
			DynCompiler.Result compiled = LinkedLibraries.compile(args, caller, jar);
			byte[] output = compiled.output();
			int code = compiled.exit();
			if (code != 0) {
				DynParseFailure failure = DynParseFailure.read(diagnostic, source.getBytes(StandardCharsets.UTF_8).length);
				if (failure != null) throw failure;
				throw new IllegalStateException(DynCompiler.message(output));
			}
			retained = true;
			return jar;
		} finally { if (!retained && request != null) DynArtifacts.remove(dir); }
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
		DynGlobals.release(context.globalOwners.keySet(), next.globals());
		context.globalOwners.keySet().retainAll(next.globals());
		for (String key : next.globals()) context.globalOwners.putIfAbsent(key, program);
	}

	private static Class<?> register(String pkg, Path jar, DynDeclarations.Snapshot snapshot, List<Class<?>> owners, Class<?> sourceOwner, String constructor) throws Exception {
		try (var transaction = DynGlobals.begin()) {
		HashMap<String, String> ambiguous = readABI(jar);
		Map<String, DynGenerics.Export> generics = DynGenerics.exports(jar);
		Class<?> program = load(jar, pkg, owners, sourceOwner);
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
			if (entry.getKey().startsWith(pkg + "." + CONSTRUCTOR)) entry.getValue().update(null, null, program);
		if (snapshot != null) {
			for (String name : snapshot.functions()) {
				if (name.equals("main") || targets.containsKey(name) || generics.containsKey(name)) continue;
				Symbol previous = symbols.get(pkg + "." + name);
				if (previous != null) previous.update(null, null, program);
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
		for (String name : generics.keySet()) {
			var template = new DynGenerics.Template(pkg, name, snapshot, program, owners);
			template.method = generics.get(name).method();
			template.contracts = generics.get(name).contracts();
			symbols.computeIfAbsent(pkg + "." + exported(name, constructor), Symbol::new).updateGeneric(template);
		}
		ForeignInterfaces.publish(pkg, program);
		return program;
		}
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

	private static Class<?> load(Path jar, String pkg) throws Exception {
		return load(jar, pkg, List.of());
	}
	static Class<?> load(Path jar, String pkg, List<Class<?>> owners) throws Exception {
		return load(jar,pkg,owners,null,null,null);
	}
	static Class<?> load(Path jar, String pkg, List<Class<?>> owners, Class<?> sourceOwner) throws Exception {
        return load(jar,pkg,owners,null,sourceOwner,null);
    }
	static Class<?> loadScoped(Path jar, List<Class<?>> owners, MethodHandles.Lookup owner, byte[] expectedSource, Class<?> classes) throws Exception {
		try (var archive = new ZipFile(jar.toFile())) {
			var entry = archive.getEntry("META-INF/able-jvm-scoped-program");
			if (entry == null || !java.util.Arrays.equals(expectedSource,archive.getInputStream(entry).readAllBytes()))
				throw new IOException("scoped helper does not retain its owner's source");
		}
		String pkg = owner.lookupClass().getClassLoader() instanceof DynLocals.Context context ? context.ablePackage() : "";
		return load(jar,pkg,owners,owner,owner.lookupClass(),classes);
	}
	private static Class<?> load(Path jar, String pkg, List<Class<?>> owners, MethodHandles.Lookup nativeOwner, Class<?> sourceOwner, Class<?> classes) throws Exception {
		URL url = jar.toUri().toURL();
		Class<?> program = LinkedLibraries.load(jar, libraries ->
			new ChildFirst(url, Dyn.class.getClassLoader(), pkg, owners, libraries, classes).loadClass("able.prog.Program"));
		if (nativeOwner != null) ScopedGlobals.bind(program,nativeOwner);
        if (sourceOwner != null) NativeModules.bind(program,sourceOwner);
		Diagnostics.register(program);
		Replacements.loaded(program);
		try { program.getMethod("$initialize").invoke(null); }
        catch (java.lang.reflect.InvocationTargetException failure) {
            Throwable cause = failure.getCause();
            if (cause instanceof RuntimeException raised) throw raised;
            if (cause instanceof java.lang.Error fatal) throw fatal;
            throw failure;
        }
		return program;
	}
	private static final java.util.concurrent.atomic.AtomicLong loaderIDs = new java.util.concurrent.atomic.AtomicLong();

	private static final class ChildFirst extends URLClassLoader implements DynLocals.Context {
		private final Set<String> shared;
		private final Map<String, Class<?>> sharedArrays;
		private final NominalClasses nominals;
		private final String pkg;
        private final List<Class<?>> declarationOwners;
        private volatile boolean published;
		private final Class<?> generated; // the program whose generated classes this one uses
		private final Set<String> generatedNames;
		private final List<NominalClasses> globalNominals = new ArrayList<>(), linkedNominals = new ArrayList<>();
		private final Map<String, Class<?>> globalClasses = new HashMap<>();

		ChildFirst(URL url, ClassLoader parent, String pkg, List<Class<?>> owners, List<Class<?>> libraries, Class<?> generated) throws IOException {
			super("able-dynamic-" + loaderIDs.incrementAndGet(), new URL[] {url}, parent);
			var runtime = RuntimeABI.shared(url);
			shared = runtime.classes();
			sharedArrays = runtime.arrays();
			nominals = new NominalClasses(url, Dyn.class, parent, shared, sharedArrays);
			this.pkg = pkg;
			this.generated = generated;
			this.generatedNames = generated == null ? Set.of() : generatedNames(generated);
            this.declarationOwners = List.copyOf(owners);
			for (Class<?> owner : owners) globalNominals.add(nominals.against(owner, false));
			for (Class<?> library : libraries) linkedNominals.add(nominals.against(library, true));
		}
		public String ablePackage() { return pkg; }

		/** The generated classes of a program, except those named only by a serial number. */
		private static Set<String> generatedNames(Class<?> program) throws IOException {
			Set<String> names = new HashSet<>();
			if (program.getClassLoader() instanceof ChildFirst helper) names.addAll(helper.generatedNames);
			try (ZipFile archive = new ZipFile(Path.of(java.net.URI.create(program.getProtectionDomain().getCodeSource().getLocation().toExternalForm())).toFile())) {
				archive.stream().map(entry -> entry.getName()).filter(name -> name.startsWith("able/prog/") && name.endsWith(".class"))
					.map(name -> name.substring(0, name.length() - ".class".length()).replace('/', '.'))
					.filter(name -> !ProgramParts.programClass(name) && !serial.matcher(name).matches()).forEach(names::add);
			}
			return names;
		}
		private static final java.util.regex.Pattern serial = java.util.regex.Pattern.compile("able\\.prog\\.[A-Za-z]+_?[0-9]{1,9}");
        public boolean published() { return published; }
        public void markPublished() { published = true; }
        public List<Class<?>> declarationOwners() { return declarationOwners; }

		@Override
		protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
			Class<?> array = sharedArrays.get(name);
			if (array != null) return array;
			if (shared.contains(name)
					|| name.equals("able.prog.Dyn") || name.startsWith("able.prog.Dyn$")
					|| name.equals("able.prog.DynGenerics") || name.startsWith("able.prog.DynGenerics$")
					|| name.equals("able.prog.DynSpawns") || name.startsWith("able.prog.DynSpawns$")
					|| name.equals("able.prog.DynReferences") || name.startsWith("able.prog.DynReferences$")
					|| name.equals("able.prog.DynGenericProfiles") || name.startsWith("able.prog.DynGenericProfiles$")
					|| name.equals("able.prog.ScopedGlobals") || name.startsWith("able.prog.ScopedGlobals$")
					|| name.equals("able.prog.ScopedCalls") || name.startsWith("able.prog.ScopedCalls$")
					|| name.equals("able.prog.DynSemanticTypes") || name.startsWith("able.prog.DynSemanticTypes$")
					|| name.equals("able.prog.DynCompiler") || name.startsWith("able.prog.DynCompiler$")
					|| name.equals("able.prog.Futures") || name.startsWith("able.prog.Futures$")
					|| name.equals("able.prog.GeneratorRuntime") || name.startsWith("able.prog.GeneratorRuntime$")
					|| name.equals("able.prog.Chan") || name.startsWith("able.prog.Chan$")
					|| name.equals("able.prog.ChannelBuffer") || name.startsWith("able.prog.ChannelBuffer$")
					|| name.equals("able.prog.AwaitProtocol") || name.startsWith("able.prog.AwaitProtocol$")
					|| name.equals("able.prog.AwaitBuiltins") || name.startsWith("able.prog.AwaitBuiltins$")
					|| name.equals("able.prog.AwaitNativeSupport") || name.equals("able.prog.ChannelAwait") || name.startsWith("able.prog.ChannelAwait$")
					|| name.equals("able.prog.NativeProcess") || name.equals("able.prog.Terminal") || name.equals("able.prog.NativeOS") || name.startsWith("able.prog.NativeOS$")
                    || name.equals("able.prog.FileHandle") || name.equals("able.prog.FileText") || name.equals("able.prog.StringStorage") || name.equals("able.prog.FileSystem") || name.startsWith("able.prog.FileSystem$")
					|| name.equals("able.prog.ProcessIO") || name.startsWith("able.prog.ProcessIO$") || name.equals("able.prog.ProcessState") || name.startsWith("able.prog.ProcessState$") || name.equals("able.prog.RawSync") || name.equals("able.prog.Mutex") || name.equals("able.prog.KernelFailure")
					|| name.equals("able.prog.HashStorage") || name.startsWith("able.prog.HashStorage$")
					|| name.equals("able.prog.UnicodeFold") || name.equals("able.prog.UnicodeFoldData")
					|| name.equals("able.prog.WideInteger") || name.equals("able.prog.WideDivision")
					|| name.equals("able.prog.DynRouting") || name.equals("able.prog.DynSource") || name.startsWith("able.prog.DynSource$")
					|| name.equals("able.prog.DynFormatting") || name.equals("able.prog.DynScalars") || name.equals("able.prog.DynPackage") || name.equals("able.prog.Diagnostics")
					|| name.equals("able.prog.Console") || name.startsWith("able.prog.Console$")) {
				return super.loadClass(name, resolve);
			}
			if (generatedNames.contains(name)) return Class.forName(name, false, generated.getClassLoader());
			if (name.startsWith("able.prog.")) {
				Class<?> nominal = nominals.sharedClass(name);
				if (nominal != null) return nominal;
				synchronized (globalClasses) {
					Class<?> known = globalClasses.get(name);
					if (known != null) return known;
					for (NominalClasses source : NominalClasses.inOrder(name, globalNominals, linkedNominals)) {
						Map<String, Class<?>> graph = source.sharedGraph(name);
						if (graph == null) continue;
						boolean conflict = false;
						for (var entry : graph.entrySet()) {
							Class<?> previous = globalClasses.get(entry.getKey());
							if (previous != null && previous != entry.getValue()) conflict = true;
						}
						if (!conflict) { globalClasses.putAll(graph); return graph.get(name); }
					}
				}
				if (nominals.requiresOriginal(name))
					throw new ClassNotFoundException("unverified original nominal class " + name);
				synchronized (getClassLoadingLock(name)) {
					Class<?> loaded = findLoadedClass(name);
					if (loaded == null) {
						try {
							loaded = findClass(name);
						} catch (ClassNotFoundException missing) {
							return super.loadClass(name, resolve);
						}
					}
					if (resolve) {
						resolveClass(loaded);
					}
					return loaded;
				}
			}
			return super.loadClass(name, resolve);
		}
	}
}
