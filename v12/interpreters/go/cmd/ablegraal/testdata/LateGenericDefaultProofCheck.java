import able.prog.FieldValue;
import able.prog.ForeignInterfaces;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

public final class LateGenericDefaultProofCheck {
    private static int calls;

    public static long invoke(ForeignInterfaces.View view, long ignored) throws Throwable {
        calls++;
        return (long) view.invoker(0).invokeExact(view);
    }

    public static void main(String[] args) throws Throwable {
        Class<?> program = Class.forName("able.prog.Program");
        String[] proof = null;
        List<String[]> rows = new ArrayList<>();
        try (var input = program.getResourceAsStream("/META-INF/able-jvm-interface-proofs")) {
            for (String line : new String(input.readAllBytes(), StandardCharsets.UTF_8).split("\n")) {
                String[] row = line.split("\t", -1);
                rows.add(row);
                if (row[0].equals("P") && row[1].equals("able.prog.S_Cell")) proof = row;
            }
        }
        if (proof == null) throw new AssertionError("missing producer proof");
        String nativeSlot = null;
        for (String[] row : rows) {
            if (row[0].equals("S") && row[1].equals(proof[6]) && row[2].equals("read")) {
                nativeSlot = String.join("\t", row[2], row[3], row[4], row[5], row[6], row[7], "", "", "");
            }
        }
        String[] captured = null;
        try (var input = program.getResourceAsStream("/META-INF/able-jvm-generic-defaults")) {
            for (String line : new String(input.readAllBytes(), StandardCharsets.UTF_8).split("\n")) {
                String[] row = line.split("\t", -1);
                if (row.length == 3 && row[0].equals(proof[6])) captured = row;
            }
        }
        if (nativeSlot == null || captured == null) throw new AssertionError("missing captured default");
        Object cell = Class.forName("able.prog.S_Cell").getConstructor().newInstance();
        cell.getClass().getField("value").setLong(cell, 7L);
        FieldValue value = new FieldValue(cell, "cell", 0, false, true, null, cell);
        Class<?> target = Class.forName("able.prog.I_Reader");
        for (String claimed : List.of("", "different-declaration-body", captured[2])) {
            String late = String.join("\t", "late$probe", "(J)J", "i64->i64", "false", "", "",
                captured[1], claimed, LateGenericDefaultProofCheck.class.getName());
            var selection = ForeignInterfaces.select(value, proof[2], proof[3], nativeSlot + "\n" + late, target, LateGenericDefaultProofCheck.class);
            if (!claimed.equals(captured[2])) {
                if (selection.failure == null || calls != 0) throw new AssertionError("accepted an unproven default");
                continue;
            }
            if (selection.failure != null) throw new AssertionError(selection.failure);
            long result = (long) selection.view.invoker(1).invokeExact(selection.view, 13L);
            if (result != 7L || calls != 1) throw new AssertionError("wrong captured receiver or invocation count");
        }
        System.out.println("default_proof_checked");
    }
}
