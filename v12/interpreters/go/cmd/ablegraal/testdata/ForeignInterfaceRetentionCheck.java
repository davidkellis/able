import able.prog.FieldValue;
import able.prog.ForeignInterfaces;
import java.lang.ref.Reference;
import java.lang.ref.WeakReference;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

public final class ForeignInterfaceRetentionCheck {
    private static final class Consumer extends ClassLoader {
        Consumer(ClassLoader parent) { super(parent); }
        Class<?> reader(byte[] body) { return defineClass("able.prog.I_Reader", body, 0, body.length); }
    }

    public static void main(String[] args) throws Throwable {
        Class<?> program = Class.forName("able.prog.Program");
        String metadata;
        try (var input = program.getResourceAsStream("/META-INF/able-jvm-interface-proofs")) {
            metadata = new String(input.readAllBytes(), StandardCharsets.UTF_8);
        }
        String[] proof = null;
        List<String[]> rows = new ArrayList<>();
        for (String line : metadata.split("\n")) {
            String[] row = line.split("\t", -1);
            rows.add(row);
            if (row[0].equals("P") && row[1].equals("able.prog.S_Cell")) proof = row;
        }
        if (proof == null) throw new AssertionError("missing producer proof");
        List<String> slots = new ArrayList<>();
        for (String[] row : rows) {
            if (row[0].equals("S") && row[1].equals(proof[6])) {
                slots.add(String.join("\t", row[2], row[3], row[4], row[5]));
            }
        }
        byte[] reader;
        try (var input = program.getResourceAsStream("/able/prog/I_Reader.class")) {
            reader = input.readAllBytes();
        }
        Object cell = Class.forName("able.prog.S_Cell").getConstructor().newInstance();
        cell.getClass().getField("value").setLong(cell, 7L);
        FieldValue value = new FieldValue(cell, "cell", 0, false, true, null, cell);
        List<WeakReference<ClassLoader>> consumers = new ArrayList<>();
        for (int index = 0; index < 48; index++) {
            Consumer loader = new Consumer(program.getClassLoader());
            Class<?> target = loader.reader(reader);
            var selected = ForeignInterfaces.select(value, proof[2], proof[3], String.join("\n", slots), target, program);
            if (selected.failure != null) throw new AssertionError(selected.failure);
            long result = (long) selected.view.slot(0).invokeExact(selected.view.receiver);
            if (result != 7L) throw new AssertionError("wrong dictionary result " + result);
            consumers.add(new WeakReference<>(loader));
        }
        int live = 48;
        for (int attempt = 0; attempt < 10 && live > 24; attempt++) {
            System.gc();
            Thread.sleep(20);
            live = 0;
            for (var consumer : consumers) if (consumer.get() != null) live++;
        }
        Reference.reachabilityFence(value);
        System.out.println("live_consumers " + live);
        if (live > 24) throw new AssertionError("producer retains retired consumer loaders: " + live);
    }
}
