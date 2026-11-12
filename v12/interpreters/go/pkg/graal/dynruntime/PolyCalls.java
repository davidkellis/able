package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Base64;
import java.util.List;
import java.util.zip.ZipFile;
import java.util.function.Consumer;

/** Cold generic binding followed by exact native calls on the original cells. */
public final class PolyCalls {
    private PolyCalls() {}
    public static final FieldValue.ValueView VIEW = new FieldValue.NonObservingView() {
        public boolean observes() { return false; }
        public FieldValue observe(Object value) { throw new AssertionError("generic closure is not a Future"); }
    };
    private static final class Source {
        final String descriptor, argument, scope;
        final boolean dynamic;
        final int[] unused;
        final DynDeclarations.Snapshot snapshot;
        DynGenerics.Template template;
        Source(Class<?> type) throws Exception {
            try (var archive = new ZipFile(Path.of(type.getProtectionDomain().getCodeSource().getLocation().toURI()).toFile())) {
                var entry = archive.getEntry("META-INF/able-jvm-polymorphic-values");
                if (entry == null) throw new IllegalStateException("generic closure declaration is unavailable");
                String text;
                try (var input = archive.getInputStream(entry)) { text = new String(input.readAllBytes(),StandardCharsets.UTF_8); }
                String header = "ABLE-JVM-POLYMORPHIC-VALUES-6\n";
                if (!text.startsWith(header)) throw new IllegalStateException("invalid generic closure metadata");
                String[] selected = null;
                for (String line : text.substring(header.length()).split("\n")) {
                    String[] row = line.split("\t",-1);
                    if (row.length == 6 && row[0].equals(type.getName())) {
                        if (selected != null) throw new IllegalStateException("duplicate generic closure declaration");
                        selected = row;
                    }
                }
                if (selected == null) throw new IllegalStateException("generic closure declaration is unavailable");
                dynamic = Boolean.parseBoolean(selected[1]);
                descriptor = decode(selected[2]); argument = decode(selected[3]); scope = decode(selected[4]);
                unused = selected[5].isEmpty() ? new int[0]
                    : java.util.Arrays.stream(selected[5].split(",")).mapToInt(Integer::parseInt).toArray();
            }
            snapshot = dynamic ? DynDeclarations.read(Path.of(type.getProtectionDomain().getCodeSource().getLocation().toURI())) : null;
            if (dynamic && snapshot == null) throw new IllegalStateException("generic closure source is unavailable");
        }
        synchronized DynGenerics.Template template(MethodHandles.Lookup owner) {
            if (template == null) {
                Class<?> program = owner.lookupClass();
                if (!(program.getClassLoader() instanceof DynLocals.Context context))
                    throw new IllegalStateException("dynamic generic closure has no package owner");
                template = new DynGenerics.Template(context.ablePackage(),"$polymorphic_value",snapshot,program,List.of(program));
            }
            return template;
        }
    }
    private static final ClassValue<Source> sources = new ClassValue<>() {
        protected Source computeValue(Class<?> type) {
            try { return new Source(type); }
            catch (Exception failure) { throw new KernelFailure("CallError","generic closure metadata: "+failure.getMessage()); }
        }
    };
    private static String decode(String value) {
        return new String(Base64.getDecoder().decode(value),StandardCharsets.UTF_8);
    }
    public static boolean isCallable(FieldValue value) { return value.value instanceof PolyClosure; }

    static MethodHandle target(Class<?> caller, MethodType type, DynGenerics.Request request, boolean spawn, FieldValue value,
            Consumer<MethodHandle> publish) {
        if (request == null) throw new KernelFailure("CallError","generic closure needs a call context");
        Source source = sources.get(value.value.getClass());
        MethodHandles.Lookup owner = ((PolyClosure)value.value).$owner();
        String body = name(request.body());
        body = "{\"version\":5,"+body.substring("{\"version\":1,".length());
        body = DynReferences.prepend(body,"args",source.argument);
        body = DynReferences.prepend(body,"literals","\"\"");
        body = body.substring(0,body.length()-1)+",\"polymorphic\":"+source.descriptor
            +(source.dynamic ? "" : ",\"scope\":"+source.scope)+"}";
        var open = new ArrayList<Integer>();
        boolean erased = PolyArguments.inferredWithoutLiterals(request.body());
        for (int index : request.open()) {
            if (!erased || java.util.Arrays.binarySearch(source.unused,index)<0) open.add(index+1);
        }
        var context = new DynGenerics.Request(body,List.copyOf(open));
        DynGenericProfiles.Specializer template;
        if (source.dynamic) template = source.template(owner);
        else {
            MethodHandles.Lookup original = ScopedGlobals.original(owner);
            template = (b,a,c,o) -> ScopedCalls.specialize(original,b,a,o);
        }
        DynGenericProfiles.Specializer producer = template;
        DynGenericProfiles.Specializer checked = (b,a,c,o) -> {
            try { return producer.specialize(b,a,c,o); }
            catch (IllegalStateException failure) {
                throw new KernelFailure("CallError",failure.getMessage());
            }
        };
        return DynGenericProfiles.target(checked,context,type,caller,
            compiled -> spawn ? ScopedCalls.prepare(compiled,type) : ScopedCalls.adapt(compiled,type,caller), publish);
    }

    private static String name(String body) {
        String prefix = "{\"version\":1,";
        if (!body.startsWith(prefix)) throw new KernelFailure("CallError","invalid generic closure call context");
        if (body.startsWith(prefix+"\"name\":")) {
            int start = prefix.length()+7, end = start+1;
            while (end < body.length() && body.charAt(end)!='\"') {
                if (body.charAt(end)=='\\') end++;
                end++;
            }
            if (end >= body.length()) throw new KernelFailure("CallError","invalid generic closure symbol");
            return body.substring(0,start)+"\"$polymorphic_value\""+body.substring(end+1);
        }
        return DynGenerics.forSymbol(body,"$polymorphic_value");
    }
}
