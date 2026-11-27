import able.prog.Dyn;
import able.prog.DynPackage;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.atomic.AtomicReference;

public final class DynamicLinkCheck {
	private static final DynPackage pkg = Dyn.defPackage("link.check");
	private static final MethodHandle binary = compiledCaller();

	private static MethodHandle compiledCaller() {
		try {
			return MethodHandles.publicLookup().findStatic(Class.forName("able.prog.Program"),
				"through", MethodType.methodType(long.class, long.class, long.class));
		} catch (ReflectiveOperationException exc) {
			throw new ExceptionInInitializerError(exc);
		}
	}

	private static MethodHandle link(Class<?> result, Class<?>... args) {
		return Dyn.bootstrap(MethodHandles.lookup(), "call", MethodType.methodType(result, args),
			pkg.name, "combine").dynamicInvoker();
	}

	private static long call() throws Throwable {
		return (long) binary.invokeExact(1000L, 2000L);
	}

	private static void expect(long want) throws Throwable {
		long got = call();
		if (got != want) {
			throw new AssertionError("got " + got + ", want " + want);
		}
	}

	private static void expectFailure(String message) throws Throwable {
		try {
			long ignored = call();
			throw new AssertionError("expected failure, got " + ignored);
		} catch (RuntimeException exc) {
			if (!exc.getClass().getName().equals("able.prog.Raised")) throw exc;
			Object error = exc.getClass().getField("value").get(exc);
			String detail = (String) error.getClass().getField("message").get(error);
			// An unfitting argument is a MatchError naming the parameter (spec 5.1).
			boolean argument = error.getClass().getName().equals("able.prog.MatchError") && detail.startsWith("Parameter type mismatch");
			if (!detail.contains(message) && !argument) {
				throw exc;
			}
		}
	}

	public static void main(String[] args) throws Throwable {
		expectFailure("is not defined");
		Dyn.define(pkg, "fn combine(a: i64, b: i64) -> i64 { a + b }");
		for (int i = 0; i < 20000; i++) {
			expect(3000);
		}
		Dyn.define(pkg, "fn combine(a: i64, b: i64) -> i64 { a - b }");
		expect(-1000);

		// These share the JVM (long,long)long carrier but have different Able types.
		Dyn.define(pkg, "fn combine(a: i8, b: i8) -> i8 { a }");
		expectFailure("unsupported Able shape (i8,i8)->i8");
		Dyn.define(pkg, "fn combine(a: u64, b: u64) -> u64 { a }");
		expectFailure("unsupported Able shape (u64,u64)->u64");
		Dyn.define(pkg, "fn combine(a: i64, b: i64) -> i64 { a + b }");
		expect(3000);

		Dyn.define(pkg, "fn combine(a: i64) -> i64 { a + 1 }");
		expectFailure("expects 1 arguments");
		MethodHandle unary = link(long.class, long.class);
		if ((long) unary.invokeExact(500L) != 501) {
			throw new AssertionError("new arity did not link");
		}
		Dyn.define(pkg, "fn combine(a: i64, b: i64) -> String { \"new shape\" }");
		expectFailure("incompatible shape");
		MethodHandle text = link(String.class, long.class, long.class);
		if (!((String) text.invokeExact(1000L, 2000L)).equals("new shape")) {
			throw new AssertionError("new return type did not link");
		}
		Dyn.define(pkg, "fn combine(a: String, b: String) -> i64 { 7 }");
		expectFailure("incompatible shape");
		MethodHandle words = link(long.class, String.class, String.class);
		if ((long) words.invokeExact("a", "b") != 7) {
			throw new AssertionError("new argument shape did not link");
		}

		// A failed compilation cannot replace the last published definition.
		try {
			Dyn.define(pkg, "fn combine(");
			throw new AssertionError("bad source compiled");
		} catch (IllegalStateException expected) {
			if ((long) words.invokeExact("a", "b") != 7) {
				throw new AssertionError("failed compilation changed a symbol");
			}
		}

		Dyn.define(pkg, "fn combine(a: i64, b: i64) -> i64 { a + b }");
		expect(3000);
		CyclicBarrier barrier = new CyclicBarrier(2);
		AtomicReference<Throwable> failure = new AtomicReference<>();
		Thread reader = Thread.startVirtualThread(() -> {
			try {
				for (int generation = 0; generation < 3; generation++) {
					barrier.await();
					for (int i = 0; i < 20000; i++) {
						expect(generation == 1 ? -1000 : 3000);
					}
					barrier.await();
				}
			} catch (Throwable exc) {
				failure.set(exc);
				barrier.reset();
			}
		});
		for (int generation = 0; generation < 3; generation++) {
			if (generation != 0) {
				Dyn.define(pkg, generation == 1
					? "fn combine(a: i64, b: i64) -> i64 { a - b }"
					: "fn combine(a: i64, b: i64) -> i64 { a + b }");
			}
			barrier.await();
			barrier.await();
		}
		reader.join();
		if (failure.get() != null) {
			throw new AssertionError("publication across threads", failure.get());
		}
		System.out.println("dynamic link checks passed");
	}
}
