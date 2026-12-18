package able.prog;

import java.io.IOException;
import java.nio.channels.FileChannel;
import java.nio.file.FileAlreadyExistsException;
import java.nio.file.FileVisitResult;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.NoSuchFileException;
import java.nio.file.OpenOption;
import java.nio.file.Path;
import java.nio.file.SimpleFileVisitor;
import java.nio.file.StandardCopyOption;
import java.nio.file.StandardOpenOption;
import java.nio.file.attribute.BasicFileAttributes;
import java.nio.file.attribute.FileAttribute;
import java.nio.file.attribute.FileTime;
import java.nio.file.attribute.PosixFilePermission;
import java.nio.file.attribute.PosixFilePermissions;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.HashSet;

/**
 * Filesystem operations returning only strict core host values. Metadata and
 * directory listings never open a file, so they run on the caller as the
 * JDK's own do; anything that opens a path (a FIFO open waits for its peer) or
 * changes the filesystem runs on a BlockingIO worker for a virtual caller.
 */
public final class FileSystem {
    private FileSystem() {}
    private static final SecureRandom random = new SecureRandom();

    public static Path path(String text) throws IOException {
        if (text.isEmpty()) throw new NoSuchFileException(text);
        return ProcessState.resolve(text);
    }
    private static java.util.Set<PosixFilePermission> posix(int bits) {
        StringBuilder text = new StringBuilder();
        for (int index = 8; index >= 0; index--)
            text.append((bits & (1 << index)) == 0 ? '-' : "xwr".charAt(index % 3));
        return PosixFilePermissions.fromString(text.toString());
    }
    private static boolean posixSupported(Path path) {
        return path.getFileSystem().supportedFileAttributeViews().contains("posix");
    }
    private static FileAttribute<?>[] permissions(Path path, int bits) throws IOException {
        if (!posixSupported(path)) return new FileAttribute<?>[0];
        return new FileAttribute<?>[]{PosixFilePermissions.asFileAttribute(posix(bits))};
    }
    public static FileHandle open(String text, boolean read, boolean write, boolean append, boolean create, boolean truncate, int mode) throws IOException {
        Path file = path(text);
        return BlockingIO.call(() -> open(file, text, read, write, append, create, truncate, mode));
    }
    private static FileHandle open(Path file, String text, boolean read, boolean write, boolean append, boolean create, boolean truncate, int mode) throws IOException {
        boolean writable = write || append, readable = read && write || !writable;
        if (NativeOS.available()) {
            FileChannel channel = NativeOS.openFile0(NativeOS.text(file.toString()), readable, writable, append, create, truncate, mode);
            return new FileHandle(channel, text, readable, writable, false);
        }
        // The requested capability remains read-only even if creation/truncation
        // needs a short-lived writable channel on Java's filesystem provider.
        if (!writable && create) {
            try { Files.createFile(file, permissions(file, mode)); }
            catch (FileAlreadyExistsException exists) { /* Open the existing file. */ }
        }
        if (!writable && truncate) {
            try (var ignored = FileChannel.open(file, StandardOpenOption.WRITE, StandardOpenOption.TRUNCATE_EXISTING)) {}
        }
        HashSet<OpenOption> options = new HashSet<>();
        if (readable) options.add(StandardOpenOption.READ);
        if (writable) options.add(StandardOpenOption.WRITE);
        if (create && writable) options.add(StandardOpenOption.CREATE);
        if (truncate && writable) options.add(StandardOpenOption.TRUNCATE_EXISTING);
        if (append && !readable && !truncate) options.add(StandardOpenOption.APPEND);
        boolean positionedAppend = append && (readable || truncate);
        FileChannel channel = FileChannel.open(file, options, permissions(file, mode));
        try {
            if (positionedAppend && NativeOS.available()) {
                NativeOS.append0(NativeOS.descriptor(channel));
                positionedAppend = false;
            }
            return new FileHandle(channel, text, readable, writable, positionedAppend);
        } catch (IOException | RuntimeException | java.lang.Error failure) {
            channel.close(); throw failure;
        }
    }
    public static long[] stat(String text) throws IOException {
        Path target = path(text);
        if (NativeOS.available()) return NativeOS.stat0(NativeOS.text(target.toString()));
        BasicFileAttributes attrs = Files.readAttributes(target, BasicFileAttributes.class);
        return new long[]{attrs.size(), attrs.isDirectory() ? 1 : 0, attrs.isRegularFile() ? 1 : 0, attrs.lastModifiedTime().toMillis()};
    }
    /** size, directory, regular file, symlink, modified ms, modified ns, permission bits. */
    public static long[] metadata(String text, boolean follow) throws IOException {
        Path target = path(text);
        LinkOption[] options = follow ? new LinkOption[0] : new LinkOption[]{LinkOption.NOFOLLOW_LINKS};
        BasicFileAttributes attrs = Files.readAttributes(target, BasicFileAttributes.class, options);
        long bits = 0;
        if (posixSupported(target)) {
            for (PosixFilePermission permission : Files.getPosixFilePermissions(target, options))
                bits |= 1L << (8 - permission.ordinal());
        } else bits = Files.isWritable(target) ? 0644 : 0444;
        FileTime modified = attrs.lastModifiedTime();
        return new long[]{attrs.size(), attrs.isDirectory() ? 1 : 0, attrs.isRegularFile() ? 1 : 0,
            attrs.isSymbolicLink() ? 1 : 0, modified.toMillis(), modified.to(java.util.concurrent.TimeUnit.NANOSECONDS), bits};
    }
    public static void symlink(String target, String link) throws IOException {
        if (Thread.currentThread().isVirtual()) { BlockingIO.call(() -> { symlink(target, link); return null; }); return; }
        if (target.isEmpty()) throw new NoSuchFileException(target);
        Files.createSymbolicLink(path(link), Path.of(target));
    }
    public static String readLink(String text) throws IOException {
        Path target = path(text);
        if (!Files.isSymbolicLink(target)) {
            Files.readAttributes(target, BasicFileAttributes.class, LinkOption.NOFOLLOW_LINKS);
            throw new IllegalArgumentException(text + ": not a symbolic link");
        }
        return Files.readSymbolicLink(target).toString();
    }
    public static void setPermissions(String text, int bits) throws IOException {
        if (Thread.currentThread().isVirtual()) { BlockingIO.call(() -> { setPermissions(text, bits); return null; }); return; }
        Path target = path(text);
        if (!posixSupported(target)) throw new UnsupportedOperationException("POSIX permissions are unavailable");
        Files.setPosixFilePermissions(target, posix(bits));
    }
    /** Moves a file handle's position; whence 0 = start, 1 = current, 2 = end. */
    public static long seek(Object handle, long offset, int whence) throws IOException {
        if (!(handle instanceof java.nio.channels.SeekableByteChannel channel)) throw new IOException("handle is not a file");
        long base = whence == 0 ? 0 : whence == 1 ? channel.position() : channel.size();
        long target = base + offset;
        if (target < 0) throw new IllegalArgumentException("invalid argument");
        channel.position(target);
        return target;
    }
    public static long handleSize(Object handle) throws IOException {
        if (!(handle instanceof java.nio.channels.SeekableByteChannel channel)) throw new IOException("handle is not a file");
        return channel.size();
    }
    private static final java.nio.charset.Charset NAMES = nameCharset();
    private static java.nio.charset.Charset nameCharset() {
        try { return java.nio.charset.Charset.forName(System.getProperty("sun.jnu.encoding", "UTF-8")); }
        catch (RuntimeException unsupported) { return java.nio.charset.StandardCharsets.UTF_8; }
    }
    /** name, display path, then "1"/"0" for directory, regular file and symbolic link; sorted by name. */
    public static String[][] readDirectory(String text) throws IOException {
        Path directory = path(text);
        // The kinds come from readdir itself. Listing a directory never waits
        // on a FIFO, so it runs on the caller like the JDK's own listing.
        byte[] listing = NativeOS.available() ? NativeOS.listDirectory0(NativeOS.text(directory.toString())) : null;
        if (listing == null) return Thread.currentThread().isVirtual() ? BlockingIO.call(() -> listDirectory(text, directory)) : listDirectory(text, directory);
        ArrayList<String[]> entries = new ArrayList<>();
        String base = Path.of(text).normalize().toString();
        String prefix = base.isEmpty() ? "" : base.endsWith("/") ? base : base + "/";
        for (int start = 0; start < listing.length;) {
            int kind = listing[start], end = start + 1;
            while (listing[end] != 0) end++;
            String name = new String(listing, start + 1, end - start - 1, NAMES);
            entries.add(new String[]{name, prefix + name, (kind & 1) != 0 ? "1" : "0", (kind & 2) != 0 ? "1" : "0", (kind & 4) != 0 ? "1" : "0"});
            start = end + 1;
        }
        entries.sort((left, right) -> FileText.compareNames(left[0], right[0]));
        return entries.toArray(String[][]::new);
    }
    private static String[][] listDirectory(String text, Path resolved) throws IOException {
        ArrayList<String[]> entries = new ArrayList<>();
        try (var directory = Files.newDirectoryStream(resolved)) {
            for (Path entry : directory) {
                BasicFileAttributes attrs = Files.readAttributes(entry, BasicFileAttributes.class, LinkOption.NOFOLLOW_LINKS);
                String name = entry.getFileName().toString();
                String display = Path.of(text).resolve(name).normalize().toString();
                entries.add(new String[]{name, display, attrs.isDirectory() ? "1" : "0", attrs.isRegularFile() ? "1" : "0", attrs.isSymbolicLink() ? "1" : "0"});
            }
        }
        entries.sort((left, right) -> FileText.compareNames(left[0], right[0]));
        return entries.toArray(String[][]::new);
    }
    public static byte[] readBytes(String text) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> readBytes(text));
        return readAll(path(text));
    }
    public static String readText(String text) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> readText(text));
        return FileText.decode(readAll(path(text)));
    }
    /**
     * The whole file, read in 64 KiB steps. The JDK stages a heap read in a
     * temporary direct buffer as large as the request, so one read of a large
     * file copies through memory far beyond the caches (Files.readAllBytes
     * reads 256 MiB at about a third of this speed). A file may grow or shrink
     * while it is read, and /proc files report size 0: read until end of file.
     */
    static byte[] readAll(Path file) throws IOException {
        try (FileChannel channel = FileChannel.open(file)) {
            long size = channel.size();
            if (size > Integer.MAX_VALUE - 8) throw new OutOfMemoryError("Required array size too large");
            byte[] data = new byte[(int) size];
            int count = 0;
            for (;;) {
                if (count == data.length) {
                    // Full: grow only if a probe read finds more.
                    byte[] probe = new byte[8192];
                    int extra = channel.read(java.nio.ByteBuffer.wrap(probe));
                    if (extra < 0) return data;
                    if (data.length > Integer.MAX_VALUE - 8 - extra) throw new OutOfMemoryError("Required array size too large");
                    data = java.util.Arrays.copyOf(data, (int) Math.min(Integer.MAX_VALUE - 8, Math.max(8192L + data.length, 2L * data.length)));
                    System.arraycopy(probe, 0, data, count, extra);
                    count += extra;
                    continue;
                }
                int read = channel.read(java.nio.ByteBuffer.wrap(data, count, Math.min(READ_STEP, data.length - count)));
                if (read < 0) break;
                count += read;
            }
            return count == data.length ? data : java.util.Arrays.copyOf(data, count);
        }
    }
    private static final int READ_STEP = 64 * 1024;
    public static String[] readLines(String text) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> readLines(text));
        return FileText.readLines(path(text), Integer.MAX_VALUE);
    }
    public static String[] readPrefixLines(String text, int count) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> readPrefixLines(text, count));
        return FileText.readLines(path(text), count);
    }
    public static String readPrefix(String text, int count) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> readPrefix(text, count));
        return FileText.readPrefix(path(text), count);
    }

    private static void makeDirectories(Path directory) throws IOException {
        try { Files.createDirectories(directory, permissions(directory, 0755)); }
        catch (FileAlreadyExistsException exists) { throw new java.nio.file.NotDirectoryException(directory.toString()); }
    }

    public static String[] mkdir(String text, boolean recursive) {
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> mkdir(text, recursive));
            Path directory = path(text);
            if (recursive) makeDirectories(directory);
            else Files.createDirectory(directory, permissions(directory, 0755));
            return ProcessState.success("");
        } catch (Exception error) { return ProcessState.failure(error, text); }
    }
    private static final class Removal extends SimpleFileVisitor<Path> {
        IOException failure;
        private void remember(IOException error) {
            if (!(error instanceof NoSuchFileException) && failure == null) failure = error;
        }
        public FileVisitResult visitFile(Path file, BasicFileAttributes attrs) {
            try { Files.delete(file); } catch (IOException error) { remember(error); }
            return FileVisitResult.CONTINUE;
        }
        public FileVisitResult visitFileFailed(Path file, IOException error) {
            remember(error); return FileVisitResult.CONTINUE;
        }
        public FileVisitResult postVisitDirectory(Path directory, IOException error) {
            if (error != null) remember(error);
            try { Files.delete(directory); } catch (IOException failed) { remember(failed); }
            return FileVisitResult.CONTINUE;
        }
    }
    public static String[] remove(String text, boolean recursive) {
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> remove(text, recursive));
            // os.RemoveAll treats an empty or absent target as success.
            if (recursive && text.isEmpty()) return ProcessState.success("");
            if (recursive && (text.equals(".") || text.endsWith(java.io.File.separator + ".")))
                throw new IllegalArgumentException("invalid argument");
            Path target = path(text);
            if (recursive) {
                Removal removal = new Removal();
                Files.walkFileTree(target, removal);
                if (removal.failure != null) throw removal.failure;
            } else Files.delete(target);
            return ProcessState.success("");
        } catch (Exception error) { return ProcessState.failure(error, text); }
    }
    public static String[] rename(String source, String destination) {
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> rename(source, destination));
            Files.move(path(source), path(destination), StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
            return ProcessState.success("");
        } catch (Exception error) { return ProcessState.failure(error, source); }
    }
    public static String[] touch(String text) {
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> touch(text));
            Path target = path(text);
            FileTime now = FileTime.fromMillis(System.currentTimeMillis());
            try { Files.setLastModifiedTime(target, now); }
            catch (NoSuchFileException missing) {
                try (var ignored = FileChannel.open(target, java.util.Set.of(StandardOpenOption.CREATE, StandardOpenOption.WRITE), permissions(target, 0644))) {}
                Files.setLastModifiedTime(target, now);
            }
            return ProcessState.success("");
        } catch (Exception error) { return ProcessState.failure(error, text); }
    }
    private static void copyContents(FileChannel input, Path destination) throws IOException {
        try (var output = FileChannel.open(destination, java.util.Set.of(StandardOpenOption.CREATE, StandardOpenOption.WRITE, StandardOpenOption.TRUNCATE_EXISTING), permissions(destination, 0644))) {
            long position = 0, size = input.size();
            while (position < size || size == 0) {
                long count = input.transferTo(position, size == 0 ? Long.MAX_VALUE : size-position, output);
                if (count == 0) {
                    var buffer = java.nio.ByteBuffer.allocate(65536);
                    if (position != 0) input.position(position);
                    while (input.read(buffer) >= 0) {
                        buffer.flip();
                        while (buffer.hasRemaining()) output.write(buffer);
                        buffer.clear();
                    }
                    break;
                }
                position += count;
            }
            output.force(true);
        }
    }
    private static void copyContents(Path source, Path destination) throws IOException {
        try (var input = FileChannel.open(source, StandardOpenOption.READ)) { copyContents(input, destination); }
    }
    public static String[] copyFile(String source, String destination) {
        Path target;
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> copyFile(source, destination));
            target = path(destination);
            makeDirectories(target.getParent());
        } catch (Exception error) { return ProcessState.failure(error, destination); }
        try (var input = FileChannel.open(path(source), StandardOpenOption.READ)) {
            try { copyContents(input, target); return ProcessState.success(""); }
            catch (Exception error) { return ProcessState.failure(error, destination); }
        } catch (Exception error) { return ProcessState.failure(error, source); }
    }
    private static final class CopyTree extends SimpleFileVisitor<Path> {
        private final Path source, destination;
        CopyTree(Path source, Path destination) { this.source = source; this.destination = destination; }
        public FileVisitResult preVisitDirectory(Path directory, BasicFileAttributes attrs) throws IOException {
            Path target = destination.resolve(source.relativize(directory));
            makeDirectories(target);
            return FileVisitResult.CONTINUE;
        }
        public FileVisitResult visitFile(Path file, BasicFileAttributes attrs) throws IOException {
            Path relative = source.relativize(file);
            if (!relative.toString().isEmpty()) {
                Path target = destination.resolve(relative);
                makeDirectories(target.getParent());
                copyContents(file, target);
            }
            return FileVisitResult.CONTINUE;
        }
    }
    public static String[] copyDirectory(String source, String destination) {
        Path target;
        try {
            if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> copyDirectory(source, destination));
            target = path(destination);
            makeDirectories(target);
        } catch (Exception error) { return ProcessState.failure(error, destination); }
        try { Path input = path(source); Files.walkFileTree(input, new CopyTree(input, target)); return ProcessState.success(""); }
        catch (Exception error) { return ProcessState.failure(error, source); }
    }
    private static Path temporaryCandidate(String pattern) throws IOException {
        if (pattern.indexOf('/') >= 0 || pattern.indexOf(java.io.File.separatorChar) >= 0)
            throw new IOException("pattern contains path separator");
        int star = pattern.lastIndexOf('*');
        String prefix = star < 0 ? pattern : pattern.substring(0, star);
        String suffix = star < 0 ? "" : pattern.substring(star+1);
        byte[] nonce = new byte[16]; random.nextBytes(nonce);
        return Path.of(ProcessState.temporaryDirectory()).resolve(prefix + java.util.HexFormat.of().formatHex(nonce) + suffix);
    }
    public static String temporaryDirectory(String pattern) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> temporaryDirectory(pattern));
        for (int attempt = 0; attempt < 10000; attempt++) {
            Path display = temporaryCandidate(pattern), target = ProcessState.resolve(display.toString());
            try { Files.createDirectory(target, permissions(target, 0700)); return display.toString(); }
            catch (FileAlreadyExistsException collision) { /* Retry an atomic creation. */ }
        }
        throw new IOException("temporary directory collision limit");
    }
    public static FileHandle temporaryFile(String pattern) throws IOException {
        if (Thread.currentThread().isVirtual()) return BlockingIO.call(() -> temporaryFile(pattern));
        for (int attempt = 0; attempt < 10000; attempt++) {
            Path display = temporaryCandidate(pattern), target = ProcessState.resolve(display.toString());
            try {
                var channel = FileChannel.open(target, java.util.Set.of(StandardOpenOption.READ, StandardOpenOption.WRITE, StandardOpenOption.CREATE_NEW), permissions(target, 0600));
                return new FileHandle(channel, display.toString(), true, true, false);
            } catch (FileAlreadyExistsException collision) { /* Retry an atomic creation. */ }
        }
        throw new IOException("temporary file collision limit");
    }
    public static String handlePath(Object value) {
        if (!(value instanceof FileHandle file)) throw new IllegalArgumentException("expected a filesystem handle");
        return file.path;
    }
}
