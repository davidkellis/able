/** WarmDriver, but marks each run's end on fd 9 for cycw. args: CLASS RUNS program-args */
public final class MarkDriver {
    public static void main(String[] args) throws Throwable {
        int runs = Integer.parseInt(args[1]);
        String[] rest = java.util.Arrays.copyOfRange(args, 2, args.length);
        var entry = Class.forName(args[0]).getMethod("main", String[].class);
        // Without cycw, descriptor 9 is any file that is open, a library of Java even.
        boolean counted = "9".equals(System.getenv("CYCW_MARKS")) && java.nio.file.Files.isSymbolicLink(java.nio.file.Path.of("/proc/self/fd/9"))
            && java.nio.file.Files.readSymbolicLink(java.nio.file.Path.of("/proc/self/fd/9")).getFileName().toString().startsWith("pipe:");
        try (var mark = counted ? new java.io.FileOutputStream("/proc/self/fd/9") : java.io.OutputStream.nullOutputStream()) {
            mark.write('x');
            for (int i = 0; i < runs; i++) { entry.invoke(null, (Object) rest.clone()); System.out.flush(); mark.write('x'); }
        }
        String maps = System.getProperty("maps"); // for sym.py: where the libraries are
        if (maps != null) java.nio.file.Files.write(java.nio.file.Path.of(maps), java.nio.file.Files.readAllBytes(java.nio.file.Path.of("/proc/self/maps")));
        System.exit(0);
    }
}
