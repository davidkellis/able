package able.prog;

import java.io.IOException;
import java.lang.ref.Cleaner;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Comparator;

/** A specialization's files live exactly as long as its defining loader. */
final class DynArtifacts {
    private DynArtifacts() {}
    private static final Cleaner cleaner = Cleaner.create();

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
