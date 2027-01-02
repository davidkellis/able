package able.prog;

import java.io.IOException;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.ref.WeakReference;
import java.net.URL;
import java.nio.file.Path;
import java.security.CodeSource;
import java.security.ProtectionDomain;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.zip.ZipFile;

/** Loads the program of a dynamic artifact; it shares classes with the programs whose values it meets. */
final class DynLoader {
	private DynLoader() {}

	static Class<?> load(Path jar, DynPackage home, List<Class<?>> owners, Class<?> sourceOwner) throws Exception {
		return load(jar,home.name,home,owners,null,sourceOwner,null,null,null);
	}
	/** Loads an evaluation that declares nothing. Classes that its jar leaves out are those of evaluated, the program of its package. */
	static Class<?> loadEvaluation(Path jar, DynPackage home, List<Class<?>> owners, Class<?> sourceOwner, Class<?> evaluated) throws Exception {
		return load(jar,home.name,home,owners,null,sourceOwner,null,null,evaluated);
	}
	/** Loads a specialization of a function of program. */
	static Class<?> loadHelper(Path jar, String pkg, List<Class<?>> owners, Class<?> program) throws Exception {
		return load(jar,pkg,DynSpace.home(program),owners,null,program,null,program,null);
	}
	static Class<?> loadScoped(Path jar, List<Class<?>> owners, MethodHandles.Lookup owner, byte[] expectedSource, Class<?> classes) throws Exception {
		try (var archive = new ZipFile(jar.toFile())) {
			var entry = archive.getEntry("META-INF/able-jvm-scoped-program");
			if (entry == null || !java.util.Arrays.equals(expectedSource,archive.getInputStream(entry).readAllBytes()))
				throw new IOException("scoped helper does not retain its owner's source");
		}
		String pkg = owner.lookupClass().getClassLoader() instanceof DynLocals.Context context ? context.ablePackage() : "";
		return load(jar,pkg,DynSpace.home(owner.lookupClass()),owners,owner,owner.lookupClass(),classes,owner.lookupClass(),null);
	}
	private static Class<?> load(Path jar, String pkg, DynPackage home, List<Class<?>> owners, MethodHandles.Lookup nativeOwner, Class<?> sourceOwner, Class<?> classes, Class<?> base, Class<?> evaluated) throws Exception {
		URL url = jar.toUri().toURL();
		Class<?> program;
		try { program = LinkedLibraries.load(jar, libraries ->
			new ChildFirst(url, Dyn.class.getClassLoader(), pkg, home, owners, libraries, classes, base, evaluated).loadClass("able.prog.Program")); }
		catch (Throwable failure) { DynArtifacts.remove(jar.getParent()); throw failure; }
		DynArtifacts.retain(program, jar);
		if (nativeOwner != null) ScopedGlobals.bind(program,nativeOwner);
        if (sourceOwner != null) NativeModules.bind(program,sourceOwner);
		Diagnostics.register(program);
		Replacements.loaded(program);
		// Reflection would keep an object for each method of the program.
		MethodHandle initialize = MethodHandles.publicLookup().findStatic(program, "$initialize", MethodType.methodType(void.class));
		try { initialize.invokeExact(); }
		catch (Exception | java.lang.Error failure) { throw failure; }
		catch (Throwable failure) { throw new IllegalStateException(failure); }
		return program;
	}
	/** The runtime's own classes: one copy serves every program of a process. */
	private static final Set<String> runtime = Set.of(
		"able.prog.AwaitBuiltins", "able.prog.AwaitNativeSupport", "able.prog.AwaitProtocol", "able.prog.Chan",
		"able.prog.ChannelAwait", "able.prog.ChannelBuffer", "able.prog.Console", "able.prog.Diagnostics", "able.prog.Dyn",
		"able.prog.CallCaches", "able.prog.DynCompiler", "able.prog.DynMembers", "able.prog.DynSpace", "able.prog.DynFormatting", "able.prog.DynGenericProfiles", "able.prog.DynGenerics",
		"able.prog.DynLoader", "able.prog.DynPackage", "able.prog.DynReferences", "able.prog.DynRouting", "able.prog.DynScalars",
		"able.prog.DynSemanticTypes", "able.prog.DynSource", "able.prog.DynSpawns", "able.prog.Evaluations", "able.prog.FileHandle", "able.prog.FileSystem",
		"able.prog.FileText", "able.prog.Futures", "able.prog.GeneratorRuntime", "able.prog.HashStorage", "able.prog.KernelFailure",
		"able.prog.Mutex", "able.prog.NativeOS", "able.prog.NativeProcess", "able.prog.ProcessIO", "able.prog.ProcessState",
		"able.prog.RawSync", "able.prog.ScopedCalls", "able.prog.ScopedGlobals", "able.prog.Specializations", "able.prog.StringStorage", "able.prog.Terminal",
		"able.prog.UnicodeFold", "able.prog.UnicodeFoldData", "able.prog.WideDivision", "able.prog.WideInteger");
	private static boolean runtimeClass(String name) {
		int nested = name.indexOf('$');
		return runtime.contains(nested < 0 ? name : name.substring(0, nested));
	}

