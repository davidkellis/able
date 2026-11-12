package able.prog;

import java.io.*;
import java.lang.invoke.*;
import java.net.URL;
import java.util.concurrent.atomic.AtomicLong;

/** Cold specialization of compiler-owned loop bodies. No source evaluation. */
public final class ArgumentCode {
    private static final AtomicLong ids = new AtomicLong();
    // A multiple of four preserves tableswitch/lookupswitch alignment.
    private static final int SHIFT = 8;
    private ArgumentCode() {}

    public static MethodHandle specialize(MethodHandles.Lookup caller, MethodHandle body, long value)
            throws IOException, ReflectiveOperationException {
        return specialize(caller, body, value, true);
    }

    public static MethodHandle specialize(MethodHandles.Lookup caller, MethodHandle body, long value, boolean paired)
            throws IOException, ReflectiveOperationException {
        var info = caller.revealDirect(body);
        Class<?> owner = info.getDeclaringClass();
        if (owner != caller.lookupClass() || (info.getModifiers() & 0x100f) != 0x1008)
            throw new IOException("not a compiler-owned package static body");
        var origin = owner.getProtectionDomain().getCodeSource();
        if (origin == null) throw new IOException("class origin unavailable");
        URL base = origin.getLocation();
        String path = owner.getName().replace('.', '/') + ".class";
        URL resource = base.toExternalForm().endsWith("/") ? new URL(base, path)
            : new URL("jar:" + base.toExternalForm() + "!/" + path);
        byte[] bytes;
        try (var input = resource.openStream()) { bytes = input.readAllBytes(); }
        var input = input(bytes);
        if (input.readInt() != 0xcafebabe) throw new IOException("invalid class header");
        int minor = input.readUnsignedShort(), major = input.readUnsignedShort();
        Pool pool = new Pool(input, bytes);
        input.skipNBytes(6); // access, this_class, super_class
        input.skipNBytes(2L * input.readUnsignedShort());
        skipMembers(input);
        byte[] code = null;
        int methodName = 0, descriptor = 0, codeName = 0;
        int methods = input.readUnsignedShort();
        for (int method=0; method<methods; method++) {
            input.readUnsignedShort();
            int name = input.readUnsignedShort(), desc = input.readUnsignedShort();
            boolean match = info.getName().equals(pool.utf[name])
                && body.type().toMethodDescriptorString().equals(pool.utf[desc]);
            int attributes = input.readUnsignedShort();
            for (int a=0; a<attributes; a++) {
                int attribute = input.readUnsignedShort();
                byte[] data = readAttribute(input);
                if (match && "Code".equals(pool.utf[attribute])) {
                    methodName = name; descriptor = desc; codeName = attribute; code = data;
                }
            }
        }
        if (code == null) throw new IOException("body code unavailable");
        int bootstrapName = 0;
        byte[] bootstraps = null;
        for (int n=input.readUnsignedShort(); n>0; n--) {
            int name = input.readUnsignedShort();
            byte[] data = readAttribute(input);
            if ("BootstrapMethods".equals(pool.utf[name])) { bootstrapName = name; bootstraps = data; }
        }
        int constant = pool.longValue(value);
        String name = owner.getName().replace('.', '/') + "$ArgumentProfile$" + ids.incrementAndGet();
        int self = pool.className(name), parent = pool.className("java/lang/Object");
        byte[] specialized = prefixCode(code, constant, pool.utf);
        var buffer = new ByteArrayOutputStream();
        var output = new DataOutputStream(buffer);
        output.writeInt(0xcafebabe); output.writeShort(minor); output.writeShort(major);
        output.writeShort(pool.count); pool.bytes.writeTo(output);
        output.writeShort(0x1031); output.writeShort(self); output.writeShort(parent);
        output.writeShort(0); output.writeShort(0); output.writeShort(1);
        output.writeShort(0x1008); output.writeShort(methodName); output.writeShort(descriptor);
        output.writeShort(1); writeAttribute(output, codeName, specialized);
        output.writeShort(bootstraps == null ? 0 : 1);
        if (bootstraps != null) writeAttribute(output, bootstrapName, bootstraps);
        Class<?> generated = caller.defineClass(buffer.toByteArray());
        ScopedGlobals.bind(generated, ScopedGlobals.original(caller));
        NativeModules.bind(generated, owner);
        CallProfiles.setPairedLoops(generated, paired);
        return caller.findStatic(generated, info.getName(), body.type());
    }

    private static DataInputStream input(byte[] bytes) {
        return new DataInputStream(new ByteArrayInputStream(bytes));
    }

    private static byte[] readAttribute(DataInputStream input) throws IOException {
        int length = input.readInt();
        if (length < 0 || length > input.available()) throw new IOException("invalid attribute length");
        return input.readNBytes(length);
    }

    private static void writeAttribute(DataOutputStream output, int name, byte[] data) throws IOException {
        output.writeShort(name); output.writeInt(data.length); output.write(data);
    }

    private static void skipMembers(DataInputStream input) throws IOException {
        for (int n=input.readUnsignedShort(); n>0; n--) {
            input.skipNBytes(6);
            for (int a=input.readUnsignedShort(); a>0; a--) {
                input.readUnsignedShort(); readAttribute(input);
            }
        }
    }

