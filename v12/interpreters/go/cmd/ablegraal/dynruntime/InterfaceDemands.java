package able.prog;

import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.zip.ZipFile;

/** Cold transfer of compiler-owned native generic method requests. */
public final class InterfaceDemands {
    private InterfaceDemands() {}

    static void arguments(List<String> command, Class<?> caller, Path directory) throws Exception {
        if (caller == null || caller.getProtectionDomain().getCodeSource() == null) return;
        Path source = Path.of(caller.getProtectionDomain().getCodeSource().getLocation().toURI());
        if (!Files.isRegularFile(source)) return;
        try (ZipFile archive = new ZipFile(source.toFile())) {
            var entry = archive.getEntry("META-INF/able-jvm-interface-demands");
            if (entry == null) return;
            Path target = directory.resolve("interface-demands.json");
            try (var input = archive.getInputStream(entry)) { Files.copy(input, target); }
            command.addAll(List.of("-interface-demands", target.toString()));
        }
    }

    static void retained(List<String> command, DynDeclarations.Snapshot snapshot, Path directory) throws Exception {
        if (snapshot == null || snapshot.interfaceDemands().isEmpty()) return;
        Path target = directory.resolve("retained-interface-demands.json");
        Files.writeString(target, snapshot.interfaceDemands(), StandardCharsets.UTF_8);
        command.addAll(List.of("-interface-demands", target.toString()));
    }
}
