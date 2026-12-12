package able.prog;

import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.List;

/**
 * A large program's methods are spread over Program and a chain of
 * superclasses Program$Part1, Program$Part2, ...; call sites name Program
 * and the JVM resolves static methods through the superclass chain.
 */
public final class ProgramParts {
    private ProgramParts() {}

    /** Whether a stack frame or class name belongs to Program or one of its parts. */
    public static boolean programClass(String name) {
        return name.equals("able.prog.Program") || name.startsWith("able.prog.Program$Part");
    }

    /** The methods Program declares, its parts' included. */
    public static Method[] declaredMethods(Class<?> program) {
        List<Method> methods = new ArrayList<>(List.of(program.getDeclaredMethods()));
        for (Class<?> part = program.getSuperclass(); part != null && part.getName().startsWith(program.getName() + "$Part");
                part = part.getSuperclass())
            methods.addAll(List.of(part.getDeclaredMethods()));
        return methods.toArray(new Method[0]);
    }
}