    private static byte[] prefixCode(byte[] bytes, int constant, String[] utf) throws IOException {
        var input = input(bytes);
        var buffer = new ByteArrayOutputStream(); var output = new DataOutputStream(buffer);
        output.writeShort(Math.max(2, input.readUnsignedShort()));
        output.writeShort(input.readUnsignedShort());
        int length = input.readInt();
        if (length < 0 || length > 65535-SHIFT) throw new IOException("method too large for specialization");
        output.writeInt(length+SHIFT);
        output.writeByte(0x14); output.writeShort(constant); // ldc2_w
        output.writeByte(0x37); output.writeByte(0); // lstore 0
        output.write(new byte[SHIFT-5]);
        output.write(input.readNBytes(length));
        int handlers = input.readUnsignedShort(); output.writeShort(handlers);
        for (int n=0; n<handlers; n++) {
            for (int i=0; i<3; i++) output.writeShort(input.readUnsignedShort()+SHIFT);
            output.writeShort(input.readUnsignedShort());
        }
        int attributes = input.readUnsignedShort(); output.writeShort(attributes);
        for (int n=0; n<attributes; n++) {
            int name = input.readUnsignedShort(); byte[] data = readAttribute(input);
            data = switch (utf[name]) {
                case "StackMapTable" -> stackMaps(data);
                case "LineNumberTable" -> positions(data, false);
                case "LocalVariableTable", "LocalVariableTypeTable" -> positions(data, true);
                default -> throw new IOException("unsupported code metadata: " + utf[name]);
            };
            writeAttribute(output, name, data);
        }
        if (input.available() != 0) throw new IOException("trailing code metadata");
        return buffer.toByteArray();
    }

    private static byte[] positions(byte[] bytes, boolean variables) throws IOException {
        var input=input(bytes); var buffer=new ByteArrayOutputStream(); var output=new DataOutputStream(buffer);
        int count=input.readUnsignedShort(); output.writeShort(count);
        for (int n=0; n<count; n++) {
            output.writeShort(input.readUnsignedShort()+SHIFT);
            for (int i=0; i<(variables ? 4 : 1); i++) output.writeShort(input.readUnsignedShort());
        }
        if (input.available()!=0) throw new IOException("trailing position metadata");
        return buffer.toByteArray();
    }

    private static byte[] stackMaps(byte[] bytes) throws IOException {
        var input=input(bytes); var buffer=new ByteArrayOutputStream(); var output=new DataOutputStream(buffer);
        int count=input.readUnsignedShort(); output.writeShort(count);
        for (int n=0; n<count; n++) {
            int frame=input.readUnsignedByte(), shift=n==0 ? SHIFT : 0;
            if (frame<=63) {
                int delta=frame+shift;
                if (delta<=63) output.writeByte(delta);
                else {output.writeByte(251);output.writeShort(delta);}
            } else if (frame<=127) {
                int delta=frame-64+shift;
                if (delta<=63) output.writeByte(64+delta);
                else {output.writeByte(247);output.writeShort(delta);}
                verificationType(input,output);
            } else if (frame>=247) {
                output.writeByte(frame);output.writeShort(input.readUnsignedShort()+shift);
                if (frame==247) verificationType(input,output);
                else if (frame>=252 && frame<=254)
                    for (int i=0; i<frame-251; i++) verificationType(input,output);
                else if (frame==255)
                    for (int group=0; group<2; group++) {
                        int types=input.readUnsignedShort();output.writeShort(types);
                        for (int i=0; i<types; i++) verificationType(input,output);
                    }
            } else throw new IOException("reserved stack map frame");
        }
        if (input.available()!=0) throw new IOException("trailing stack maps");
        return buffer.toByteArray();
    }

    private static void verificationType(DataInputStream input, DataOutputStream output) throws IOException {
        int tag=input.readUnsignedByte();output.writeByte(tag);
        if (tag==7 || tag==8) output.writeShort(input.readUnsignedShort()+(tag==8 ? SHIFT : 0));
        else if (tag>6) throw new IOException("invalid verification type");
    }

    private static final class Pool {
        final String[] utf;
        final ByteArrayOutputStream bytes=new ByteArrayOutputStream();
        final DataOutputStream output=new DataOutputStream(bytes);
        int count;
        Pool(DataInputStream input, byte[] source) throws IOException {
            count=input.readUnsignedShort();utf=new String[count];
            int start=source.length-input.available();
            for (int i=1; i<count; i++) {
                int tag=input.readUnsignedByte();
                switch (tag) {
                    case 1 -> utf[i]=input.readUTF();
                    case 3,4,9,10,11,12,17,18 -> input.skipNBytes(4);
                    case 5,6 -> {input.skipNBytes(8);i++;}
                    case 7,8,16,19,20 -> input.skipNBytes(2);
                    case 15 -> input.skipNBytes(3);
                    default -> throw new IOException("unknown constant tag: "+tag);
                }
            }
            bytes.write(source,start,source.length-input.available()-start);
        }
        int reserve(int width) throws IOException {
            if (count+width>65535) throw new IOException("constant pool full");
            int index=count;count+=width;return index;
        }
        int longValue(long value) throws IOException {
            int index=reserve(2);output.writeByte(5);output.writeLong(value);return index;
        }
        int className(String name) throws IOException {
            int text=reserve(1);output.writeByte(1);output.writeUTF(name);
            int index=reserve(1);output.writeByte(7);output.writeShort(text);return index;
        }
    }
}
