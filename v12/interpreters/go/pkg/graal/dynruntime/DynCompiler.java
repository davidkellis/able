package able.prog;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Semaphore;

/** Cold compiler admission; waiting virtual tasks release their carriers. */
public final class DynCompiler {
    private DynCompiler() {}
    // Each may hold a gigabyte while it compiles.
    private static final Semaphore slots = new Semaphore(2, true);
    record Result(int exit, byte[] output) {}

    /** Explains a missing ABLEGRAAL, using the launcher's reason when it gave one. */
    static String missing() {
        String reason = ProcessState.environment("ABLEGRAAL_UNAVAILABLE");
        if (reason != null && !reason.isEmpty()) return reason;
        return "no Able compiler for dynamic compilation: ABLEGRAAL is not set";
    }

    static String message(byte[] output) {
        return new String(output, java.nio.charset.StandardCharsets.UTF_8).strip();
    }

    /**
     * Runs the compiler in a process that later requests use again, or with
     * ABLE_GRAAL_SERVE=off in one of its own.
     */
    static Result run(List<String> command) throws IOException, InterruptedException {
        try { slots.acquire(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        }
        try {
            var compiler = new ArrayList<>(command.subList(0, 1));
            if ("able".equals(ProcessState.environment("ABLEGRAAL_MODE"))) compiler.add("__jvm-compile");
            var arguments = new ArrayList<String>();
            Path carried = DynSource.carried();
            if (carried != null) arguments.addAll(List.of("-program-sources", carried.toString()));
            arguments.addAll(command.subList(1, command.size()));
            if (!"off".equals(ProcessState.environment("ABLE_GRAAL_SERVE"))) return CompilerServer.compile(compiler, arguments);
            compiler.addAll(arguments);
            return once(compiler);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        } finally { slots.release(); }
    }

    private static Result once(List<String> command) throws IOException, InterruptedException {
        Process process = ProcessState.configure(new ProcessBuilder(command)).redirectErrorStream(true).start();
        try {
            byte[] output = process.getInputStream().readAllBytes();
            return new Result(process.waitFor(), output);
        } finally { end(process); }
    }

    /**
     * Ends our own process and waits for its end: the next compiler must not
     * start while this one still owns memory. Keeps the caller's interruption.
     */
    static void end(Process process) {
        boolean interrupted = Thread.interrupted();
        if (process.isAlive()) {
            process.descendants().forEach(ProcessHandle::destroyForcibly);
            process.destroyForcibly();
            while (process.isAlive()) {
                try { process.waitFor(); }
                catch (InterruptedException failure) { interrupted = true; }
            }
        }
        if (interrupted) Thread.currentThread().interrupt();
    }

	// evaluated is the program of the package that source is evaluated in, or null.
	static Path compile(String pkg, String source, Class<?> caller, DynDeclarations.Snapshot snapshot, boolean evaluate, Class<?> evaluated, String request, String genericArguments, DynDeclarationImports.Input typeImports) throws IOException, InterruptedException {
		String compiler = ProcessState.environment("ABLEGRAAL");
		if (compiler == null || compiler.isEmpty()) {
			throw new IllegalStateException(missing());
		}
		Path dir = DynArtifacts.directory("source-");
		boolean retained = false;
		try {
			Path src = dir.resolve("dyn.able");
			Path jar = dir.resolve("dyn.jar");
			Path diagnostic = dir.resolve("parse-error.txt");
			Files.writeString(src, source, StandardCharsets.UTF_8);
			List<String> args = new ArrayList<>(List.of(compiler, "-dynamic-source", "-dynamic-diagnostic", diagnostic.toString(), "-o", jar.toString()));
			if (pkg != null) args.addAll(List.of("-dynamic-name", pkg));
			typeImports.arguments(args, dir);
			if (evaluate) args.add("-dynamic-eval");
			if (evaluated != null) args.addAll(List.of("-evaluated-program", LinkedLibraries.location(evaluated)));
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
			Result compiled = LinkedLibraries.compile(args, caller, jar);
			byte[] output = compiled.output();
			int code = compiled.exit();
			if (code != 0) {
				DynParseFailure failure = DynParseFailure.read(diagnostic, source.getBytes(StandardCharsets.UTF_8).length);
				if (failure != null) throw failure;
				throw new IllegalStateException(message(output));
			}
			retained = true;
			return jar;
		} finally { if (!retained && request != null) DynArtifacts.remove(dir); }
	}
}
