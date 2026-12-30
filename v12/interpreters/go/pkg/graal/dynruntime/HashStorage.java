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
    /** What getValue and removeValue answer for an absent key. */
    public static final Object MISSING = new Object();
    private static Lookup lookup(Object value) {return new Lookup(value!=MISSING,value==MISSING?null:value);}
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
        // The private index can use a reversible word for flat keys, the
        // first bytes of a short String (see indexTail) and the JVM's cached
        // hash for others. Ops.hash keeps the kernel encoding.
        long indexHash(Object key) {
            if (code<9) return (Long)key;
            if (code==9) return (Boolean)key?1:0;
            if (code==10) {
                String text=(String)key;
                if (StringStorage.shortTail(text)!=0) return StringStorage.shortHead(text);
                return ((long)text.length()<<32)^(text.hashCode()&0xffffffffL);
            }
            WideInteger value=(WideInteger)key;
            return value.high*0x9e3779b97f4a7c15L^value.low;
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
    private static long indexHash(Ops ops,Object key) {
        return ops instanceof Primitive primitive ? primitive.indexHash(key) : ops.hash(key);
    }
    /**
     * The second word of a String key's index hash. A nonzero tail and the
     * first word are together the whole text, so equal words mean equal keys
     * and a lookup never reads the stored String; with 0 it compares texts.
     */
    private static long indexTail(Object key) {return StringStorage.shortTail((String)key);}
    public static Ops missing(String type) {
        return new Ops() {
            public long hash(Object key) {throw failure("HashMap key type "+type+" does not implement Hash.hash");}
            public boolean equal(Object stored,Object query) {return missingEquality(type);}
        };
    }
    public static boolean missingEquality(String type) {throw failure("HashMap key type "+type+" does not implement Eq.eq");}
    private static final Object[] NO_REFS=new Object[0];
    private static final long[] NO_NUMS=new long[0];
    /** How a map stores its values: as objects, or unboxed as words. */
    private static final int UNSET=-1, REF=0, LONG=1, FLOAT=2, DOUBLE=3, BOOL=4;
    private static Object boxWord(int mode,long word) {
        return switch (mode) {
            case LONG -> word;
            case FLOAT -> Float.intBitsToFloat((int)word);
            case DOUBLE -> Double.longBitsToDouble(word);
            case BOOL -> word!=0;
            default -> null;
        };
    }
    /** An entry of a map whose keys need Eq: one object, so its hash, key and value share cache lines. */
    private static final class Entry {
        Ops ops;
        Object key;
        final long hash;
        final long seq;
        Entry nextInBucket;
        Object value;
        long word;
        int valueKind;
        int index;
        boolean removed;
        Entry(Ops ops,Object key,long hash,long seq,int index) {
            this.ops=ops;this.key=key;this.hash=hash;this.seq=seq;this.index=index;
        }
        Object boxed() {return valueKind==REF?value:boxWord(valueKind,word);}
    }
    private static final Entry[] NO_ENTRIES=new Entry[0];
    /** Marks a removed flat entry in its sequence word, which keeps the number for cursors. */
    private static final long REMOVED=Long.MIN_VALUE;
    /**
     * Entries live in insertion order, each with a sequence number that grows
     * with every entry the map adds and lets a cursor find its place again
     * after compaction. Removal leaves a hole, so it costs O(1); holes are
     * compacted away once they outnumber the live entries or fill a quarter
     * of a full array. A map stores its entries one of two ways, chosen by its
     * first key:
     *
     * Flat (integer, char and bool keys, which are their own hash, so the
     * key is rebuilt from it): entry i has three words from nums[3i]: its
     * hash, its value (while every value is an unboxed word of one kind) and
     * its sequence number, with the sign bit set once removed; boxed values
     * live in refs[i]. Once a map has more than 8 entries, an
     * open-addressing index (linear probing, at most three quarters full)
     * holds two ints per slot: the low 32 bits of the entry's mixed hash and
     * its index + 1 (0 marks an empty slot). A slot is 8 bytes, so the index
     * of a large map stays a few times smaller than its entries; a probe
     * reads the entry only when the stored bits match. Backward-shift
     * deletion keeps probe runs free of tombstones. A key with another Ops
     * turns the map into the entry layout.
     *
     * String keys are flat too, with a fourth word per entry, the key's
     * indexTail, and the Strings themselves in keys[i]. A lookup of a short
     * key touches only the index and the entry's words, which stay packed
     * together: a map of Strings behind objects misses the cache for each of
     * the entry, the String and its bytes.
     *
     * Entries (all other keys): one Entry object per entry, chained in hash
     * buckets once there are more than 8, in insertion order within a
     * bucket, so equal-hash keys are compared in insertion order. The entry
     * keeps hash, key and value together, near the key object itself.
     */
    public static final class Data {
        final long handle;
        private volatile long exposedHandle;
        int size;
        int live;
        long nextSeq;
        /** Bumped by every structural change, so a lookup notices an Eq callback that changed the map. */
        int mods;
        /** The capacity to allocate when the first entry decides the layout. */
        int capacityHint;
        /** True once the map uses Entry objects; false while flat or empty. */
        boolean entryMode;
        // Flat layout.
        long[] nums=NO_NUMS;
        /** Words per entry in nums: 4 for String keys, else 3. */
        int stride=3;
        /** The keys of a flat map of Strings, else null. */
        Object[] keys;
        /** Boxed values, allocated once the map holds a value that is not a word of its kind. */
        Object[] refs=NO_REFS;
        int[] slots;
        int mask;
        int mode=UNSET;
        /** The Ops of every flat entry, or null while the map has no entries. */
        Ops only;
        boolean boolKeys;
        /** The index slot of the flat entry last found or added, or -1. */
        int found=-1;
        // Entry layout.
        Entry[] entries=NO_ENTRIES;
        Entry[] bucketHeads;
        Entry[] bucketTails;
        Data(long handle,int capacity) {this.handle=handle;capacityHint=capacity;}
        private int capacity() {return nums.length/stride;}
        /** The entry index of key, or -1. */
        int find(Ops ops,Object key,long hash) {
            // The Ops are constant where a lookup is compiled, which leaves
            // one of the two small enough to inline.
            if (ops==STRING_KEYS && keys!=null) return findText(key,hash);
            return findOther(ops,key,hash);
        }
        private int findOther(Ops ops,Object key,long hash) {
            if (entryMode) return findEntry(ops,key,hash);
            found=-1;
            if (ops!=only) return -1;
            int[] table=slots;
            long[] n=nums;
            if (table==null) {
                for (int i=0,count=size;i<count;i++) if (n[3*i]==hash && n[3*i+2]>=0) return i;
                return -1;
            }
            int code=slotCode(hash),m=mask;
            for (int slot=code&m;;slot=(slot+1)&m) {
                int ref=table[2*slot+1];
                if (ref==0) return -1;
                if (table[2*slot]==code && n[3*(ref-1)]==hash) {found=slot;return ref-1;}
            }
        }
        /** find in a flat map of Strings. */
        private int findText(Object key,long hash) {
            long tail=indexTail(key);
            int[] table=slots;
            if (table==null) return scanText(key,hash,tail);
            long[] n=nums;
            found=-1;
            int code=slotCode(hash,tail),m=mask;
            for (int slot=code&m;;slot=(slot+1)&m) {
                int ref=table[2*slot+1];
                if (ref==0) return -1;
                if (table[2*slot]!=code) continue;
                int at=4*(ref-1);
                if (n[at]==hash && n[at+3]==tail && (tail!=0 || keys[ref-1].equals(key))) {found=slot;return ref-1;}
            }
        }
        private int scanText(Object key,long hash,long tail) {
            long[] n=nums;
            for (int i=0,count=size;i<count;i++) {
                if (n[4*i]==hash && n[4*i+3]==tail && n[4*i+2]>=0 && (tail!=0 || keys[i].equals(key))) return i;
            }
            return -1;
        }
        private int findEntry(Ops ops,Object key,long hash) {
            Entry[] heads=bucketHeads;
            if (heads==null) {
                for (int i=0;i<size;i++) {
                    Entry entry=entries[i];
                    if (!entry.removed && entry.hash==hash && entry.ops==ops && ops.equal(entry.key,key)) return entry.removed?-1:entry.index;
                }
                return -1;
            }
            for (Entry entry=heads[hashSlot(hash,heads.length-1)];entry!=null;entry=entry.nextInBucket) {
                // An Eq callback may remove the entry it is comparing.
                if (entry.hash==hash && entry.ops==ops && ops.equal(entry.key,key)) return entry.removed?-1:entry.index;
            }
            return -1;
        }
        int write(Ops ops,Object key) {
            long hash=indexHash(ops,key);int existing=find(ops,key,hash);
            return existing<0?append(ops,key,hash):existing;
        }
        int append(Ops ops,Object key,long hash) {
            if (size==0 && live==0) {
                entryMode=!(ops instanceof Primitive primitive && primitive.code<=10);
                only=entryMode?null:ops;
                boolKeys=!entryMode && ((Primitive)ops).code==9;
                if (entryMode) {
                    if (entries.length<capacityHint) entries=new Entry[capacityHint];
                    if (capacityHint>8 && bucketHeads==null) newBuckets(bucketCapacity(capacityHint));
                } else {
                    boolean text=ops==STRING_KEYS;
                    stride=text?4:3;
                    if (capacity()<capacityHint) nums=new long[sized(capacityHint,stride)];
                    keys=text?new Object[capacity()]:null;
                    if (capacityHint>8 && slots==null) newIndex(indexCapacity(capacityHint));
                }
            } else if (!entryMode && ops!=only) {
                toEntries();
            }
            return entryMode?appendEntry(ops,key,hash):appendFlat(key,hash);
        }
        private int appendFlat(Object key,long hash) {
            if (size==capacity()) makeRoom();
            int index=size++;
            long[] n=nums;
            n[stride*index]=hash;n[stride*index+1]=0;n[stride*index+2]=nextSeq++;
            if (mode==REF) refs[index]=null;
            if (keys!=null) {keys[index]=key;n[stride*index+3]=indexTail(key);}
            live++;mods++;
            found=-1;
            if (slots==null) {
                if (size>8) newIndex(indexCapacity(size));
            } else {
                if (4L*live>3L*(mask+1)) growIndex();
                found=insertSlot(index);
            }
            return index;
        }
        private int appendEntry(Ops ops,Object key,long hash) {
            if (size==entries.length) {
                if (size>0 && size-live>=size/4) compactEntries(Math.max(8,entries.length));
                else entries=Arrays.copyOf(entries,Math.max(8,size+Math.max(1,size/2)));
            }
            if (bucketHeads==null) {
                if (size==8) newBuckets(16);
            } else if (live+1>bucketHeads.length-bucketHeads.length/4) {
                newBuckets(sized(bucketHeads.length,2));
            }
            Entry entry=new Entry(ops,key,hash,nextSeq++,size);
            entries[size++]=entry;live++;mods++;
            if (bucketHeads!=null) linkEntry(entry);
            return entry.index;
        }
        private static int bucketCapacity(int entries) {
            int capacity=16;
            while (capacity-capacity/4<entries) capacity=sized(capacity,2);
            return capacity;
        }
        /** Turns a flat map into the entry layout: a key with another Ops arrived. */
        private void toEntries() {
            Entry[] converted=new Entry[Math.max(8,capacity())];
            for (int i=0;i<size;i++) {
                Entry entry=new Entry(only,null,nums[stride*i],seqAt(i),i);
                if (nums[stride*i+2]<0) entry.removed=true;
                else {
                    entry.key=keyAt(i);
                    if (mode==REF) entry.value=refs[i];
                    else if (mode!=UNSET) {entry.word=nums[stride*i+1];entry.valueKind=mode;}
                }
                converted[i]=entry;
            }
            entries=converted;entryMode=true;
            refs=NO_REFS;nums=NO_NUMS;keys=null;stride=3;slots=null;only=null;mode=UNSET;found=-1;boolKeys=false;
            bucketHeads=null;bucketTails=null;
            if (size>8) newBuckets(bucketCapacity(live));
            mods++;
        }
        private void makeRoom() {
            int capacity=capacity();
            if (size>0 && size-live>=size/4) resize(Math.max(8,capacity),true);
            else resize(Math.max(8,size+Math.max(1,size/2)),false);
        }
        /** Copies the flat entries into arrays of capacity, dropping the holes when compact is set. */
        private void resize(int capacity,boolean compact) {
            if (!compact) {
                nums=Arrays.copyOf(nums,sized(capacity,stride));
                if (keys!=null) keys=Arrays.copyOf(keys,capacity);
                if (mode==REF) refs=Arrays.copyOf(refs,capacity);
                return;
            }
            long[] n=new long[sized(capacity,stride)];
            Object[] k=keys==null?null:new Object[capacity];
            Object[] r=mode==REF?new Object[capacity]:NO_REFS;
            int next=0;
            for (int i=0;i<size;i++) {
                if (nums[stride*i+2]<0) continue;
                System.arraycopy(nums,stride*i,n,stride*next,stride);
                if (k!=null) k[next]=keys[i];
                if (mode==REF) r[next]=refs[i];
                next++;
            }
            nums=n;refs=r;keys=k;size=next;mods++;
            if (slots!=null) newIndex(indexCapacity(live));
        }
        private void compactEntries(int capacity) {
            Entry[] packed=new Entry[capacity];
            int next=0;
            for (int i=0;i<size;i++) {
                Entry entry=entries[i];
                if (entry.removed) continue;
                entry.index=next;
                packed[next++]=entry;
            }
            entries=packed;size=next;mods++;
        }
        private static int indexCapacity(int entries) {
            int capacity=16;
            while (3L*capacity<4L*entries) capacity=sized(capacity,2);
            return capacity;
        }
        private void newIndex(int capacity) {
            slots=new int[sized(capacity,2)];
            mask=capacity-1;
            for (int i=0;i<size;i++) if (nums[stride*i+2]>=0) insertSlot(i);
            found=-1;
        }
        /**
         * Doubles the index from its own slots, in slot order: each moves to
         * s or s + capacity, so the writes run in two sequential streams and
         * no entry is read. No Eq implementation of the program compares flat
         * keys, so the order of insertion does not matter.
         */
        private void growIndex() {
            int[] old=slots;
            int capacity=sized(mask+1,2),m=capacity-1;
            int[] table=new int[sized(capacity,2)];
            for (int s=0;s<old.length;s+=2) {
                int ref=old[s+1];
                if (ref==0) continue;
                int code=old[s],slot=code&m;
                while (table[2*slot+1]!=0) slot=(slot+1)&m;
                table[2*slot]=code;table[2*slot+1]=ref;
            }
            slots=table;mask=m;found=-1;
        }
        private int slotCodeAt(int index) {
            int at=stride*index;
            return slotCode(nums[at],keys==null?0:nums[at+3]);
        }
        private int insertSlot(int index) {
            int[] table=slots;int m=mask;
            int code=slotCodeAt(index),slot=code&m;
            while (table[2*slot+1]!=0) slot=(slot+1)&m;
            table[2*slot]=code;table[2*slot+1]=index+1;
            return slot;
        }
        private int slotOf(int index) {
            int[] table=slots;int m=mask;
            int slot=slotCodeAt(index)&m;
            while (table[2*slot+1]!=index+1) slot=(slot+1)&m;
            return slot;
        }
        private int foundSlot(int index) {
            int slot=found;
            return slot>=0 && slots[2*slot+1]==index+1?slot:slotOf(index);
        }
        // Keep iteration and comparisons of equal-hash keys in insertion order.
        private void newBuckets(int capacity) {
            bucketHeads=new Entry[capacity];
            bucketTails=new Entry[capacity];
            for (int i=0;i<size;i++) if (!entries[i].removed) linkEntry(entries[i]);
        }
        private void linkEntry(Entry entry) {
            int slot=hashSlot(entry.hash,bucketHeads.length-1);
            Entry tail=bucketTails[slot];
            if (tail==null) bucketHeads[slot]=entry;
            else tail.nextInBucket=entry;
            bucketTails[slot]=entry;
            entry.nextInBucket=null;
        }
        private void unlinkEntry(Entry entry) {
            if (bucketHeads==null) return;
            int slot=hashSlot(entry.hash,bucketHeads.length-1);
            Entry previous=null;
            for (Entry current=bucketHeads[slot];current!=entry;current=current.nextInBucket) previous=current;
            if (previous==null) bucketHeads[slot]=entry.nextInBucket;
            else previous.nextInBucket=entry.nextInBucket;
            if (bucketTails[slot]==entry) bucketTails[slot]=previous;
            entry.nextInBucket=null;
        }
        void setRef(int index,Object value) {
            if (entryMode) {Entry entry=entries[index];entry.value=value;entry.valueKind=REF;return;}
            if (mode!=REF) toRefs();
            refs[index]=value;
        }
        void setWord(int index,int kind,long word) {
            if (!entryMode && mode==kind) nums[stride*index+1]=word;
            else convertWord(index,kind,word);
        }
        private void convertWord(int index,int kind,long word) {
            if (entryMode) {Entry entry=entries[index];entry.value=null;entry.word=word;entry.valueKind=kind;return;}
            if (mode!=kind) {
                if (mode!=UNSET) {
                    toRefs();
                    refs[index]=boxWord(kind,word);
                    return;
                }
                mode=kind;
            }
            nums[stride*index+1]=word;
        }
        /** Values of more than one kind: box every word value into refs. */
        private void toRefs() {
            if (mode==REF) return;
            Object[] r=new Object[capacity()];
            if (mode!=UNSET) {
                for (int i=0;i<size;i++) if (nums[stride*i+2]>=0) r[i]=boxWord(mode,nums[stride*i+1]);
            }
            refs=r;mode=REF;
        }
        Object value(int index) {
            if (entryMode) return entries[index].boxed();
            return mode==REF?refs[index]:boxWord(mode,nums[stride*index+1]);
        }
        /** True when every value is a word of this kind in nums. */
        boolean holdsWords(int kind) {return !entryMode && mode==kind;}
        long wordAt(int index) {return nums[stride*index+1];}
        boolean isHole(int index) {return entryMode?entries[index].removed:nums[stride*index+2]<0;}
        Object keyAt(int index) {
            if (entryMode) return entries[index].key;
            if (keys!=null) return keys[index];
            long hash=nums[stride*index];
            return boolKeys?(Object)(hash!=0):(Object)hash;
        }
        long seqAt(int index) {return entryMode?entries[index].seq:nums[stride*index+2]&~REMOVED;}
        void removeAt(int index) {
            if (entryMode) {
                Entry entry=entries[index];
                unlinkEntry(entry);
                entry.removed=true;entry.key=null;entry.value=null;
            } else {
                if (slots!=null) deleteSlot(foundSlot(index));
                nums[stride*index+2]|=REMOVED;
                if (mode==REF) refs[index]=null;
                if (keys!=null) keys[index]=null;
            }
            live--;mods++;found=-1;
            while (size>0 && isHole(size-1)) {
                size--;
                if (entryMode) entries[size]=null;
            }
            if (size==0) {
                capacityHint=Math.max(capacityHint,Math.max(capacity(),entries.length));
                only=null;mode=UNSET;entryMode=false;boolKeys=false;refs=NO_REFS;keys=null;
                bucketHeads=null;bucketTails=null;slots=null;
            } else if (size-live>8 && size-live>live) {
                int capacity=Math.max(8,live+Math.max(1,live/2));
                if (entryMode) compactEntries(capacity); else resize(capacity,true);
            }
        }
        private void deleteSlot(int hole) {
            int[] table=slots;int m=mask;
            // Backward-shift deletion keeps every probe run free of holes.
            for (int next=(hole+1)&m;table[2*next+1]!=0;next=(next+1)&m) {
                int home=table[2*next]&m;
                if (((next-home)&m)>=((next-hole)&m)) {
                    table[2*hole]=table[2*next];table[2*hole+1]=table[2*next+1];
                    hole=next;
                }
            }
            table[2*hole]=0;table[2*hole+1]=0;
        }
        void clear() {
            capacityHint=Math.max(capacityHint,Math.max(capacity(),entries.length));
            refs=NO_REFS;nums=NO_NUMS;keys=null;entries=NO_ENTRIES;
            slots=null;bucketHeads=null;bucketTails=null;
            size=0;live=0;mods++;found=-1;
            mode=UNSET;only=null;entryMode=false;boolKeys=false;
        }
        Data copy(long handle) {
            Data target=new Data(handle,0);
            target.size=size;target.live=live;target.nextSeq=nextSeq;target.capacityHint=capacityHint;
            target.entryMode=entryMode;
            if (entryMode) {
                Entry[] copied=new Entry[Math.max(size,1)];
                for (int i=0;i<size;i++) {
                    Entry entry=entries[i];
                    Entry twin=new Entry(entry.ops,entry.key,entry.hash,entry.seq,i);
                    twin.value=entry.value;twin.word=entry.word;twin.valueKind=entry.valueKind;twin.removed=entry.removed;
                    copied[i]=twin;
                }
                target.entries=copied;
                if (bucketHeads!=null) target.newBuckets(bucketHeads.length);
                return target;
            }
            if (size>0) {
                target.nums=Arrays.copyOf(nums,stride*size);
                if (keys!=null) target.keys=Arrays.copyOf(keys,size);
                if (mode==REF) target.refs=Arrays.copyOf(refs,size);
            }
            target.stride=stride;
            if (slots!=null) {target.slots=slots.clone();target.mask=mask;}
            target.mode=mode;target.only=only;target.boolKeys=boolKeys;
            return target;
        }
        /**
         * The index of the first live entry, at or after the cursor position
         * `slot`, whose sequence number is above `after` and below `limit`;
         * -1 when there is none. `after` is the sequence number of the entry
         * the cursor visited last (-1 at the start), so the position is
         * looked up again when compaction has moved the entries.
         */
        int nextSlot(int slot,long after,long limit) {
            int count=size;
            if (slot>0?slot>count || seqAt(slot-1)!=after:after>=0) slot=firstAfter(after);
            for (;slot<count;slot++) {
                if (seqAt(slot)>=limit) return -1;
                if (!isHole(slot)) return slot;
            }
            return -1;
        }
        private int firstAfter(long after) {
            int low=0,high=size;
            while (low<high) {
                int middle=(low+high)>>>1;
                if (seqAt(middle)<=after) low=middle+1; else high=middle;
            }
            return low;
        }
    }
    /** The low 32 bits of the mixed hash: a flat index slot's tag, and its home slot under the mask. */
    private static int slotCode(long hash) {
        hash = (hash ^ (hash >>> 33)) * 0xff51afd7ed558ccdL;
        hash = (hash ^ (hash >>> 33)) * 0xc4ceb9fe1a85ec53L;
        return (int) (hash ^ (hash >>> 33));
    }
    /** slotCode of a flat entry with a tail word (0 for keys that have none). */
    private static int slotCode(long hash,long tail) {return slotCode(hash^tail*0x9e3779b97f4a7c15L);}
    private static int hashSlot(long hash, int mask) {return slotCode(hash)&mask;}
    private static final AtomicLong NEXT=new AtomicLong();
    private static final ConcurrentHashMap<Long,Data> STORE=new ConcurrentHashMap<>();
    public static long create(long capacity) {
        checkCapacity(capacity);
        long handle=NEXT.incrementAndGet(); STORE.put(handle,new Data(handle,(int)capacity)); return handle;
    }
    /** No registry root is needed until Able exposes the integer handle. */
    public static Data createOwned(long capacity) {
        checkCapacity(capacity);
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
        Data data=data(handle,cached);data.setRef(data.write(ops,key),value);
    }
    public static void setLong(long handle,Data cached,Ops ops,Object key,long value) {
        Data data=data(handle,cached);data.setWord(data.write(ops,key),LONG,value);
    }
    public static void setFloat(long handle,Data cached,Ops ops,Object key,float value) {
        Data data=data(handle,cached);data.setWord(data.write(ops,key),FLOAT,Float.floatToRawIntBits(value));
    }
    public static void setDouble(long handle,Data cached,Ops ops,Object key,double value) {
        Data data=data(handle,cached);data.setWord(data.write(ops,key),DOUBLE,Double.doubleToRawLongBits(value));
    }
    public static void setBool(long handle,Data cached,Ops ops,Object key,boolean value) {
        Data data=data(handle,cached);data.setWord(data.write(ops,key),BOOL,value?1:0);
    }
    /** WideInteger is immutable, so the map keeps the value itself. */
    public static void setWide(long handle,Data cached,Ops ops,Object key,WideInteger value) {
        Data data=data(handle,cached);data.setRef(data.write(ops,key),value);
    }
    public static Lookup get(long handle,Ops ops,Object key) {
        return get(handle,null,ops,key);
    }
    public static Lookup get(long handle,Data cached,Ops ops,Object key) {return lookup(getValue(handle,cached,ops,key));}
    public static Object getValue(long handle,Data cached,Ops ops,Object key) {
        Data data=data(handle,cached);int index=data.find(ops,key,indexHash(ops,key));
        return index<0?MISSING:data.value(index);
    }
    /**
     * A lookup in steps, for values that are JVM primitives: the map of a
     * handle, the entry's index or -1, then its value, never boxed.
     */
    public static Data require(long handle,Data cached) {return data(handle,cached);}
    public static int locate(Data data,Ops ops,Object key) {return data.find(ops,key,indexHash(ops,key));}
    public static long longAt(Data data,int index) {
        return data.holdsWords(LONG)?data.wordAt(index):(Long)data.value(index);
    }
    public static float floatAt(Data data,int index) {
        return data.holdsWords(FLOAT)?Float.intBitsToFloat((int)data.wordAt(index)):(Float)data.value(index);
    }
    public static double doubleAt(Data data,int index) {
        return data.holdsWords(DOUBLE)?Double.longBitsToDouble(data.wordAt(index)):(Double)data.value(index);
    }
    public static boolean boolAt(Data data,int index) {
        return data.holdsWords(BOOL)?data.wordAt(index)!=0:(Boolean)data.value(index);
    }
    public static boolean contains(long handle,Ops ops,Object key) {return contains(handle,null,ops,key);}
    public static boolean contains(long handle,Data cached,Ops ops,Object key) {
        Data data=data(handle,cached);return data.find(ops,key,indexHash(ops,key))>=0;
    }
    public static Lookup remove(long handle,Ops ops,Object key) {
        return remove(handle,null,ops,key);
    }
    public static Lookup remove(long handle,Data cached,Ops ops,Object key) {return lookup(removeValue(handle,cached,ops,key));}
    public static Object removeValue(long handle,Data cached,Ops ops,Object key) {
        Data data=data(handle,cached);int index=data.find(ops,key,indexHash(ops,key));
        if (index<0) return MISSING;
        Object value=data.value(index);
        data.removeAt(index);
        return value;
    }
    public static long size(long handle) {return size(handle,null);}
    public static long size(long handle,Data cached) {return data(handle,cached).live;}
    public static void clear(long handle) {clear(handle,null);}
    public static void clear(long handle,Data cached) {data(handle,cached).clear();}
    /** Copies the entries and the index as they are: no Hash or Eq call. O(n). */
    public static long cloneMap(long handle) {
        return cloneMap(handle,null);
    }
    public static long cloneMap(long handle,Data cached) {
        long copy=NEXT.incrementAndGet();
        STORE.put(copy,data(handle,cached).copy(copy));
        return copy;
    }
    public static Data cloneOwned(long handle,Data cached) {
        return data(handle,cached).copy(0);
    }
    /** The sequence number the next entry added will get: a cursor's limit. */
    public static long stamp(long handle,Data cached) {
        return data(handle,cached).nextSeq;
    }
    /** See Data.nextSlot. Able integers arrive as longs. */
    public static long nextSlot(long handle,Data cached,long slot,long after,long limit) {
        Data data=data(handle,cached);
        return slot<0 || slot>Integer.MAX_VALUE?-1:data.nextSlot((int)slot,after,limit);
    }
    private static int checkedSlot(Data data,long slot) {
        if (slot<0 || slot>=data.size || data.isHole((int)slot)) throw failure("hash map slot "+slot+" holds no entry");
        return (int)slot;
    }
    public static long slotSeq(long handle,Data cached,long slot) {
        Data data=data(handle,cached);return data.seqAt(checkedSlot(data,slot));
    }
    public static Object slotKey(long handle,Data cached,long slot) {
        Data data=data(handle,cached);return data.keyAt(checkedSlot(data,slot));
    }
    public static Object slotValue(long handle,Data cached,long slot) {
        Data data=data(handle,cached);return data.value(checkedSlot(data,slot));
    }
    /**
     * Visits the entries present when it starts, in insertion order, each
     * once, skipping those removed before it reaches them; a value changed
     * first is seen changed.
     */
    public static final class Cursor {
        final Data data;
        final long limit;
        int slot;
        long after=-1;
        int found=-1;
        Cursor(Data data) {this.data=data;limit=data.nextSeq;}
        public boolean next() {
            Data data=this.data;
            int found=data.nextSlot(slot,after,limit);
            if (found<0) return false;
            this.found=found;slot=found+1;after=data.seqAt(found);
            return true;
        }
        /**
         * The key and value of the entry next() found, read when asked:
         * boxes a caller unboxes at once never reach the heap.
         */
        public Object key() {return data.keyAt(found);}
        public Object value() {return data.value(found);}
    }
    public static Cursor cursor(long handle) {return new Cursor(data(handle));}
    public static Cursor cursor(long handle,Data cached) {return new Cursor(data(handle,cached));}
    private static void checkCapacity(long capacity) {
        if (capacity<0) throw failure("capacity must be a non-negative integer");
        if (capacity>Sizes.LIMIT) throw failure(Sizes.arrayMessage(capacity));
    }
    /** The length of an array of `count` groups of `each` slots. */
    private static int sized(int count,int each) {
        long length=(long)count*each;
        if (length>Sizes.LIMIT) throw failure(Sizes.arrayMessage(length));
        return (int)length;
    }
    private static KernelFailure failure(String message) {return new KernelFailure("HashMapError",message);}
}
