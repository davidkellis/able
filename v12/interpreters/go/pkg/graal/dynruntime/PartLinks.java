package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.ArrayList;
import java.util.List;

/** Call sites of a program too large for one class (classfile_program_parts.go). */
public final class PartLinks {
    private PartLinks() {}

    /**
     * Links a call site of a part as if Program contained it. The linker and its
     * own arguments follow in arguments.
     */
    public static CallSite link(MethodHandles.Lookup part, String name, MethodType type, Object... arguments) throws Throwable {
        Class<?> program = Class.forName("able.prog.Program", false, part.lookupClass().getClassLoader());
        List<Object> all = new ArrayList<>(List.of(MethodHandles.privateLookupIn(program, part), name, type));
        all.addAll(List.of(arguments).subList(1, arguments.length));
        return (CallSite) ((MethodHandle) arguments[0]).invokeWithArguments(all);
    }
}
