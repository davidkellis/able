import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.management.ManagementFactory;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;

public final class TimestampedBench {
    private static volatile long harnessWarm;
    private static volatile int carrierGuards;
    private static void holdCarrier(long duration) {
        long start=System.nanoTime();
        while(System.nanoTime()-start<duration) Thread.onSpinWait();
        carrierGuards++;
    }
    private static void warmCarrierGuard() {
        for(int count=0;count<1024;count++) holdCarrier(50_000L);
        if(carrierGuards!=1024) throw new AssertionError("carrier guard warmup");
    }
    private static void warmLibrary() {
        for (long value=0;value<1024;value++) harnessWarm=Math.max(harnessWarm,value);
        if (harnessWarm!=1023) throw new AssertionError("library warmup");
    }

	public static void main(String[] args) throws Throwable {
		Class<?> program = Class.forName("able.prog.Program");
		String executor = "platform";
		try (var metadata = program.getResourceAsStream("/META-INF/able-entry-executor")) {
			if (metadata != null) executor = new String(metadata.readAllBytes(),StandardCharsets.UTF_8).trim();
		}
		if (!executor.equals("virtual")) { benchmark(args,program,executor); return; }
		FutureTask<Void> suite = new FutureTask<>(()->{
			try { benchmark(args,program,"virtual"); return null; }
			catch (Throwable error) { throw new BenchFailure(error); }
		});
		Thread.startVirtualThread(suite);
		try { suite.get(); }
		catch (ExecutionException error) { throw error.getCause().getCause(); }
	}
	private static final class BenchFailure extends RuntimeException {
		BenchFailure(Throwable cause) {super(cause);}
	}
	private static void benchmark(String[] args,Class<?> program,String executor) throws Throwable {
		warmLibrary();
        warmCarrierGuard();
		long count = Long.parseLong(args[0]);
		long expected = Long.parseLong(args[1]);
		int warmups = Integer.parseInt(args[2]);
		int samples = Integer.parseInt(args[3]);
        if(samples<=0) throw new IllegalArgumentException("positive samples required");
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
		// Keep VM/harness teardown outside the millisecond JIT clock margin.
		Thread.sleep(20L);
		long clockEpochMs = System.currentTimeMillis();
		long clockNanoNs = System.nanoTime();
		System.out.println("{\"phase\":\"clock\",\"epoch_ms\":"+clockEpochMs+",\"nano_ns\":"+clockNanoNs+"}");
        // Exercise the same reporting path on both sides of the phase boundary.
        // An arithmetic index avoids a never-taken sample-label branch in OSR.
        String[] phases = {"warmup", "sample"};
		for (int i = -warmups; i < samples; i++) {
            if(i==-10000) {
                long settleStart=System.nanoTime();
                holdCarrier(200_000_000L);
                System.out.println("{\"phase\":\"settle\",\"ns\":"+(System.nanoTime()-settleStart)+"}");
            }
			long before = memory.getThreadAllocatedBytes(Thread.currentThread().threadId());
			start = System.nanoTime();
			long result = (long) run.invokeExact(count);
			long elapsed = System.nanoTime() - start;
			long after = memory.getThreadAllocatedBytes(Thread.currentThread().threadId());
			long allocated = before < 0 || after < 0 ? -1 : after-before;
			if (result != expected) {
				throw new AssertionError("checksum " + result + ", expected " + expected);
			}
			System.out.println("{\"phase\":\"" + phases[(i >>> 31) ^ 1]
				+ "\",\"ns\":" + elapsed + ",\"allocated_bytes\":" + allocated
				+ ",\"checksum\":" + result + ",\"start_ns\":" + start + "}");
            // Warm this branch before timing; separate loop-exit deoptimization.
            if((i+1)%samples==0) holdCarrier(20_000_000L);
		}
		holdCarrier(20_000_000L);
		Thread.sleep(20L);
	}
}
