package able.prog;

import java.nio.file.AccessDeniedException;
import java.nio.file.FileAlreadyExistsException;
import java.nio.file.Files;
import java.nio.file.InvalidPathException;
import java.nio.file.NoSuchFileException;
import java.nio.file.NotDirectoryException;
import java.nio.file.Path;
import java.util.concurrent.ConcurrentHashMap;

/** Process capabilities shared by static and runtime-loaded Able code. */
public final class ProcessState {
    private static volatile String[] args = new String[0];
    private static volatile Path directory = Path.of("").toAbsolutePath().normalize();
    private static volatile ResolvedPath lastPath;
    private record ResolvedPath(String text, Path base, Path result) {}
    private static final ConcurrentHashMap<String, String> environment = new ConcurrentHashMap<>();
    private ProcessState() {}

    public static void installArguments(String[] value) { args = value.clone(); }
    public static String[] arguments() { return args.clone(); }
    public static void exit(int code) {
        if (code < 0) throw new KernelFailure("RuntimeError", "exit code must be non-negative");
        Console.flush();
        System.exit(code);
    }
    // The JVM cannot change its own environment: Able's changes live in an
    // overlay, where this identity sentinel marks an unset variable.
    private static final String UNSET = new String("");
    public static String environment(String name) {
        String value = environment.get(name);
        if (value == UNSET) return null;
        return value == null ? System.getenv(name) : value;
    }
    public static String[] unsetEnvironment(String name) {
        if (name.isEmpty() || name.indexOf('=') >= 0 || name.indexOf(0) >= 0)
            return failure("InvalidInput", "invalid environment variable", name);
        synchronized (environment) { environment.put(name, UNSET); }
        return success("");
    }
    /** NAME=value pairs of the current environment, sorted by name. */
    public static String[] environmentPairs() {
        return environmentValues().entrySet().stream().sorted(java.util.Map.Entry.comparingByKey())
            .map(entry -> entry.getKey() + "=" + entry.getValue()).toArray(String[]::new);
    }
    public static String[] setEnvironment(String name, String value) {
        if (name.isEmpty() || name.indexOf('=') >= 0 || name.indexOf(0) >= 0 || value.indexOf(0) >= 0)
            return failure("InvalidInput", "invalid environment variable", name);
        synchronized (environment) { environment.put(name, value); }
        return success("");
    }
    public static Path directory() { return directory; }
    public static Path resolve(String text) {
        Path base = directory;
        ResolvedPath cached = lastPath;
        if (cached != null && cached.base == base && cached.text.equals(text)) return cached.result;
        Path path = Path.of(text);
        Path result = path.isAbsolute() ? path : base.resolve(path);
        // Cache only lexical conversion, never metadata or resolved symlinks.
        // One immutable entry bounds retention and publishes its key/value
        // together when unrelated virtual threads access different paths.
        lastPath = new ResolvedPath(text, base, result);
        return result;
    }
    public static String[] currentDirectory() {
        try { return success(directory.toRealPath().toString()); }
        catch (Exception error) { return failure(error, null); }
    }
    public static String[] changeDirectory(String text) {
        try {
            if (text.isEmpty()) throw new NoSuchFileException(text);
            Path next = resolve(text).toRealPath();
            if (!Files.isDirectory(next)) throw new NotDirectoryException(text);
            if (!Files.isExecutable(next)) throw new AccessDeniedException(text);
            directory = next;
            return success("");
        } catch (Exception failure) { return failure(failure, text); }
    }
    public static String homeDirectory() {
        String value = environment("HOME");
        return value == null || value.isEmpty() ? null : value;
    }
    public static java.util.Map<String,String> environmentValues() {
        synchronized (environment) {
            var values = new java.util.HashMap<String,String>(System.getenv()); values.putAll(environment);
            values.values().removeIf(value -> value == UNSET);
            return values;
        }
    }
    public static ProcessBuilder configure(ProcessBuilder builder) {
        builder.environment().putAll(environmentValues());
        return builder.directory(directory.toFile());
    }
    public static String temporaryDirectory() {
        String value = environment("TMPDIR");
        return value == null || value.isEmpty() ? System.getProperty("java.io.tmpdir") : value;
    }
    // Explicit core-only envelope: status kind, message, path, successful value.
    public static String[] success(String value) { return new String[]{"", "", "", value}; }
    public static String[] failure(String kind, String message, String path) {
        return new String[]{kind, message == null ? kind : message, path == null ? "" : path, ""};
    }
    public static String[] failure(Exception error, String path) {
        String kind = "Other";
        if (error instanceof NativeOS.Failure failure) return failure(failure.kind, uncapitalized(failure.getMessage()), path);
        if (error instanceof NoSuchFileException) kind = "NotFound";
        else if (error instanceof AccessDeniedException || error instanceof SecurityException) kind = "PermissionDenied";
        else if (error instanceof FileAlreadyExistsException) kind = "AlreadyExists";
        else if (error instanceof java.nio.file.DirectoryNotEmptyException) kind = "DirectoryNotEmpty";
        else if (error instanceof NotDirectoryException) kind = "NotADirectory";
        else if (error.getMessage() != null && error.getMessage().toLowerCase(java.util.Locale.ROOT).contains("is a directory")) kind = "IsADirectory";
        else if (error.getMessage() != null && error.getMessage().toLowerCase(java.util.Locale.ROOT).contains("not a directory")) kind = "NotADirectory";
        else if (error instanceof InvalidPathException || error instanceof IllegalArgumentException) kind = "InvalidInput";
        else if (error instanceof java.nio.channels.ClosedChannelException) kind = "Closed";
        else if (error instanceof java.net.SocketTimeoutException) kind = "TimedOut";
        else if (error instanceof java.io.EOFException) kind = "EOF";
        else if (error instanceof UnsupportedOperationException) kind = "Unsupported";
        else if (error.getMessage() != null && error.getMessage().toLowerCase(java.util.Locale.ROOT).contains("broken pipe")) kind = "BrokenPipe";
        return failure(kind, describe(error, kind), path);
    }
    // The C library writes "No such file or directory"; ours start small, since
    // a path or a name comes before them.
    private static String uncapitalized(String message) {
        if (message == null || message.length() < 2 || !Character.isUpperCase(message.charAt(0)) || !Character.isLowerCase(message.charAt(1))) return message;
        return Character.toLowerCase(message.charAt(0)) + message.substring(1);
    }
    // Java's filesystem exceptions carry only the path; say what failed, as
    // the Go runtimes do ("<path>: no such file or directory").
    private static String describe(Exception error, String kind) {
        if (!(error instanceof java.nio.file.FileSystemException fs)) return error.getMessage();
        String reason = fs.getReason();
        if (reason == null) reason = switch (kind) {
            case "NotFound" -> "no such file or directory";
            case "PermissionDenied" -> "permission denied";
            case "AlreadyExists" -> "file exists";
            case "DirectoryNotEmpty" -> "directory not empty";
            case "NotADirectory" -> "not a directory";
            case "IsADirectory" -> "is a directory";
            default -> error.getClass().getSimpleName();
        };
        String file = fs.getFile();
        return file == null || file.isEmpty() ? reason : file + ": " + reason;
    }
    public static String encodeFailure(Exception error) {
        String[] value = failure(error, null);
        return value[0] + "\n" + value[1];
    }
    public static String[] decodeFailure(String text) {
        int split = text.indexOf('\n');
        return split < 0 ? failure("Other", text, null) : failure(text.substring(0, split), text.substring(split + 1), null);
    }
}
