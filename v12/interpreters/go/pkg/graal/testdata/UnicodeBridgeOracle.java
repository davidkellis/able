package able.prog;

import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.charset.StandardCharsets;

public final class UnicodeBridgeOracle {
    public static void main(String[] args) throws Exception {
        int[] expected = new int[0x110000];
        for (int index = 0; index < expected.length; index++) expected[index] = index;
        for (String line : Files.readAllLines(Path.of(args[0]))) {
            String[] pair = line.split(" ");
            expected[Integer.parseInt(pair[0])] = Integer.parseInt(pair[1]);
        }
        for (int index = 0; index < expected.length; index++) {
            if (UnicodeFold.next(index) != expected[index]) throw new AssertionError("fold U+" + Integer.toHexString(index));
            if (index < 0xd800 || index > 0xdfff) {
                if (UnicodeFold.fromCodepoint(index) != index) throw new AssertionError("scalar U+" + index);
            }
        }
        for (long value : new long[] {-1, 0xd800, 0xdfff, 0x110000, Integer.MIN_VALUE, Integer.MAX_VALUE}) {
            try { UnicodeFold.fromCodepoint(value); throw new AssertionError("accepted " + value); }
            catch (KernelFailure correct) { if (!correct.type.equals("StringEncodingError")) throw correct; }
        }
        for (String value : new String[] {"", "a", "aé😀", "\0Ω中", "𝄞"}) {
            if (!UnicodeFold.decode(value.getBytes(StandardCharsets.UTF_8)).equals(value)) throw new AssertionError("UTF-8 round trip");
        }
        for (byte[] value : new byte[][] {{(byte)0xff}, {(byte)0xc0,(byte)0x80}, {(byte)0xed,(byte)0xa0,(byte)0x80}, {(byte)0xe2,(byte)0x82}}) {
            try { UnicodeFold.decode(value); throw new AssertionError("accepted invalid UTF-8"); }
            catch (KernelFailure correct) { if (!correct.type.equals("StringEncodingError")) throw correct; }
        }
        System.out.println("unicode bridge oracle passed all " + expected.length + " code points");
    }
}
