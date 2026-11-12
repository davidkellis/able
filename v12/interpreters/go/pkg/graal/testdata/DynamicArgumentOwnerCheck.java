package able.prog;

import java.lang.invoke.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.jar.*;
import java.nio.file.Files;

public final class DynamicArgumentOwnerCheck {
    public static long target(String text, Object option) { throw new AssertionError("wrong body"); }

    public static void main(String[] args) throws Throwable {
        Path child = Path.of(args[1]);
        try (var input = new JarFile(args[0]); var output = new JarOutputStream(Files.newOutputStream(child))) {
            output.putNextEntry(new JarEntry("able/prog/Program.class"));
            output.write(input.getInputStream(input.getJarEntry("able/prog/Program.class")).readAllBytes());
            output.closeEntry();
            output.putNextEntry(new JarEntry("META-INF/able-jvm-arguments"));
            output.write(("ABLE-JVM-ARGUMENTS-1\n" +
                "echo\table.prog.DynArgument_bbbbbbbbbbbbbbbbbbbbbbbb\t(Ljava/lang/String;Ljava/lang/Object;)J\t\n")
                .getBytes(StandardCharsets.UTF_8));
            output.closeEntry();
        }
        try (var loader = new URLClassLoader(new URL[]{child.toUri().toURL()}, DynamicArgumentOwnerCheck.class.getClassLoader()) {
            protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
                if (name.equals("able.prog.Program")) {
                    Class<?> value = findLoadedClass(name);
                    if (value == null) value = findClass(name);
                    if (resolve) resolveClass(value);
                    return value;
                }
                return super.loadClass(name, resolve);
            }
        }) {
            Class<?> owner = Class.forName("able.prog.Program", false, loader);
            MethodType type = MethodType.methodType(long.class, String.class, Object.class);
            MethodHandle target = MethodHandles.lookup().findStatic(DynamicArgumentOwnerCheck.class, "target", type);
            if (DynArguments.omitLast(target, type, null, owner, "echo", 1, null) != null)
                throw new AssertionError("accepted parent nullable factory");
            if (DynArguments.partial(type, null, owner, "echo", 1) != null)
                throw new AssertionError("accepted parent partial factory");
            MethodType site = MethodType.methodType(long.class, FieldValue.class, Object.class);
            if (DynArguments.projectors(target, type, null, owner, "echo", site) != null)
                throw new AssertionError("accepted parent argument decoder");
        }
        System.out.println("argument owner checks passed");
    }
}