	private static final java.util.concurrent.atomic.AtomicLong loaderIDs = new java.util.concurrent.atomic.AtomicLong();

	static final class ChildFirst extends ClassLoader implements DynLocals.Context {
		private final URL source;
		private final ProtectionDomain domain;
		private WeakReference<ZipFile> archive = new WeakReference<>(null);
		private final Set<String> shared;
		private final Map<String, Class<?>> sharedArrays;
		private final NominalClasses nominals;
		private final String pkg;
		private final DynPackage home;
        private final List<Class<?>> declarationOwners;
        private volatile boolean published, ended;
		private final Class<?> base; // the program whose function this one specializes
		private final Class<?> generated; // the program whose generated classes this one uses
		private final Set<String> generatedNames;
		private final List<Class<?>> libraries; // that the jar was compiled against
		private final Class<?> evaluated; // the program of the package, for an evaluation
		private final List<NominalClasses> globalNominals = new ArrayList<>(), linkedNominals = new ArrayList<>();
		private final Map<String, Class<?>> globalClasses = new HashMap<>();

		ChildFirst(URL url, ClassLoader parent, String pkg, DynPackage home, List<Class<?>> owners, List<Class<?>> libraries, Class<?> generated, Class<?> base, Class<?> evaluated) throws IOException {
			super("able-dynamic-" + loaderIDs.incrementAndGet(), parent);
			source = url;
			domain = new ProtectionDomain(new CodeSource(url, (java.security.cert.Certificate[]) null), null, this, null);
			var runtime = RuntimeABI.shared(url);
			shared = runtime.classes();
			sharedArrays = runtime.arrays();
			nominals = new NominalClasses(url, Dyn.class, parent, shared, sharedArrays);
			this.pkg = pkg;
			this.home = home;
			this.generated = generated;
			this.generatedNames = generated == null ? Set.of() : generatedNames(generated);
			this.base = base;
			this.evaluated = evaluated;
			// The class of a value from an earlier version matters only when
			// this program has it too. Otherwise it would keep that version,
			// and by it all versions before.
			declarationOwners = owners.stream().filter(nominals::uses).toList();
			for (Class<?> owner : declarationOwners) globalNominals.add(nominals.against(owner, false));
			this.libraries = libraries;
			for (Class<?> library : libraries) linkedNominals.add(nominals.against(library, true));
		}
		public String ablePackage() { return pkg; }
		NominalClasses nominals() { return nominals; }

		// Most classes load at the start. An archive that stays open would keep
		// its directory in memory; this one closes when it is collected.
		private synchronized ZipFile archive() throws IOException {
			ZipFile open = archive.get();
			if (open == null) archive = new WeakReference<>(open = new ZipFile(Path.of(java.net.URI.create(source.toExternalForm())).toFile()));
			return open;
		}
		@Override
		protected Class<?> findClass(String name) throws ClassNotFoundException {
			byte[] image;
			try {
				ZipFile open = archive();
				var entry = open.getEntry(name.replace('.', '/') + ".class");
				if (entry == null) throw new ClassNotFoundException(name);
				try (var input = open.getInputStream(entry)) { image = input.readAllBytes(); }
				java.lang.ref.Reference.reachabilityFence(open);
			} catch (IOException failure) { throw new ClassNotFoundException(name, failure); }
			return defineClass(name, image, 0, image.length, domain);
		}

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
		public DynPackage home() { return home; }
		public void end() { ended = true; }
		public boolean ended() {
			if (ended || base != null && base.getClassLoader() instanceof DynLocals.Context program && program.ended()) return true;
			if (base == null) return false;
			for (Class<?> owner : declarationOwners)
				if (owner != base && owner.getClassLoader() instanceof ChildFirst other && other != this && other.ended) return true;
			return false;
		}
		/** Whether all programs of the process have one class of this name. */
		boolean common(String name) { return shared.contains(name) || runtimeClass(name) || sharedArrays.containsKey(name); }

		/** A class that the jar leaves out: the program has it, or the code loaded first with a library package that the program lacks. */
		private Class<?> libraryClass(String name, boolean resolve) throws ClassNotFoundException {
			ClassNotFoundException missing;
			try { return super.loadClass(name, resolve); }
			catch (ClassNotFoundException failure) { missing = failure; }
			for (Class<?> library : libraries) {
				if (!(library.getClassLoader() instanceof ChildFirst loader)) continue;
				Class<?> known = loader.own(name);
				if (known != null) return known;
			}
			if (evaluated != null && evaluated.getClassLoader() instanceof ChildFirst loader) return loader.loadClass(name, resolve);
			throw missing;
		}
		/** A class of this jar itself, or null. */
		private Class<?> own(String name) throws ClassNotFoundException {
			try { if (archive().getEntry(name.replace('.', '/') + ".class") == null) return null; }
			catch (IOException failure) { throw new ClassNotFoundException(name, failure); }
			return loadClass(name, false);
		}

		@Override
		protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
			Class<?> array = sharedArrays.get(name);
			if (array != null) return array;
			if (shared.contains(name) || runtimeClass(name)) return super.loadClass(name, resolve);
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
							return libraryClass(name, resolve);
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
