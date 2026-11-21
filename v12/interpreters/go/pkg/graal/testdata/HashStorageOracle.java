package able.prog;

import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Random;

public final class HashStorageOracle {
    private static int checks;
    private static long fnv(byte[] bytes) {
        long value=0xcbf29ce484222325L;
        for (byte b:bytes) value=(value^Byte.toUnsignedInt(b))*0x100000001b3L;
        return value;
    }
    private static void check(int code,Object value,byte[] bytes) {
        checks++;
        if (HashStorage.primitive(code).hash(value)!=fnv(bytes)) throw new AssertionError("hash code "+code);
        if (!HashStorage.primitive(code).equal(value,value)) throw new AssertionError("equality code "+code);
    }

    private static void checkCollisionIndex() {
        List<Long> compared = new ArrayList<>();
        HashStorage.Ops keys = new HashStorage.Ops() {
            public long hash(Object key) {
                return (Long) key % 4;
            }
            public boolean equal(Object stored, Object query) {
                compared.add((Long) stored);
                return stored.equals(query);
            }
        };
        HashStorage.Data map = HashStorage.createOwned(0);
        List<Long> insertionOrder = new ArrayList<>();
        for (long key = 0; key < 160; key++) {
            HashStorage.setLong(0, map, keys, key, key + 1);
            insertionOrder.add(key);
        }
        for (long key = 0; key < 160; key += 3) {
            if (!Long.valueOf(key + 1).equals(HashStorage.remove(0, map, keys, key).value)) {
                throw new AssertionError("remove a colliding key " + key);
            }
            insertionOrder.remove(Long.valueOf(key));
        }
        for (long key = 0; key < 160; key += 6) {
            HashStorage.setLong(0, map, keys, key, key + 2);
            insertionOrder.add(key);
        }
        for (long key = 0; key < 160; key++) {
            boolean present = HashStorage.contains(0, map, keys, key);
            if (present != insertionOrder.contains(key)) throw new AssertionError("colliding key lookup " + key);
        }
        for (long hash = 0; hash < 4; hash++) {
            compared.clear();
            if (HashStorage.contains(0, map, keys, 160 + hash)) throw new AssertionError("absent colliding key");
            List<Long> expected = new ArrayList<>();
            for (long key : insertionOrder) {
                if (key % 4 == hash) expected.add(key);
            }
            if (!compared.equals(expected)) throw new AssertionError("collision comparison order " + hash);
        }
        HashStorage.Cursor cursor = HashStorage.cursor(0, map);
        for (long key : insertionOrder) {
            if (!cursor.next() || !Long.valueOf(key).equals(cursor.key)) throw new AssertionError("entry order " + key);
        }
        if (cursor.next()) throw new AssertionError("extra entry");
    }

    public static void main(String[] args) {
        for (int code=0;code<13;code++) {
            if (HashStorage.primitive(code)!=HashStorage.primitive(code)) throw new AssertionError("unstable primitive dictionary");
        }
        for (int code:new int[]{-1,13}) {
            try {HashStorage.primitive(code);throw new AssertionError("invalid dictionary code");}
            catch (ArrayIndexOutOfBoundsException expected) {}
        }
        Random random=new Random(0x417c8e30L);
        for (int n=0;n<1500;n++) {
            long value=random.nextLong();
            byte[] full=ByteBuffer.allocate(8).putLong(value).array();
            for (int width=0;width<4;width++) {
                int bytes=1<<width;
                byte[] encoded=java.util.Arrays.copyOfRange(full,8-bytes,8);
                check(width,value,encoded);check(width+4,value,encoded);
            }
            long low=random.nextLong();
            byte[] wide=ByteBuffer.allocate(16).putLong(value).putLong(low).array();
            check(11,new WideInteger(value,low),wide);check(12,new WideInteger(value,low),wide);
            int cp=random.nextInt(0x110000);
            if (cp>=0xd800 && cp<=0xdfff) cp=0x1f600;
            check(8,(long)cp,ByteBuffer.allocate(4).putInt(cp).array());
            String text="aé\0"+new String(Character.toChars(cp))+"😀";
            check(10,text,text.getBytes(StandardCharsets.UTF_8));
        }
        check(9,true,new byte[]{1});check(9,false,new byte[]{0});
        final int[] calls={0,0};
        HashStorage.Ops collisions=new HashStorage.Ops() {
            public long hash(Object key) {calls[0]++;return 1;}
            public boolean equal(Object stored,Object query) {calls[1]++;return stored.equals(query);}
        };
        long original=HashStorage.create(4);
        Object alias=new Object();
        HashStorage.set(original,collisions,1L,alias);HashStorage.set(original,collisions,2L,42L);
        int hashes=calls[0],equalities=calls[1];
        long copy=HashStorage.cloneMap(original);
        if (calls[0]!=hashes || calls[1]!=equalities) throw new AssertionError("clone redispatched Hash/Eq");
        if (HashStorage.get(copy,collisions,1L).value!=alias) throw new AssertionError("clone lost payload identity");
        HashStorage.set(copy,collisions,2L,44L);
        if (!HashStorage.get(original,collisions,2L).value.equals(42L)) throw new AssertionError("clone shares entry storage");
        HashStorage.Cursor cursor=HashStorage.cursor(original);
        if (!cursor.next() || !cursor.key.equals(1L)) throw new AssertionError("entry order");
        HashStorage.set(original,collisions,2L,45L);
        if (!cursor.next() || !cursor.value.equals(45L) || cursor.next()) throw new AssertionError("live traversal values");
        HashStorage.clear(copy);
        if (HashStorage.size(copy)!=0 || HashStorage.size(original)!=2) throw new AssertionError("clear aliases");
        long large=HashStorage.create(0);
        HashStorage.Ops words=HashStorage.primitive(3);
        for (long i=0;i<128;i++) HashStorage.setLong(large,null,words,i,3*i);
        long duplicated=HashStorage.cloneMap(large);
        for (long i=0;i<128;i++) {
            if (!HashStorage.get(duplicated,words,i).value.equals(3*i)) throw new AssertionError("large clone");
        }
        for (long i=0;i<128;i+=2) {
            if (!HashStorage.remove(large,words,i).value.equals(3*i)) throw new AssertionError("large remove");
        }
        for (long i=0;i<128;i++) {
            if (HashStorage.contains(large,words,i)!=(i%2==1)) throw new AssertionError("hash index after removal");
        }
        HashStorage.clear(large);
        for (long i=0;i<4;i++) HashStorage.setLong(large,null,words,i,i+1);
        if (HashStorage.size(large)!=4 || HashStorage.size(duplicated)!=128) throw new AssertionError("large clear/reuse");
        checkCollisionIndex();
        System.out.println("hash oracle passed "+checks+" encodings");
    }
}
