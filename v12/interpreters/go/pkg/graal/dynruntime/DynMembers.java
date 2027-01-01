package able.prog;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/** The methods that a loaded package gives to values of its types. */
final class DynMembers {
	private DynMembers() {}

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
		DynSpace space = DynSpace.of(type, pkg);
		try { if (space == DynSpace.live) DynSource.load(type, pkg); }
		catch (IllegalStateException unavailable) {
			unreadable.put(pkg, String.valueOf(unavailable.getMessage()));
			return null;
		}
		unreadable.remove(pkg);
		Dyn.Symbol symbol = space.symbols.get(pkg + "." + name);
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

	/**
	 * A method that the implementations of the value's own package give it, for
	 * an interface of one of the packages in contracts (spec 13.5).
	 */
	static FieldValue implementationMethod(Object value, String name, String contracts) {
		Class<?> type = value.getClass();
		String pkg = NominalClasses.packageOf(type), exported = Dyn.IMPLEMENTATION + name;
		if (pkg == null) return null;
		declaredMethod(value, exported); // loads the package and keeps the reference
		Dyn.Symbol symbol = DynSpace.of(type, pkg).symbols.get(pkg + "." + exported);
		return symbol != null && symbol.offered(contracts, NominalClasses.localName(type)) ? declaredMethod(value, exported) : null;
	}
	private static final ClassValue<ConcurrentHashMap<String, FieldValue>> declaredMethods = new ClassValue<>() {
		protected ConcurrentHashMap<String, FieldValue> computeValue(Class<?> type) { return new ConcurrentHashMap<>(); }
	};

	/** The function of a union's package that calls a method with a value of the union, or null. */
	static FieldValue unionMethod(DynSpace space, String union, String name, String contracts) {
		int dot = union.lastIndexOf('.');
		Dyn.Symbol own = space.symbols.get(union.substring(0, dot + 1) + name), impl = space.symbols.get(union.substring(0, dot + 1) + Dyn.IMPLEMENTATION + name);
		boolean known = own != null && own.isMethod() || impl != null && impl.offered(contracts, "*" + union.substring(dot + 1));
		return known ? unionMember(space, union, Dyn.RECEIVER + name) : null;
	}

	/** The function of a union's package that converts a value of the union to an interface, or null. */
	static FieldValue unionView(DynSpace space, String union, String iface) {
		var owner = space.owners.get(DynSpace.packageOf(union));
		if (owner == null) return null;
		try { space.symbol(union + Dyn.VIEW + iface).variableCaller(1, owner.program()); }
		catch (IllegalStateException absent) { return null; }
		return unionMember(space, union, Dyn.VIEW + iface);
	}

	private static FieldValue unionMember(DynSpace space, String union, String member) {
		var owner = space.owners.get(DynSpace.packageOf(union));
		return owner == null ? null : space.symbol(union + member).reference(owner.program());
	}
}
