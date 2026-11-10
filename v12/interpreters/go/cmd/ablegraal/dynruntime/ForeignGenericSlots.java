package able.prog;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.Base64;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.zip.ZipFile;

/** Instantiate an original captured slot once, then call its native signature. */
public final class ForeignGenericSlots {
    private ForeignGenericSlots() {}
    private static final ClassValue<Map<String,String>> captured = new ClassValue<>() {
        protected Map<String,String> computeValue(Class<?> view) {
            try {
                var source = view.getProtectionDomain().getCodeSource();
                if (source == null) return Map.of();
                try (var archive = new ZipFile(Path.of(source.getLocation().toURI()).toFile())) {
                    var entry = archive.getEntry("META-INF/able-jvm-captured-generics");
                    if (entry == null) return Map.of();
                    try (var reader = new BufferedReader(new InputStreamReader(archive.getInputStream(entry),StandardCharsets.UTF_8))) {
                        if (!"ABLE-JVM-CAPTURED-GENERICS-1".equals(reader.readLine())) throw new IllegalStateException("invalid captured generic metadata");
                        var found = new HashMap<String,String>(); String line;
                        while ((line = reader.readLine()) != null) {
                            if (line.isEmpty()) continue;
                            String[] row = line.split("\t",-1);
                            if (row.length != 3) throw new IllegalStateException("invalid captured generic slot");
                            if (!row[0].equals(view.getName())) continue;
                            String body = decode(row[2]);
                            String prior = found.putIfAbsent(row[1],body);
                            if (prior != null && !prior.equals(body)) throw new IllegalStateException("conflicting captured generic slots");
                        }
                        return Map.copyOf(found);
                    }
                }
            } catch (Exception failure) { throw new IllegalStateException("captured generic source unavailable",failure); }
        }
    };

    static MethodHandle link(Class<?> view, String method, String encoded, MethodType type) throws ReflectiveOperationException {
        String slot = captured.get(view).get(method);
        if (slot == null) return null;
        String request = decode(encoded);
        if (!request.startsWith("{")) throw new IllegalStateException("invalid captured generic request");
        request = "{\"captured_interface\":" + slot + "," + request.substring(1);
        var lookup = MethodHandles.publicLookup();
        Class<?> program = Class.forName("able.prog.Program",false,view.getClassLoader());
        MethodHandles.Lookup owner;
        try {
            owner = (MethodHandles.Lookup) lookup.findStatic(program,"$scopedOwner",MethodType.methodType(MethodHandles.Lookup.class)).invokeExact();
        } catch (Throwable failure) {
            if (failure instanceof VirtualMachineError fatal) throw fatal;
            throw new IllegalStateException("captured generic owner unavailable",failure);
        }
        var compiled = ScopedCalls.specialize(owner,request,"ABLE-JVM-GENERIC-ARGUMENTS-1\n",List.of(view));
        MethodHandle target = compiled.method();
        if (target.type().parameterCount() != type.parameterCount()+1 || target.type().returnType()!=type.returnType())
            throw new IllegalStateException("captured generic result signature differs");
        for (int index=0;index<type.parameterCount();index++) {
            if (target.type().parameterType(index+1)!=type.parameterType(index))
                throw new IllegalStateException("captured generic argument signature differs");
        }
        if (view.getField("value").getType()!=target.type().parameterType(0))
            throw new IllegalStateException("captured generic receiver representation is unavailable");
        MethodHandle carrier = lookup.findVirtual(view,"$carrier",MethodType.methodType(Object.class))
            .asType(MethodType.methodType(target.type().parameterType(0),Object.class));
        MethodHandle receiver = lookup.findGetter(ForeignInterfaces.View.class,"receiver",Object.class);
        carrier = MethodHandles.filterArguments(carrier,0,receiver);
        return MethodHandles.filterArguments(target,0,carrier);
    }

    private static String decode(String text) { return new String(Base64.getDecoder().decode(text),StandardCharsets.UTF_8); }
}
