using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Numerics;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using able.net;

namespace able.prog {
    /**
     * The kernel's hash maps. Order, slots, cursors and the calls of a
     * program's Hash and Eq are those of HashStorage.java; the storage is that
     * of .NET: keys that are numbers or Strings are never objects.
     */
    [Effect("calls")] // of keys: their hash and eq
    public static class HashStorage {
        [Effect("calls")]
        public interface Ops { long hash(object key); bool equal(object stored, object query); }
        [Effect("none")]
        public sealed class Lookup {
            public readonly bool found; public readonly object value;
            internal Lookup(object answer) { found = answer != MISSING; value = found ? answer : null; }
        }
        /** What getValue and removeValue answer for an absent key. */
        public static readonly object MISSING = new();

        const ulong Offset = 0xcbf29ce484222325, Prime = 0x100000001b3;
        static ulong word(ulong state, ulong value, int bytes) {
            for (int shift = (bytes - 1) * 8; shift >= 0; shift -= 8) state = (state ^ ((value >> shift) & 255)) * Prime;
            return state;
        }
        const int Char = 8, Bool = 9, Text = 10;
        /** Keys of the language's own types: the integers from i8 (0) to u64 (7), char, bool, String, i128, u128. */
        internal sealed class Primitive(int code) : Ops {
            public readonly int code = code;
            public long hash(object key) {
                if (code < 8) return (long)word(Offset, (ulong)(long)key, 1 << (code % 4));
                if (code == Char) return (long)word(Offset, (ulong)(long)key, 4);
                if (code == Bool) return (long)word(Offset, (bool)key ? 1u : 0, 1);
                if (code == Text) { ulong state = Offset; foreach (byte b in ((Str)key).bytes) state = word(state, b, 1); return (long)state; }
                var wide = (WideInteger)key;
                return (long)word(word(Offset, (ulong)wide.high, 8), (ulong)wide.low, 8);
            }
            public bool equal(object stored, object query) => stored.Equals(query);
        }
        static readonly Primitive[] primitives = Array.ConvertAll([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12], code => new Primitive(code));
        static readonly Primitive longs = primitives[3], texts = primitives[Text];
        public static Ops primitive(int code) => primitives[code];

        sealed class Missing(Str type) : Ops {
            public long hash(object key) => throw failure("HashMap key type " + type + " does not implement Hash.hash");
            public bool equal(object stored, object query) => missingEquality(type);
        }
        public static Ops missing(Str type) => new Missing(type);
        public static bool missingEquality(Str type) => throw failure("HashMap key type " + type + " does not implement Eq.eq");

