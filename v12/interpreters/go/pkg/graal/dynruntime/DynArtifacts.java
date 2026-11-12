package able.prog;

import java.io.IOException;
import java.lang.ref.Cleaner;
import java.nio.file.DirectoryStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Comparator;

/**
 * Files written for runtime compilation (dynamic sources, specializations,
 * package jars). Each directory lives under one per-process root: a
 * specialization's directory goes when its defining loader is collected, and
 * the whole root goes at exit. Roots left by a process that was killed are
 * swept when the next program creates its root.
 */
final class DynArtifacts {
    private DynArtifacts() {}
    private static final Cleaner cleaner = Cleaner.create();
    private static final String ROOT_PREFIX = "able-run-";
    private static Path root;

    /** A new directory for one compilation, removed at exit at the latest. */
    static Path directory(String prefix) throws IOException {
        return Files.createTempDirectory(root(), prefix);
    }

    private static synchronized Path root() throws IOException {
        if (root != null && Files.isDirectory(root)) return root;
        sweepAbandonedRoots();
        Path created = Files.createTempDirectory(ROOT_PREFIX + ProcessHandle.current().pid() + "-");
        Runtime.getRuntime().addShutdownHook(new Thread(() -> remove(created), "able-artifact-cleanup"));
        root = created;
        return created;
    }

    private static void sweepAbandonedRoots() {
        Path tmp = Path.of(System.getProperty("java.io.tmpdir"));
        try (DirectoryStream<Path> entries = Files.newDirectoryStream(tmp, ROOT_PREFIX + "*")) {
            for (Path entry : entries) {
                String name = entry.getFileName().toString();
                int end = name.indexOf('-', ROOT_PREFIX.length());
                if (end < 0) continue;
                long pid;
                try { pid = Long.parseLong(name.substring(ROOT_PREFIX.length(), end)); }
                catch (NumberFormatException notOurs) { continue; }
                boolean alive = ProcessHandle.of(pid).map(ProcessHandle::isAlive).orElse(false);
                if (!alive && Files.isDirectory(entry) && Files.isWritable(entry)) remove(entry);
            }
        } catch (IOException | SecurityException ignored) { }
    }

    static void retain(Class<?> owner, Path jar) {
        Path directory = jar.getParent();
        cleaner.register(owner.getClassLoader(), () -> remove(directory));
    }

    static void remove(Path directory) {
        try (var paths = Files.walk(directory)) {
            for (Path path : paths.sorted(Comparator.reverseOrder()).toList()) Files.deleteIfExists(path);
        } catch (IOException ignored) { }
    }
}
