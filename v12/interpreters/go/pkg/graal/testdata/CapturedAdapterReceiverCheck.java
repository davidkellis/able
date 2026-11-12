import able.prog.FieldValue;
import able.prog.ForeignInterfaceAdapters;
import able.prog.ForeignInterfaces;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.ref.Reference;
import java.lang.ref.WeakReference;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

public final class CapturedAdapterReceiverCheck {
    private static FieldValue value(String[] proof, long number, Class<?> target, Class<?> program) throws Throwable {
        Object cell = Class.forName("able.prog.S_Cell").getConstructor().newInstance();
        cell.getClass().getField("value").setLong(cell, number);
        var plain = new FieldValue(cell, "cell", 0, false, true, null, cell);
        var selected = ForeignInterfaces.select(plain, proof[2], proof[3], "", target, program);
        if (selected.failure != null || selected.view == null) throw new AssertionError("missing source view");
        return new FieldValue(cell, "cell", 0, false, true, null, selected.view.receiver);
    }
    private static List<WeakReference<Object>> link(MethodHandle adapt, String[] proof, Class<?> target, Class<?> program) throws Throwable {
        FieldValue value = value(proof, 7L, target, program);
        var selected = (ForeignInterfaces.Selection) adapt.invokeExact(value);
        if (selected.failure != null) throw new AssertionError(selected.failure);
        return List.of(new WeakReference<>(value.value), new WeakReference<>(value.capturedView()));
    }
    public static void main(String[] args) throws Throwable {
        Class<?> program = Class.forName("able.prog.Program"), target = Class.forName("able.prog.I_Reader");
        List<String[]> rows = new ArrayList<>();String[] proof = null;
        try (var input = program.getResourceAsStream("/META-INF/able-jvm-interface-proofs")) {
            for (String line : new String(input.readAllBytes(), StandardCharsets.UTF_8).split("\n")) {
                String[] row = line.split("\t", -1);rows.add(row);
                if (row[0].equals("P") && row[1].equals("able.prog.S_Cell")) proof = row;
            }
        }
        if (proof == null) throw new AssertionError("missing producer proof");
        String slots = "";
        for (String[] row : rows) if (row[0].equals("S") && row[1].equals(proof[6])) {
            slots += String.join("\t", row[2], row[3], row[4], row[5], row[6], row[7]) + "\n";
        }
        MethodType type = MethodType.methodType(ForeignInterfaces.Selection.class, FieldValue.class);
        var site = ForeignInterfaceAdapters.bootstrap(MethodHandles.lookup(), "adapt", type, proof[2], proof[3], slots, target, program);
        MethodHandle adapt = site.dynamicInvoker();List<WeakReference<Object>> retired = link(adapt, proof, target, program);
        for (int attempt = 0; attempt < 10 && retired.stream().anyMatch(ref -> ref.get() != null); attempt++) {
            System.gc();Thread.sleep(20);
        }
        if (retired.stream().anyMatch(ref -> ref.get() != null)) throw new AssertionError("adaptation retains its first receiver");
        var next = (ForeignInterfaces.Selection) adapt.invokeExact(value(proof, 99L, target, program));
        long read = (long) next.view.invoker(0).invokeExact(next.view);
        if (next.failure != null || read != 99L) throw new AssertionError("cached adaptation used a stale receiver");
        Reference.reachabilityFence(site);
        System.out.println("receiver_released");
    }
}
