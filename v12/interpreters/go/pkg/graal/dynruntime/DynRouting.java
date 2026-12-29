package able.prog;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;

/** Parser-owned routing precedes locking and loading a namespace snapshot. */
public final class DynRouting {
    private DynRouting() {}

    public static String resolve(String base, String source) throws IOException, InterruptedException {
        // Only a package declaration names another package.
        return source.contains("package") ? parse(base, source) : base;
    }

    /** Parses the source alone, reporting its errors. */
    static String parse(String base, String source) throws IOException, InterruptedException {
        String compiler = ProcessState.environment("ABLEGRAAL");
        if (compiler == null || compiler.isEmpty()) throw new IllegalStateException(DynCompiler.missing());
        Path directory = DynArtifacts.directory("route-");
        Path input = directory.resolve("source.able");
        Path output = directory.resolve("namespace.txt");
        Path diagnostic = directory.resolve("parse-error.txt");
        try {
            Files.writeString(input, source, StandardCharsets.UTF_8);
            List<String> command = new ArrayList<>(List.of(compiler, "-dynamic-route", base,
                "-dynamic-diagnostic", diagnostic.toString(), "-o", output.toString(), input.toString()));
            DynCompiler.Result compiled = DynCompiler.run(command);
            byte[] log = compiled.output();
            if (compiled.exit() != 0) {
                DynParseFailure failure = DynParseFailure.read(diagnostic, source.getBytes(StandardCharsets.UTF_8).length);
                if (failure != null) throw failure;
                throw new IllegalStateException("dynamic routing failed: " + new String(log, StandardCharsets.UTF_8));
            }
            String[] lines = Files.readString(output, StandardCharsets.UTF_8).split("\n", -1);
            if (lines.length != 3 || !lines[0].equals("ABLE-JVM-DYNAMIC-NAMESPACE-1") || lines[1].isEmpty() || !lines[2].isEmpty())
                throw new IOException("invalid dynamic namespace metadata");
            return lines[1];
        } finally {
            Files.deleteIfExists(input); Files.deleteIfExists(output); Files.deleteIfExists(diagnostic);
            Files.deleteIfExists(directory);
        }
    }
}
