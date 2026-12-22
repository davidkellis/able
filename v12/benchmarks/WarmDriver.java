/**
 * Runs a compiled Able program's main repeatedly in one JVM and reports each
 * run's wall time in nanoseconds on standard error, one per line. The program
 * is unchanged: this calls the same entry point the java launcher would.
 * usage: java -cp program.jar:DIR WarmDriver RUNS [program arguments]
 */
public final class WarmDriver {
    public static void main(String[] args) throws Throwable {
        int runs = Integer.parseInt(args[0]);
        String[] rest = java.util.Arrays.copyOfRange(args, 1, args.length);
        var entry = Class.forName("able.prog.Program").getMethod("main", String[].class);
        long[] times = new long[runs];
        for (int i = 0; i < runs; i++) {
            long start = System.nanoTime();
            entry.invoke(null, (Object) rest.clone());
            times[i] = System.nanoTime() - start;
        }
        var report = new StringBuilder("able-warm");
        for (long time : times) report.append(' ').append(time);
        System.err.println(report);
        System.err.flush();
        System.exit(0); // leave no program thread waiting
    }
}
