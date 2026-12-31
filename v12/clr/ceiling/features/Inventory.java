// What a translator of Able's JVM classes would have to know: Inventory DIR-OF-JARS DYNRUNTIME-DIR
import java.lang.classfile.*;
import java.lang.classfile.attribute.StackMapTableAttribute;
import java.lang.classfile.instruction.*;
import java.nio.file.*;
import java.util.*;
import java.util.zip.*;

public final class Inventory {
    static final class Group {
        int classes, methods, handlers, overlapping, selfCovering, jumpsOut, stackAtTarget, nonEmptyDepthMax; long instructions, bytes;
        final Map<String, Long> opcodes = new TreeMap<>(), library = new TreeMap<>(), types = new TreeMap<>(), dynamic = new TreeMap<>();
        final Set<String> stackMethods = new HashSet<>(), jumpMethods = new HashSet<>();
    }
    static void count(Map<String, Long> m, String k) { m.merge(k, 1L, Long::sum); }

    public static void main(String[] a) throws Exception {
        var groups = new LinkedHashMap<String, Group>();
        for (String g : List.of("generated", "host", "runtime")) groups.put(g, new Group());
        var runtime = new HashSet<String>();
        try (var s = Files.list(Path.of(a[1]))) { s.forEach(p -> runtime.add(p.getFileName().toString().replace(".java", ""))); }
        var seen = new HashSet<Integer>();
        try (var jars = Files.newDirectoryStream(Path.of(a[0]), "*.jar")) {
            for (Path jar : jars) try (var zip = new ZipFile(jar.toFile())) {
                for (var e : Collections.list(zip.entries())) {
                    if (!e.getName().endsWith(".class")) continue;
                    byte[] b = zip.getInputStream(e).readAllBytes();
                    if (!seen.add(Arrays.hashCode(b) * 31 + b.length)) continue;
                    String name = e.getName().replaceAll(".*/|\\.class", ""), outer = name.replaceAll("\\$.*", "");
                    var g = groups.get(name.startsWith("Host_") ? "host" : runtime.contains(outer) ? "runtime" : "generated");
                    try { read(g, ClassFile.of().parse(b)); } catch (RuntimeException bad) { System.err.println(jar + " " + name + " " + bad); }
                }
            }
        }
        for (var e : groups.entrySet()) {
            var g = e.getValue();
            System.out.printf("%n== %s: %d classes, %d methods, %d instructions, %d KB%n", e.getKey(), g.classes, g.methods, g.instructions, g.bytes >> 10);
            System.out.printf("opcodes %d, library methods and fields %d of %d types%n", g.opcodes.size(), g.library.size(), g.types.size());
            System.out.printf("handlers %d; pairs that overlap without nesting %d; handler inside its own range %d; jumps out of a range %d in %d methods; branch targets with values on the stack %d in %d methods, up to %d deep%n",
                g.handlers, g.overlapping, g.selfCovering, g.jumpsOut, g.jumpMethods.size(), g.stackAtTarget, g.stackMethods.size(), g.nonEmptyDepthMax);
            System.out.println("invokedynamic: " + g.dynamic);
            System.out.println("types: " + g.types);
            System.out.println("opcodes: " + g.opcodes);
        }
    }

    static void read(Group g, ClassModel c) {
        g.classes++;
        for (var m : c.methods()) {
            g.methods++;
            var code = m.code().orElse(null);
            if (code == null) continue;
            String where = c.thisClass().asInternalName() + "." + m.methodName() + m.methodType();
            var at = new HashMap<Label, Integer>();
            int pos = 0;
            var jumps = new ArrayList<Map.Entry<Integer, Label>>();
            for (var el : code) {
                if (el instanceof LabelTarget t) at.put(t.label(), pos);
                if (!(el instanceof Instruction i)) continue;
                g.instructions++;
                count(g.opcodes, i.opcode().name().toLowerCase());
                switch (i) {
                    case InvokeInstruction v -> library(g, v.owner().asInternalName(), v.name().stringValue() + v.type().stringValue());
                    case FieldInstruction v -> library(g, v.owner().asInternalName(), v.name().stringValue());
                    case InvokeDynamicInstruction v -> count(g.dynamic, v.bootstrapMethod().owner().displayName() + "." + v.bootstrapMethod().methodName());
                    case BranchInstruction v -> jumps.add(Map.entry(pos, v.target()));
                    default -> { }
                }
                pos += i.sizeInBytes();
            }
            g.bytes += pos;
            var ranges = new ArrayList<int[]>();
            for (var h : code.exceptionHandlers()) {
                g.handlers++;
                int s = at.getOrDefault(h.tryStart(), 0), e = at.getOrDefault(h.tryEnd(), pos), t = at.getOrDefault(h.handler(), 0);
                if (t >= s && t < e) g.selfCovering++;
                for (int[] r : ranges) if (s < r[1] && r[0] < e && !(s >= r[0] && e <= r[1]) && !(r[0] >= s && r[1] <= e)) g.overlapping++;
                ranges.add(new int[]{s, e});
            }
            for (var j : jumps) {
                int from = j.getKey(), to = at.getOrDefault(j.getValue(), from);
                for (int[] r : ranges) if (from >= r[0] && from < r[1] && (to < r[0] || to >= r[1])) { g.jumpsOut++; g.jumpMethods.add(where); break; }
            }
            code.findAttribute(Attributes.stackMapTable()).ifPresent(t -> {
                var handlers = new HashSet<Label>();
                for (var h : code.exceptionHandlers()) handlers.add(h.handler());
                for (var f : t.entries()) if (!f.stack().isEmpty() && !handlers.contains(f.target())) {
                    g.stackAtTarget++; g.stackMethods.add(where); g.nonEmptyDepthMax = Math.max(g.nonEmptyDepthMax, f.stack().size());
                }
            });
        }
    }
    static void library(Group g, String owner, String member) {
        if (owner.startsWith("able/") || owner.startsWith("[")) return;
        count(g.types, owner);
        count(g.library, owner + "." + member);
    }
}
