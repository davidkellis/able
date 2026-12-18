package able.prog;

import java.util.Arrays;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicLong;

/** Opaque kernel handles. Able nominal wrappers retain their ordinary fields. */
public final class HashStorage {
    private HashStorage() {}
    public interface Ops {
        long hash(Object key);
        boolean equal(Object stored, Object query);
    }
    public static final class Lookup {
        public final boolean found;
        public final Object value;
        Lookup(boolean found, Object value) {this.found=found; this.value=value;}
    }
    private static final Lookup MISSING = new Lookup(false,null);
    private static final long OFFSET = 0xcbf29ce484222325L, PRIME = 0x100000001b3L;
    private static long word(long state, long value, int bytes) {
        for (int shift=(bytes-1)*8; shift>=0; shift-=8)
            state=(state^((value>>>shift)&255))*PRIME;
        return state;
    }
    private static final class Primitive implements Ops {
        final int code;
        Primitive(int code) {this.code=code;}
        public long hash(Object key) {
            if (code<8) return word(OFFSET,(Long)key,1<<(code%4));
            if (code==8) return word(OFFSET,(Long)key,4);
            if (code==9) return word(OFFSET,(Boolean)key?1:0,1);
            if (code==10) {
                String text=(String)key;
                long state=OFFSET;
                for (int i=0;i<text.length();) {
                    int cp=text.codePointAt(i); i+=Character.charCount(cp);
                    if (cp<0x80) state=word(state,cp,1);
                    else if (cp<0x800) {
                        state=word(state,0xc0|(cp>>>6),1);
                        state=word(state,0x80|(cp&63),1);
                    } else if (cp<0x10000) {
                        state=word(state,0xe0|(cp>>>12),1);
                        state=word(state,0x80|((cp>>>6)&63),1);
                        state=word(state,0x80|(cp&63),1);
                    } else {
                        state=word(state,0xf0|(cp>>>18),1);
                        state=word(state,0x80|((cp>>>12)&63),1);
                        state=word(state,0x80|((cp>>>6)&63),1);
                        state=word(state,0x80|(cp&63),1);
                    }
                }
                return state;
            }
            WideInteger value=(WideInteger)key;
            return word(word(OFFSET,value.high,8),value.low,8);
        }
        public boolean equal(Object stored,Object query) {
            if (code<11) return stored.equals(query);
            WideInteger a=(WideInteger)stored,b=(WideInteger)query;
            return a.high==b.high && a.low==b.low;
        }
    }
    private static final Ops I8_KEYS=new Primitive(0);
    private static final Ops I16_KEYS=new Primitive(1);
    private static final Ops I32_KEYS=new Primitive(2);
    private static final Ops I64_KEYS=new Primitive(3);
    private static final Ops U8_KEYS=new Primitive(4);
    private static final Ops U16_KEYS=new Primitive(5);
    private static final Ops U32_KEYS=new Primitive(6);
    private static final Ops U64_KEYS=new Primitive(7);
    private static final Ops CHAR_KEYS=new Primitive(8);
    private static final Ops BOOL_KEYS=new Primitive(9);
    private static final Ops STRING_KEYS=new Primitive(10);
    private static final Ops I128_KEYS=new Primitive(11);
    private static final Ops U128_KEYS=new Primitive(12);
    private static final Ops[] PRIMITIVES={I8_KEYS,I16_KEYS,I32_KEYS,I64_KEYS,U8_KEYS,U16_KEYS,U32_KEYS,U64_KEYS,CHAR_KEYS,BOOL_KEYS,STRING_KEYS,I128_KEYS,U128_KEYS};
    public static Ops primitive(int code) {
        return switch (code) {
            case 0 -> I8_KEYS;
            case 1 -> I16_KEYS;
            case 2 -> I32_KEYS;
            case 3 -> I64_KEYS;
            case 4 -> U8_KEYS;
            case 5 -> U16_KEYS;
            case 6 -> U32_KEYS;
            case 7 -> U64_KEYS;
            case 8 -> CHAR_KEYS;
            case 9 -> BOOL_KEYS;
            case 10 -> STRING_KEYS;
            case 11 -> I128_KEYS;
            case 12 -> U128_KEYS;
            default -> PRIMITIVES[code];
        };
    }
    public static Ops missing(String type) {
        return new Ops() {
            public long hash(Object key) {throw failure("HashMap key type "+type+" does not implement Hash.hash");}
            public boolean equal(Object stored,Object query) {return missingEquality(type);}
        };
    }
    public static boolean missingEquality(String type) {throw failure("HashMap key type "+type+" does not implement Eq.eq");}
    private static final class Entry {
        final Ops ops;
        final Object key;
        final long hash;
        Entry nextInBucket;
        Object value;
        long word,high;
        int valueKind;
        int index;
        Entry(Ops ops,Object key,Object value,long hash,int index) {
            this.ops=ops;this.key=key;this.value=value;this.hash=hash;this.index=index;
        }
        Object boxed() {
            return switch(valueKind) {
                case 1 -> word;
                case 2 -> Float.intBitsToFloat((int)word);
                case 3 -> Double.longBitsToDouble(word);
                case 4 -> new WideInteger(high,word);
                default -> value;
            };
        }
        void copyValue(Entry other) {value=other.value;word=other.word;high=other.high;valueKind=other.valueKind;}
    }
    private static final Entry[] EMPTY_ENTRIES=new Entry[0];
    public static final class Data {
        final long handle;
        private volatile long exposedHandle;
        Entry[] bucketHeads;
        Entry[] bucketTails;
        // Entries in insertion order. A removal leaves a null slot, so it costs
        // O(1) instead of shifting the later entries; `size` counts used slots
        // and `live` the entries. Slots are compacted into a fresh array, so a
        // running cursor keeps the array it started with.
        Entry[] entries;
        int size;
        int live;
        Data(long handle,int capacity) {this.handle=handle;entries=capacity==0?EMPTY_ENTRIES:new Entry[capacity];}
        Entry find(Ops ops,Object key,long hash) {
            Entry[] heads = bucketHeads;
            if (heads == null) {
                for (int i=0;i<size;i++) {
                    Entry entry=entries[i];
                    if (entry!=null && entry.hash==hash && entry.ops==ops && ops.equal(entry.key,key)) return entry;
                }
                return null;
            }
            int slot = hashSlot(hash, heads.length - 1);
            for (Entry entry = heads[slot]; entry != null; entry = entry.nextInBucket) {
                if (entry.hash == hash && entry.ops == ops && ops.equal(entry.key, key)) return entry;
            }
            return null;
        }
        Entry append(Ops ops,Object key,Object value,long hash) {
            if (size==entries.length) {
                if (size-live>=size/4 && size>0) compact(Math.max(8,live+Math.max(1,live/2)));
                else entries=Arrays.copyOf(entries,Math.max(8,size+Math.max(1,size/2)));
            }
            if (bucketHeads == null) {
                if (size == 8) rebuildIndex(16);
            } else if (size == bucketHeads.length - bucketHeads.length / 4) {
                rebuildIndex(Math.multiplyExact(bucketHeads.length, 2));
            }
            Entry entry=new Entry(ops,key,value,hash,size);entries[size++]=entry;live++;
            if (bucketHeads != null) indexEntry(entry);
            return entry;
        }
        void delete(Entry entry) {
            removeFromIndex(entry);
            entries[entry.index]=null;
            live--;
            while (size>0 && entries[size-1]==null) size--;
            if (size-live>8 && size-live>live) compact(Math.max(8,live+Math.max(1,live/2)));
        }
        private void compact(int capacity) {
            Entry[] packed=new Entry[capacity];
            int next=0;
            for (int i=0;i<size;i++) {
                Entry entry=entries[i];
                if (entry==null) continue;
                entry.index=next;
                packed[next++]=entry;
            }
            entries=packed;
            size=next;
        }
        // Keep iteration and comparisons of equal-hash keys in insertion order.
        private void rebuildIndex(int capacity) {
            Entry[] heads = new Entry[capacity];
            Entry[] tails = new Entry[capacity];
            bucketHeads = heads;
            bucketTails = tails;
            for (int i = 0; i < size; i++) if (entries[i] != null) indexEntry(entries[i]);
        }
        private void indexEntry(Entry entry) {
            int slot = hashSlot(entry.hash, bucketHeads.length - 1);
            Entry tail = bucketTails[slot];
            if (tail == null) bucketHeads[slot] = entry;
            else tail.nextInBucket = entry;
            bucketTails[slot] = entry;
            entry.nextInBucket = null;
        }
        private void removeFromIndex(Entry entry) {
            if (bucketHeads == null) return;
            int slot = hashSlot(entry.hash, bucketHeads.length - 1);
            Entry previous = null;
            for (Entry current = bucketHeads[slot]; current != entry; current = current.nextInBucket) {
                previous = current;
            }
            if (previous == null) bucketHeads[slot] = entry.nextInBucket;
            else previous.nextInBucket = entry.nextInBucket;
            if (bucketTails[slot] == entry) bucketTails[slot] = previous;
            entry.nextInBucket = null;
        }
        Entry write(Ops ops,Object key) {
            long hash=ops.hash(key);Entry existing=find(ops,key,hash);
            return existing==null?append(ops,key,null,hash):existing;
        }
    }
    private static int hashSlot(long hash, int mask) {
        // Mix the full hash for indexing. Entries retain the original kernel Hash value.
        hash = (hash ^ (hash >>> 33)) * 0xff51afd7ed558ccdL;
        hash = (hash ^ (hash >>> 33)) * 0xc4ceb9fe1a85ec53L;
        return (int) (hash ^ (hash >>> 33)) & mask;
    }
    private static final AtomicLong NEXT=new AtomicLong();
    private static final ConcurrentHashMap<Long,Data> STORE=new ConcurrentHashMap<>();
    public static long create(long capacity) {
        if (capacity<0 || capacity>Integer.MAX_VALUE) throw failure("capacity must be a non-negative integer");
        long handle=NEXT.incrementAndGet(); STORE.put(handle,new Data(handle,(int)capacity)); return handle;
    }
    /** No registry root is needed until Able exposes the integer handle. */
    public static Data createOwned(long capacity) {
        if (capacity<0 || capacity>Integer.MAX_VALUE) throw failure("capacity must be a non-negative integer");
        return new Data(0,(int)capacity);
    }
    private static boolean matches(long handle,Data cached) {
        return cached!=null && (cached.handle==handle || cached.exposedHandle!=0 && cached.exposedHandle==handle);
    }
    public static long expose(long handle,Data cached) {
        if (handle!=0 || !matches(handle,cached)) return handle;
        long exposed=cached.exposedHandle;
        if (exposed!=0) return exposed;
        synchronized (cached) {
            exposed=cached.exposedHandle;
            if (exposed==0) {
                exposed=NEXT.incrementAndGet();
                STORE.put(exposed,cached);
                cached.exposedHandle=exposed;
            }
        }
        return exposed;
    }
    /** Cache probing never raises, so later source arguments still evaluate. */
    public static Data resolveCache(long handle,Data cached) {
        return matches(handle,cached)?cached:STORE.get(handle);
    }
    private static Data data(long handle,Data cached) {return matches(handle,cached)?cached:data(handle);}
    private static Data data(long handle) {
        Data value=STORE.get(handle);
        if (value==null) throw failure("hash map handle "+handle+" is not defined");
        return value;
    }
    public static void set(long handle,Ops ops,Object key,Object value) {
        set(handle,null,ops,key,value);
    }
    public static void set(long handle,Data cached,Ops ops,Object key,Object value) {
        Entry entry=data(handle,cached).write(ops,key);entry.value=value;entry.valueKind=0;
    }
    public static void setLong(long handle,Data cached,Ops ops,Object key,long value) {
        Entry entry=data(handle,cached).write(ops,key);entry.value=null;entry.word=value;entry.valueKind=1;
    }
    public static void setFloat(long handle,Data cached,Ops ops,Object key,float value) {
        Entry entry=data(handle,cached).write(ops,key);entry.value=null;entry.word=Float.floatToRawIntBits(value);entry.valueKind=2;
    }
    public static void setDouble(long handle,Data cached,Ops ops,Object key,double value) {
        Entry entry=data(handle,cached).write(ops,key);entry.value=null;entry.word=Double.doubleToRawLongBits(value);entry.valueKind=3;
    }
    public static void setWide(long handle,Data cached,Ops ops,Object key,WideInteger value) {
        Entry entry=data(handle,cached).write(ops,key);entry.value=null;entry.word=value.low;entry.high=value.high;entry.valueKind=4;
    }
    public static Lookup get(long handle,Ops ops,Object key) {
        return get(handle,null,ops,key);
    }
    public static Lookup get(long handle,Data cached,Ops ops,Object key) {
        Entry entry=data(handle,cached).find(ops,key,ops.hash(key));
        return entry==null?MISSING:new Lookup(true,entry.boxed());
    }
    public static boolean contains(long handle,Ops ops,Object key) {return contains(handle,null,ops,key);}
    public static boolean contains(long handle,Data cached,Ops ops,Object key) {return data(handle,cached).find(ops,key,ops.hash(key))!=null;}
    public static Lookup remove(long handle,Ops ops,Object key) {
        return remove(handle,null,ops,key);
    }
    public static Lookup remove(long handle,Data cached,Ops ops,Object key) {
        Data value=data(handle,cached);long hash=ops.hash(key);Entry entry=value.find(ops,key,hash);
        // A user equality callback may have removed this entry while looking it up.
        if (entry == null || entry.index >= value.size || value.entries[entry.index] != entry) return MISSING;
        value.delete(entry);
        return new Lookup(true,entry.boxed());
    }
    public static long size(long handle) {return size(handle,null);}
    public static long size(long handle,Data cached) {return data(handle,cached).live;}
    public static void clear(long handle) {clear(handle,null);}
    public static void clear(long handle,Data cached) {
        Data value = data(handle, cached);
        value.bucketHeads = null;
        value.bucketTails = null;
        value.entries = value.entries.length == 0 ? EMPTY_ENTRIES : new Entry[value.entries.length];
        value.size = 0;
        value.live = 0;
    }
    public static long cloneMap(long handle) {
        return cloneMap(handle,null);
    }
    public static long cloneMap(long handle,Data cached) {
        Data original=data(handle,cached);long copy=create(original.live);Data target=data(copy);
        for (int i=0;i<original.size;i++) {
            Entry entry=original.entries[i];
            if (entry!=null) target.append(entry.ops,entry.key,null,entry.hash).copyValue(entry);
        }
        return copy;
    }
    public static Data cloneOwned(long handle,Data cached) {
        Data original=data(handle,cached),target=createOwned(original.live);
        for (int i=0;i<original.size;i++) {
            Entry entry=original.entries[i];
            if (entry!=null) target.append(entry.ops,entry.key,null,entry.hash).copyValue(entry);
        }
        return target;
    }
    /** Like the Go kernel, retain the initial backing array and length; removed slots are skipped. */
    public static final class Cursor {
        final Entry[] entries;
        final int limit;
        int index;
        public Object key,value;
        Cursor(Data data) {entries=data.entries;limit=data.size;}
        public boolean next() {
            while (index<limit) {
                Entry entry=entries[index++];
                if (entry==null) continue;
                key=entry.key;value=entry.boxed();
                return true;
            }
            return false;
        }
    }
    public static Cursor cursor(long handle) {return new Cursor(data(handle));}
    public static Cursor cursor(long handle,Data cached) {return new Cursor(data(handle,cached));}
    private static KernelFailure failure(String message) {return new KernelFailure("HashMapError",message);}
}
