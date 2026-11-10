import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.management.ManagementFactory;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;

public final class AwaitBench {
	public static void main(String[] args) throws Throwable {
		Class<?> program = Class.forName("able.prog.Program");
		String executor = "platform";
		try (var metadata = program.getResourceAsStream("/META-INF/able-entry-executor")) {
			if (metadata != null) executor = new String(metadata.readAllBytes(),StandardCharsets.UTF_8).trim();
		}
		if (!executor.equals("virtual")) { benchmark(args,program,executor); return; }
		MethodHandle spawn = MethodHandles.publicLookup().findStatic(Class.forName("able.prog.Futures"),
                "start", MethodType.methodType(FutureTask.class, java.util.concurrent.Callable.class));
        @SuppressWarnings("unchecked")
        FutureTask<Void> suite = (FutureTask<Void>) spawn.invokeExact((java.util.concurrent.Callable<Void>) ()->{
			try { benchmark(args,program,"virtual"); return null; }
			catch (Throwable error) { throw new BenchFailure(error); }
		});
		// Futures.start installs the same async context as an Able spawn.
		try { suite.get(); }
		catch (ExecutionException error) { throw error.getCause().getCause(); }
	}
	private static final class BenchFailure extends RuntimeException {
		BenchFailure(Throwable cause) {super(cause);}
	}
	private static void benchmark(String[] args,Class<?> program,String executor) throws Throwable {
		long count = Long.parseLong(args[0]);
		long expected = Long.parseLong(args[1]);
		int warmups = Integer.parseInt(args[2]);
		int samples = Integer.parseInt(args[3]);
		MethodHandles.Lookup lookup = MethodHandles.publicLookup();
		try { lookup.findStatic(program,"$initialize",MethodType.methodType(void.class)).invokeExact(); }
		catch (NoSuchMethodException unavailableInOlderCompiler) {}
		MethodHandle install = lookup.unreflect(program.getMethod("install"))
			.asType(MethodType.methodType(Object.class));
		MethodHandle run = lookup.findStatic(program, "run", MethodType.methodType(long.class, long.class));
		long start = System.nanoTime();
		Object installed = (Object) install.invokeExact();
		if (!installed.getClass().getField("ok").getBoolean(installed)) {
			throw new AssertionError("dynamic installation failed");
		}
		System.out.println("{\"phase\":\"install\",\"ns\":" + (System.nanoTime() - start) + ",\"executor\":\""+executor+"\"}");
		com.sun.management.ThreadMXBean memory =
			(com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean();
		memory.setThreadAllocatedMemoryEnabled(true);
		for (int i = -warmups; i < samples; i++) {
			long before = memory.getThreadAllocatedBytes(Thread.currentThread().threadId());
			start = System.nanoTime();
			long result = (long) run.invokeExact(count);
			long elapsed = System.nanoTime() - start;
			long after = memory.getThreadAllocatedBytes(Thread.currentThread().threadId());
			long allocated = before < 0 || after < 0 ? -1 : after-before;
			if (result != expected) {
				throw new AssertionError("checksum " + result + ", expected " + expected);
			}
			System.out.println("{\"phase\":\"" + (i < 0 ? "warmup" : "sample")
				+ "\",\"ns\":" + elapsed + ",\"allocated_bytes\":" + allocated
				+ ",\"checksum\":" + result + "}");
		}
	}
}
