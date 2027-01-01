package able.prog;

/** One package that was made at run time. A later one of the same name is another. */
public final class DynPackage {
	public final String name;
	/** Loaded from a file of the program's source. */
	final boolean source;
	/** Where its code finds its own names: DynSpace.live, until it is removed. */
	volatile DynSpace space = DynSpace.live;

	public DynPackage(String name) {
		this(name, false);
	}
	DynPackage(String name, boolean source) {
		this.name = name;
		this.source = source;
	}
	boolean removed() { return space != DynSpace.live; }
}
