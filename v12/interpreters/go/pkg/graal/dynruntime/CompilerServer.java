package able.prog;

import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.nio.charset.Charset;
import java.util.ArrayDeque;
import java.util.Arrays;
import java.util.List;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;

/**
 * A compiler process that serves this JVM's requests one after another; the
 * protocol is described at ServeFlag in compile_server.go. It ends when its
 * standard input closes, which the system does however the JVM ends.
 */
final class CompilerServer {
    private static final byte[] answerMark = {0, 'A', 'B', 'L'};
    private static final int notStarted = -1;
    private static final Charset encoding = Charset.forName(System.getProperty("sun.jnu.encoding", "UTF-8"));
    private static final ArrayDeque<CompilerServer> idle = new ArrayDeque<>();

    private final List<String> compiler;
    private final Process process;
    private volatile boolean answered;
    private volatile boolean vanished; // ended without an answer or a word

    private CompilerServer(List<String> compiler) throws IOException {
        this.compiler = compiler;
        var command = new java.util.ArrayList<>(compiler);
        command.add("-serve");
        process = ProcessState.configure(new ProcessBuilder(command)).redirectErrorStream(true).start();
    }

    /**
     * Compiles in an idle server or a new one. The caller bounds how many run.
     * A server that did not answer, or whose caller was interrupted, is ended.
     */
    static DynCompiler.Result compile(List<String> compiler, List<String> arguments) throws IOException, InterruptedException {
        byte[] request = encode(arguments);
        CompilerServer waiting = idle(compiler);
        if (waiting != null) {
            DynCompiler.Result result = waiting.serve(request);
            // It can have been killed before the request, too late for idle()
            // to see. What a request writes, a second one writes again.
            if (!waiting.vanished) return result;
        }
        return new CompilerServer(List.copyOf(compiler)).serve(request);
    }

    private DynCompiler.Result serve(byte[] request) throws IOException, InterruptedException {
        try { return request(request); }
        finally {
            if (answered) synchronized (idle) { idle.push(this); }
            else DynCompiler.end(process);
        }
    }

    private static CompilerServer idle(List<String> compiler) {
        synchronized (idle) {
            // A program can name another compiler, and anything can kill one.
            for (var each = idle.iterator(); each.hasNext();) {
                CompilerServer server = each.next();
                if (server.process.isAlive() && !server.compiler.equals(compiler)) continue;
                each.remove();
                if (server.process.isAlive()) return server;
            }
            return null;
        }
    }

    private DynCompiler.Result request(byte[] request) throws IOException, InterruptedException {
        answered = false;
        // Reading a pipe cannot be interrupted; waiting for the thread that reads can.
        var exchange = new FutureTask<DynCompiler.Result>(() -> exchange(request));
        Thread.ofPlatform().daemon(true).inheritInheritableThreadLocals(false).name("able-compiler").start(exchange);
        try { return exchange.get(); }
        catch (ExecutionException failure) {
            if (failure.getCause() instanceof IOException cause) throw cause;
            throw new IOException(failure.getCause());
        }
    }

    private DynCompiler.Result exchange(byte[] request) throws IOException, InterruptedException {
        try {
            var output = new DataOutputStream(process.getOutputStream());
            output.writeInt(request.length);
            output.write(request);
            output.flush();
        } catch (IOException ended) { } // its last words are in the answer
        var input = new DataInputStream(process.getInputStream());
        byte[] mark = input.readNBytes(answerMark.length);
        if (!Arrays.equals(mark, answerMark)) return died(mark, input);
        byte[] output;
        int status;
        try {
            status = input.readInt();
            int length = input.readInt();
            output = input.readNBytes(length);
            if (output.length != length) return died(output, input);
        } catch (java.io.EOFException ended) { return died(new byte[0], input); }
        answered = true;
        if (status == notStarted) throw new IOException(DynCompiler.message(output));
        return new DynCompiler.Result(status, output);
    }

    /** The result a one-shot compiler with this end would have had. */
    private DynCompiler.Result died(byte[] start, DataInputStream rest) throws IOException, InterruptedException {
        try { process.getOutputStream().close(); } catch (IOException ended) { }
        byte[] output = start;
        try {
            byte[] more = rest.readAllBytes();
            output = Arrays.copyOf(start, start.length + more.length);
            System.arraycopy(more, 0, output, start.length, more.length);
        } catch (IOException ended) { }
        int status = process.waitFor();
        vanished = output.length == 0;
        return new DynCompiler.Result(status == 0 ? 1 : status, output);
    }

    private static byte[] encode(List<String> arguments) throws IOException {
        var body = new ByteArrayOutputStream();
        var output = new DataOutputStream(body);
        text(output, ProcessState.directory().toString());
        output.writeInt(arguments.size());
        for (String argument : arguments) text(output, argument);
        for (String pair : ProcessState.environmentPairs()) text(output, pair);
        return body.toByteArray();
    }
    private static void text(DataOutputStream output, String text) throws IOException {
        byte[] bytes = text.getBytes(encoding);
        output.writeInt(bytes.length);
        output.write(bytes);
    }
}