        /** A key as the index sees it: a number is its own hash; a short String is two words. */
        internal readonly ref struct Key(Primitive only, long hash, long tail, Str text) {
            public readonly Primitive only = only; public readonly long hash = hash, tail = tail; public readonly Str text = text;
        }
        static Key keyOf(Primitive only, long number) => new(only, number, 0, default);
        static Key keyOf(Primitive only, Str text) { words(text, out long hash, out long tail); return new(only, hash, tail, text); }
        static void words(Str text, out long hash, out long tail) {
            var bytes = text.bytes;
            if (bytes.Length > 15) { hash = (long)longHash(bytes); tail = 0; return; }
            head(bytes, out ulong first, out ulong rest);
            hash = (long)first; tail = (long)(rest | (ulong)(bytes.Length + 1) << 56);
        }
        /** The first eight bytes of at most 15, and the others. */
        static void head(ReadOnlySpan<byte> bytes, out ulong first, out ulong rest) {
            ref byte b = ref MemoryMarshal.GetReference(bytes);
            int n = bytes.Length;
            rest = 0;
            if (n >= 8) {
                first = Unsafe.ReadUnaligned<ulong>(ref b);
                if (n > 8) rest = Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref b, n - 8)) >> (128 - 8 * n);
            } else if (n >= 4) {
                first = Unsafe.ReadUnaligned<uint>(ref b) | (ulong)Unsafe.ReadUnaligned<uint>(ref Unsafe.Add(ref b, n - 4)) << (8 * (n - 4));
            } else if (n > 0) {
                first = b | (ulong)Unsafe.Add(ref b, n >> 1) << (8 * (n >> 1)) | (ulong)Unsafe.Add(ref b, n - 1) << (8 * (n - 1));
            } else first = 0;
        }
        static ulong longHash(ReadOnlySpan<byte> bytes) {
            ulong h = (ulong)bytes.Length * 0x9e3779b97f4a7c15;
            var words = MemoryMarshal.Cast<byte, ulong>(bytes);
            foreach (ulong w in words) h = BitOperations.RotateLeft((h ^ w) * 0xff51afd7ed558ccd, 31);
            ulong last = MemoryMarshal.Read<ulong>(bytes[^8..]);
            return h ^ last * 0xc4ceb9fe1a85ec53;
        }

        /** How a map stores its values: as objects, or unboxed as words. */
        const int Unset = -1, Ref = 0, Long = 1, Float = 2, Double = 3, Truth = 4;
        static object boxWord(int mode, long word) => mode switch {
            Long => word, Float => BitConverter.Int32BitsToSingle((int)word), Double => BitConverter.Int64BitsToDouble(word), Truth => word != 0, _ => null,
        };

        /** An entry of a map whose keys need the program's Eq. */
        sealed class Entry(Ops ops, object key, long hash, long seq, int index) {
            public readonly Ops ops = ops; public object key = key; public readonly long hash = hash, seq = seq;
            public Entry next; public object value; public long word; public int kind, index = index; public bool removed;
            public object boxed() => kind == Ref ? value : boxWord(kind, word);
        }
        /** All that looking up a key reads: each look may wait for the memory. */
        struct Flat { public long hash, tail, word; }
        /** Marks a removed flat entry in its sequence number. */
        const long Removed = long.MinValue;

        /**
         * Entries live in insertion order, each with a number that grows with
         * every entry and lets a cursor find its place after the holes of
         * removed ones were closed. Keys that are numbers or Strings are flat,
         * with an index of two ints a slot; others are objects in buckets.
         * HashStorage.java describes both.
         */
        [Effect("none")]
        public sealed class Data {
            internal readonly long handle;
            internal long exposed;
            internal int size, live, mods;
            internal long nextSeq;
            int hint;
            bool entryMode;
            Flat[] flat = [];
            long[] seqs = []; // as long as flat
            Str[] keys;
            object[] refs = [];
            int[] slots;
            int mask, mode = Unset, found = -1;
            Primitive only;
            Entry[] entries = [], heads, tails;
            internal Data(long handle, int capacity) { this.handle = handle; hint = capacity; }

            /**
             * The index of the entry of a number, or -1. The words of a key are
             * variables here, which RyuJIT keeps in registers: it leaves a
             * struct of more than four fields in memory.
             */
            internal int find(Primitive only, long number) {
                int[] table = slots;
                if (table == null || only != this.only) return findSlow(only, number);
                var f = flat;
                int code = slotCode(number, 0), m = (table.Length >> 1) - 1;
                for (int slot = code & m; ; slot = (slot + 1) & m) {
                    ref int pair = ref slotAt(table, slot);
                    int at = Unsafe.Add(ref pair, 1);
                    if (at == 0) { found = -1; return -1; }
                    if (pair == code && f[at - 1].hash == number) { found = slot; return at - 1; }
                }
            }
            /** The same for a String. */
            internal int find(Primitive only, Str text) {
                int[] table = slots;
                if (table == null || only != this.only) return findSlow(only, text);
                words(text, out long hash, out long tail);
                var f = flat;
                int code = slotCode(hash, tail), m = (table.Length >> 1) - 1;
                for (int slot = code & m; ; slot = (slot + 1) & m) {
                    ref int pair = ref slotAt(table, slot);
                    int at = Unsafe.Add(ref pair, 1);
                    if (at == 0) { found = -1; return -1; }
                    if (pair != code) continue;
                    ref var e = ref f[at - 1];
                    if (e.hash == hash && e.tail == tail && (tail != 0 || keys[at - 1].Equals(text))) { found = slot; return at - 1; }
                }
            }
            // The two ints of a slot, which is below half the table's length, a power of two.
            static ref int slotAt(int[] table, int slot) => ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(table), 2 * (nint)(uint)slot);
            [MethodImpl(MethodImplOptions.NoInlining)] int findSlow(Primitive only, long number) => find(keyOf(only, number));
            [MethodImpl(MethodImplOptions.NoInlining)] int findSlow(Primitive only, Str text) => find(keyOf(only, text));
            internal int write(Primitive only, long number) {
                int i = find(only, number);
                return i >= 0 ? i : add(only, number);
            }
            internal int write(Primitive only, Str text) {
                int i = find(only, text);
                return i >= 0 ? i : add(only, text);
            }
            [MethodImpl(MethodImplOptions.NoInlining)] int add(Primitive only, long number) => add(keyOf(only, number));
            [MethodImpl(MethodImplOptions.NoInlining)] int add(Primitive only, Str text) => add(keyOf(only, text));

            /** The index of the entry of a flat key, or -1. */
            internal int find(scoped in Key key) {
                if (entryMode) return findEntry(key.only, box(key), key.only.hash(box(key)));
                found = -1;
                if (key.only != only) return -1;
                int[] table = slots;
                var f = flat;
                if (table == null) {
                    for (int i = 0; i < size; i++) {
                        ref var e = ref f[i];
                        if (e.hash == key.hash && e.tail == key.tail && seqs[i] >= 0 && same(i, key)) return i;
                    }
                    return -1;
                }
                int code = slotCode(key.hash, key.tail), m = mask;
                for (int slot = code & m; ; slot = (slot + 1) & m) {
                    int at = table[2 * slot + 1];
                    if (at == 0) return -1;
                    if (table[2 * slot] != code) continue;
                    ref var e = ref f[at - 1];
                    if (e.hash == key.hash && e.tail == key.tail && same(at - 1, key)) { found = slot; return at - 1; }
                }
            }
            // Equal words are equal keys, except for Strings of more than 15 bytes.
            bool same(int i, scoped in Key key) => key.tail != 0 || keys == null || keys[i].Equals(key.text);
            static object box(scoped in Key key) => key.only.code == Text ? key.text : key.only.code == Bool ? key.hash != 0 : key.hash;

            internal int findEntry(Ops ops, object key, long hash) {
                if (!entryMode) { found = -1; return -1; }
                if (heads == null) {
                    for (int i = 0; i < size; i++) {
                        var e = entries[i];
                        if (!e.removed && e.hash == hash && e.ops == ops && ops.equal(e.key, key)) return e.removed ? -1 : e.index;
                    }
                    return -1;
                }
                // An Eq of the program may remove the entry it is comparing.
                for (var e = heads[slotCode(hash, 0) & (heads.Length - 1)]; e != null; e = e.next)
                    if (e.hash == hash && e.ops == ops && ops.equal(e.key, key)) return e.removed ? -1 : e.index;
                return -1;
            }
            internal int write(scoped in Key key) {
                int i = find(key);
                return i >= 0 ? i : add(key);
            }
            int add(scoped in Key key) {
                if (size == 0 && live == 0) {
                    entryMode = false;
                    only = key.only;
                    if (flat.Length < hint) { flat = new Flat[hint]; seqs = new long[hint]; }
                    keys = only.code == Text ? new Str[flat.Length] : null;
                    if (hint > 8 && slots == null) newIndex(indexCapacity(hint));
                } else if (!entryMode && key.only != only) toEntries();
                return entryMode ? appendEntry(key.only, box(key), key.only.hash(box(key))) : appendFlat(key);
            }
            internal int write(Ops ops, object key) {
                long hash = ops.hash(key);
                int i = findEntry(ops, key, hash);
                if (i >= 0) return i;
                if (size == 0 && live == 0) {
                    entryMode = true;
                    only = null;
                    if (entries.Length < hint) entries = new Entry[hint];
                    if (hint > 8 && heads == null) newBuckets(bucketCapacity(hint));
                } else if (!entryMode) toEntries();
                return appendEntry(ops, key, hash);
            }
            int appendFlat(scoped in Key key) {
                if (size == flat.Length) makeRoom();
                int index = size++;
                flat[index] = new Flat { hash = key.hash, tail = key.tail };
                seqs[index] = nextSeq++;
                if (mode == Ref) refs[index] = null;
                if (keys != null) keys[index] = key.text;
                live++; mods++;
                found = -1;
                if (slots == null) {
                    if (size > 8) newIndex(indexCapacity(size));
                } else {
                    if (4L * live > 3L * (mask + 1)) growIndex();
                    found = insertSlot(index);
                }
                return index;
            }
            int appendEntry(Ops ops, object key, long hash) {
                if (size == entries.Length) {
                    if (size > 0 && size - live >= size / 4) compactEntries(Math.Max(8, entries.Length));
                    else Array.Resize(ref entries, Math.Max(8, size + Math.Max(1, size / 2)));
                }
                if (heads == null) { if (size == 8) newBuckets(16); }
                else if (live + 1 > heads.Length - heads.Length / 4) newBuckets(sized(heads.Length, 2));
                var e = new Entry(ops, key, hash, nextSeq++, size);
                entries[size++] = e; live++; mods++;
                if (heads != null) link(e);
                return e.index;
            }
            static int bucketCapacity(int entries) {
                int capacity = 16;
                while (capacity - capacity / 4 < entries) capacity = sized(capacity, 2);
                return capacity;
            }
            /** A key of another kind has come: every entry becomes an object. */
            void toEntries() {
                var made = new Entry[Math.Max(8, flat.Length)];
                for (int i = 0; i < size; i++) {
                    var e = new Entry(only, null, 0, seqAt(i), i);
                    if (seqs[i] < 0) e.removed = true;
                    else {
                        object key = keyAt(i);
                        e = new Entry(only, key, only.hash(key), seqAt(i), i);
                        if (mode == Ref) e.value = refs[i];
                        else if (mode != Unset) { e.word = flat[i].word; e.kind = mode; }
                    }
                    made[i] = e;
                }
                entries = made; entryMode = true;
                refs = []; flat = []; seqs = []; keys = null; slots = null; only = null; mode = Unset; found = -1;
                heads = null; tails = null;
                if (size > 8) newBuckets(bucketCapacity(live));
                mods++;
            }
            void makeRoom() {
                if (size > 0 && size - live >= size / 4) compact(Math.Max(8, flat.Length));
                else {
                    int capacity = Math.Max(8, size + Math.Max(1, size / 2));
                    Array.Resize(ref flat, sized(capacity, 1));
                    Array.Resize(ref seqs, capacity);
                    if (keys != null) Array.Resize(ref keys, capacity);
                    if (mode == Ref) Array.Resize(ref refs, capacity);
                }
            }
            /** Moves the flat entries into arrays of a capacity, without the holes. */
            void compact(int capacity) {
                var f = new Flat[capacity];
                var q = new long[capacity];
                var k = keys == null ? null : new Str[capacity];
                object[] r = mode == Ref ? new object[capacity] : [];
                int next = 0;
                for (int i = 0; i < size; i++) {
                    if (seqs[i] < 0) continue;
                    f[next] = flat[i];
                    q[next] = seqs[i];
                    if (k != null) k[next] = keys[i];
                    if (mode == Ref) r[next] = refs[i];
                    next++;
                }
                flat = f; seqs = q; refs = r; keys = k; size = next; mods++;
                if (slots != null) newIndex(indexCapacity(live));
            }
            void compactEntries(int capacity) {
                var packed = new Entry[capacity];
                int next = 0;
                for (int i = 0; i < size; i++) if (!entries[i].removed) { entries[i].index = next; packed[next++] = entries[i]; }
                entries = packed; size = next; mods++;
            }
            static int indexCapacity(int entries) {
                int capacity = 16;
                while (3L * capacity < 4L * entries) capacity = sized(capacity, 2);
                return capacity;
            }
            void newIndex(int capacity) {
                slots = new int[sized(capacity, 2)];
                mask = capacity - 1;
                for (int i = 0; i < size; i++) if (seqs[i] >= 0) insertSlot(i);
                found = -1;
            }
            /** Doubles the index from its own slots, in their order: no entry is read. */
            void growIndex() {
                int[] old = slots;
                int capacity = sized(mask + 1, 2), m = capacity - 1;
                var table = new int[sized(capacity, 2)];
                for (int s = 0; s < old.Length; s += 2) {
                    int at = old[s + 1];
                    if (at == 0) continue;
                    int code = old[s], slot = code & m;
                    while (table[2 * slot + 1] != 0) slot = (slot + 1) & m;
                    table[2 * slot] = code; table[2 * slot + 1] = at;
                }
                slots = table; mask = m; found = -1;
            }
            int insertSlot(int index) {
                int[] table = slots; int m = mask;
                int code = slotCode(flat[index].hash, flat[index].tail), slot = code & m;
                while (table[2 * slot + 1] != 0) slot = (slot + 1) & m;
                table[2 * slot] = code; table[2 * slot + 1] = index + 1;
                return slot;
            }
            int foundSlot(int index) {
                int slot = found;
                if (slot >= 0 && slots[2 * slot + 1] == index + 1) return slot;
                slot = slotCode(flat[index].hash, flat[index].tail) & mask;
                while (slots[2 * slot + 1] != index + 1) slot = (slot + 1) & mask;
                return slot;
            }
            // Entries of one hash stay in the order in which they came.
            void newBuckets(int capacity) {
                heads = new Entry[capacity]; tails = new Entry[capacity];
                for (int i = 0; i < size; i++) if (!entries[i].removed) link(entries[i]);
            }
            void link(Entry e) {
                int slot = slotCode(e.hash, 0) & (heads.Length - 1);
                if (tails[slot] == null) heads[slot] = e; else tails[slot].next = e;
                tails[slot] = e;
                e.next = null;
            }
            void unlink(Entry e) {
                if (heads == null) return;
                int slot = slotCode(e.hash, 0) & (heads.Length - 1);
                Entry previous = null;
                for (var c = heads[slot]; c != e; c = c.next) previous = c;
                if (previous == null) heads[slot] = e.next; else previous.next = e.next;
                if (tails[slot] == e) tails[slot] = previous;
                e.next = null;
            }
            internal void setRef(int index, object value) {
                if (entryMode) { entries[index].value = value; entries[index].kind = Ref; return; }
                if (mode != Ref) toRefs();
                refs[index] = value;
            }
            internal void setWord(int index, int kind, long word) {
                if (!entryMode && mode == kind) { flat[index].word = word; return; }
                if (entryMode) { var e = entries[index]; e.value = null; e.word = word; e.kind = kind; return; }
                if (mode != kind) {
                    if (mode != Unset) { toRefs(); refs[index] = boxWord(kind, word); return; }
                    mode = kind;
                }
                flat[index].word = word;
            }
            void toRefs() {
                if (mode == Ref) return;
                var r = new object[flat.Length];
                if (mode != Unset) for (int i = 0; i < size; i++) if (seqs[i] >= 0) r[i] = boxWord(mode, flat[i].word);
                refs = r; mode = Ref;
            }
            internal object value(int i) => entryMode ? entries[i].boxed() : mode == Ref ? refs[i] : boxWord(mode, flat[i].word);
            internal bool holds(int kind) => !entryMode && mode == kind;
            internal long wordAt(int i) => flat[i].word;
            internal bool hole(int i) => entryMode ? entries[i].removed : seqs[i] < 0;
            internal object keyAt(int i) => entryMode ? entries[i].key : keys != null ? keys[i] : only.code == Bool ? flat[i].hash != 0 : flat[i].hash;
            internal long seqAt(int i) => entryMode ? entries[i].seq : seqs[i] & ~Removed;
            internal void removeAt(int i) {
                if (entryMode) {
                    var e = entries[i];
                    unlink(e);
                    e.removed = true; e.key = null; e.value = null;
                } else {
                    if (slots != null) deleteSlot(foundSlot(i));
                    seqs[i] |= Removed;
                    if (mode == Ref) refs[i] = null;
                    if (keys != null) keys[i] = default;
                }
                live--; mods++; found = -1;
                while (size > 0 && hole(size - 1)) { size--; if (entryMode) entries[size] = null; }
                if (size == 0) {
                    hint = Math.Max(hint, Math.Max(flat.Length, entries.Length));
                    only = null; mode = Unset; entryMode = false; refs = []; keys = null;
                    heads = null; tails = null; slots = null;
                } else if (size - live > 8 && size - live > live) {
                    int capacity = Math.Max(8, live + Math.Max(1, live / 2));
                    if (entryMode) compactEntries(capacity); else compact(capacity);
                }
            }
            void deleteSlot(int hole) {
                int[] table = slots; int m = mask;
                // What comes later in the run moves back: no run has holes.
                for (int next = (hole + 1) & m; table[2 * next + 1] != 0; next = (next + 1) & m) {
                    int home = table[2 * next] & m;
                    if (((next - home) & m) >= ((next - hole) & m)) {
                        table[2 * hole] = table[2 * next]; table[2 * hole + 1] = table[2 * next + 1];
                        hole = next;
                    }
                }
                table[2 * hole] = 0; table[2 * hole + 1] = 0;
            }
            internal void clear() {
                hint = Math.Max(hint, Math.Max(flat.Length, entries.Length));
                refs = []; flat = []; seqs = []; keys = null; entries = [];
                slots = null; heads = null; tails = null;
                size = 0; live = 0; mods++; found = -1;
                mode = Unset; only = null; entryMode = false;
            }
            internal Data copy(long handle) {
                var to = new Data(handle, hint) { size = size, live = live, nextSeq = nextSeq, entryMode = entryMode };
                if (entryMode) {
                    to.entries = new Entry[Math.Max(size, 1)];
                    for (int i = 0; i < size; i++) {
                        var e = entries[i];
                        to.entries[i] = new Entry(e.ops, e.key, e.hash, e.seq, i) { value = e.value, word = e.word, kind = e.kind, removed = e.removed };
                    }
                    if (heads != null) to.newBuckets(heads.Length);
                    return to;
                }
                if (size > 0) {
                    to.flat = flat[..size];
                    to.seqs = seqs[..size];
                    to.keys = keys?[..size];
                    if (mode == Ref) to.refs = refs[..size];
                }
                if (slots != null) { to.slots = (int[])slots.Clone(); to.mask = mask; }
                to.mode = mode; to.only = only;
                return to;
            }
            /**
             * The first live entry from a cursor's slot on whose number is
             * above `after`, the last it saw, and below `limit`; -1 for none.
             */
            internal int nextSlot(int slot, long after, long limit) {
                int count = size;
                if (slot > 0 ? slot > count || seqAt(slot - 1) != after : after >= 0) slot = firstAfter(after);
                for (; slot < count; slot++) {
                    if (seqAt(slot) >= limit) return -1;
                    if (!hole(slot)) return slot;
                }
                return -1;
            }
            int firstAfter(long after) {
                int low = 0, high = size;
                while (low < high) {
                    int middle = (low + high) >>> 1;
                    if (seqAt(middle) <= after) low = middle + 1; else high = middle;
                }
                return low;
            }
        }

        static int slotCode(long hash, long tail) {
            ulong h = (ulong)(hash ^ tail * unchecked((long)0x9e3779b97f4a7c15));
            h = (h ^ (h >> 33)) * 0xff51afd7ed558ccd;
            h = (h ^ (h >> 33)) * 0xc4ceb9fe1a85ec53;
            return (int)(h ^ (h >> 33));
        }
        static int sized(int count, int each) {
            long length = (long)count * each;
            if (length > Limits.most) throw failure(Limits.arrayMessage(length));
            return (int)length;
        }
        static KernelFailure failure(string message) => new(Str.of("HashMapError"), Str.of(message));

        static long next;
        static readonly ConcurrentDictionary<long, Data> store = new();
        static int capacityOf(long capacity) {
            if (capacity < 0) throw failure("capacity must be a non-negative integer");
            if (capacity > Limits.most) throw failure(Limits.arrayMessage(capacity));
            return (int)capacity;
        }
        public static long create(long capacity) {
            int room = capacityOf(capacity);
            long handle = Interlocked.Increment(ref next);
            store[handle] = new Data(handle, room);
            return handle;
        }
        public static Data createOwned(long capacity) => new(0, capacityOf(capacity));
        static bool matches(long handle, Data cached) => cached != null && (cached.handle == handle || cached.exposed != 0 && cached.exposed == handle);
        public static long expose(long handle, Data cached) {
            if (handle != 0 || !matches(handle, cached)) return handle;
            lock (cached) {
                if (cached.exposed == 0) {
                    long exposed = Interlocked.Increment(ref next);
                    store[exposed] = cached;
                    Volatile.Write(ref cached.exposed, exposed);
                }
                return cached.exposed;
            }
        }
        /** Never fails, so the arguments that follow are still evaluated. */
        public static Data resolveCache(long handle, Data cached) => matches(handle, cached) ? cached : CollectionExtensions.GetValueOrDefault(store, handle);
        static Data data(long handle, Data cached) => matches(handle, cached) ? cached
            : store.TryGetValue(handle, out var d) ? d : throw failure("hash map handle " + handle + " is not defined");
        public static Data require(long handle, Data cached) => data(handle, cached);

        // A key that is a number or a String comes as one, or in an object.
        static bool flat(Ops ops, object key, out Key flat) {
            flat = default;
            if (ops is not Primitive p || p.code > Text) return false;
            flat = p.code == Text ? keyOf(p, (Str)key) : keyOf(p, p.code == Bool ? (bool)key ? 1 : 0 : (long)key);
            return true;
        }
        public static int locate(Data data, Ops ops, long key) => ops is Primitive p ? data.find(p, key) : data.findEntry(ops, key, ops.hash(key));
        public static int locate(Data data, Ops ops, Str key) => ops is Primitive p ? data.find(p, key) : data.findEntry(ops, key, ops.hash(key));
        public static int locate(Data data, Ops ops, object key) => flat(ops, key, out var f) ? data.find(f) : data.findEntry(ops, key, ops.hash(key));
        static int write(Data data, Ops ops, long key) => ops is Primitive p ? data.write(p, key) : data.write(ops, key);
        static int write(Data data, Ops ops, Str key) => ops is Primitive p ? data.write(p, key) : data.write(ops, key);
        static int write(Data data, Ops ops, object key) => flat(ops, key, out var f) ? data.write(f) : data.write(ops, key);

        public static void set(long handle, Ops ops, object key, object value) => set(handle, null, ops, key, value);
        public static void set(long handle, Data cached, Ops ops, object key, object value) { var d = data(handle, cached); d.setRef(write(d, ops, key), value); }
        public static void set(long handle, Data cached, Ops ops, long key, object value) { var d = data(handle, cached); d.setRef(write(d, ops, key), value); }
        public static void set(long handle, Data cached, Ops ops, Str key, object value) { var d = data(handle, cached); d.setRef(write(d, ops, key), value); }
        public static void setLong(long handle, Data cached, Ops ops, object key, long value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Long, value); }
        public static void setLong(long handle, Data cached, Ops ops, long key, long value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Long, value); }
        public static void setLong(long handle, Data cached, Ops ops, Str key, long value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Long, value); }
        public static void setFloat(long handle, Data cached, Ops ops, object key, float value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Float, BitConverter.SingleToInt32Bits(value)); }
        public static void setDouble(long handle, Data cached, Ops ops, object key, double value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Double, BitConverter.DoubleToInt64Bits(value)); }
        public static void setBool(long handle, Data cached, Ops ops, object key, bool value) { var d = data(handle, cached); d.setWord(write(d, ops, key), Truth, value ? 1 : 0); }
        public static void setWide(long handle, Data cached, Ops ops, object key, WideInteger value) => set(handle, cached, ops, key, value);

        public static long longAt(Data data, int index) => data.holds(Long) ? data.wordAt(index) : (long)data.value(index);
        public static float floatAt(Data data, int index) => data.holds(Float) ? BitConverter.Int32BitsToSingle((int)data.wordAt(index)) : (float)data.value(index);
        public static double doubleAt(Data data, int index) => data.holds(Double) ? BitConverter.Int64BitsToDouble(data.wordAt(index)) : (double)data.value(index);
        public static bool boolAt(Data data, int index) => data.holds(Truth) ? data.wordAt(index) != 0 : (bool)data.value(index);

        public static object getValue(long handle, Data cached, Ops ops, object key) { var d = data(handle, cached); int i = locate(d, ops, key); return i < 0 ? MISSING : d.value(i); }
        public static object getValue(long handle, Data cached, Ops ops, long key) { var d = data(handle, cached); int i = locate(d, ops, key); return i < 0 ? MISSING : d.value(i); }
        public static object getValue(long handle, Data cached, Ops ops, Str key) { var d = data(handle, cached); int i = locate(d, ops, key); return i < 0 ? MISSING : d.value(i); }
        public static Lookup get(long handle, Data cached, Ops ops, object key) => new(getValue(handle, cached, ops, key));
        public static Lookup get(long handle, Ops ops, object key) => get(handle, null, ops, key);
        public static bool contains(long handle, Data cached, Ops ops, object key) => locate(data(handle, cached), ops, key) >= 0;
        public static bool contains(long handle, Data cached, Ops ops, long key) => locate(data(handle, cached), ops, key) >= 0;
        public static bool contains(long handle, Data cached, Ops ops, Str key) => locate(data(handle, cached), ops, key) >= 0;
        public static bool contains(long handle, Ops ops, object key) => contains(handle, null, ops, key);
        public static object removeValue(long handle, Data cached, Ops ops, object key) {
            var d = data(handle, cached);
            int i = locate(d, ops, key);
            if (i < 0) return MISSING;
            object value = d.value(i);
            d.removeAt(i);
            return value;
        }
        public static Lookup remove(long handle, Data cached, Ops ops, object key) => new(removeValue(handle, cached, ops, key));
        public static Lookup remove(long handle, Ops ops, object key) => remove(handle, null, ops, key);
        public static long size(long handle) => size(handle, null);
        public static long size(long handle, Data cached) => data(handle, cached).live;
        public static void clear(long handle) => clear(handle, null);
        public static void clear(long handle, Data cached) => data(handle, cached).clear();
        public static long cloneMap(long handle) => cloneMap(handle, null);
        public static long cloneMap(long handle, Data cached) {
            long copy = Interlocked.Increment(ref next);
            store[copy] = data(handle, cached).copy(copy);
            return copy;
        }
        public static Data cloneOwned(long handle, Data cached) => data(handle, cached).copy(0);
        /** The number the next entry will get: a cursor's limit. */
        public static long stamp(long handle, Data cached) => data(handle, cached).nextSeq;
        public static long nextSlot(long handle, Data cached, long slot, long after, long limit) {
            var d = data(handle, cached);
            return slot < 0 || slot > int.MaxValue ? -1 : d.nextSlot((int)slot, after, limit);
        }
        static int checkedSlot(Data d, long slot) {
            if (slot < 0 || slot >= d.size || d.hole((int)slot)) throw failure("hash map slot " + slot + " holds no entry");
            return (int)slot;
        }
        public static long slotSeq(long handle, Data cached, long slot) { var d = data(handle, cached); return d.seqAt(checkedSlot(d, slot)); }
        public static object slotKey(long handle, Data cached, long slot) { var d = data(handle, cached); return d.keyAt(checkedSlot(d, slot)); }
        public static object slotValue(long handle, Data cached, long slot) { var d = data(handle, cached); return d.value(checkedSlot(d, slot)); }

        /** Visits the entries present when it starts, each once, without those removed before it comes to them. */
        [Effect("none")]
        public sealed class Cursor {
            readonly Data data; readonly long limit; int slot, found = -1; long after = -1;
            internal Cursor(Data data) { this.data = data; limit = data.nextSeq; }
            public bool next() {
                int at = data.nextSlot(slot, after, limit);
                if (at < 0) return false;
                found = at; slot = at + 1; after = data.seqAt(at);
                return true;
            }
            public object key() => data.keyAt(found);
            public object value() => data.value(found);
        }
        public static Cursor cursor(long handle) => new(data(handle, null));
        public static Cursor cursor(long handle, Data cached) => new(data(handle, cached));
    }
}
