// Text and maps for the .NET shape: a String is a slice of UTF-8 bytes (a value, as strings
// have no identity), a map is one generic class whose Hash and Eq implementations are type arguments.
using System;
using System.IO;
using System.Numerics;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Text;

namespace N {
    readonly struct Str {
        public readonly byte[] bytes; public readonly int from, length;
        public Str(byte[] b, int f, int n) { bytes = b; from = f; length = n; }
        public static Str of(string s) { var b = Encoding.UTF8.GetBytes(s); return new Str(b, 0, b.Length); }
        public ReadOnlySpan<byte> span {
            [MethodImpl(MethodImplOptions.AggressiveInlining)]
            get => MemoryMarshal.CreateReadOnlySpan(ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(bytes), from), length);
        }
        public long len_bytes() => length;
        public bool contains(Str o) => o.length == 1 ? span.Contains(o.span[0]) : span.IndexOf(o.span) >= 0;
        public bool starts_with(Str o) => span.StartsWith(o.span);
        public Array<Str> split(Str by) {
            if (by.length == 0) throw new NotSupportedException();
            var s = span; var d = by.span;
            var parts = new Array<Str>((d.Length == 1 ? s.Count(d[0]) : s.Count(d)) + 1);
            int at = 0;
            while (true) {
                var rest = s.Slice(at);
                int i = d.Length == 1 ? rest.IndexOf(d[0]) : rest.IndexOf(d);
                if (i < 0) break;
                parts.push(new Str(bytes, from + at, i));
                at += i + d.Length;
            }
            parts.push(new Str(bytes, from + at, length - at));
            return parts;
        }
        public override string ToString() => Encoding.UTF8.GetString(span);
    }

    interface IKey<K> { ulong hash(K k); bool equal(K a, K b); }

    readonly struct U64Key : IKey<ulong> {
        public ulong hash(ulong k) => k * 0x9E3779B97F4A7C15UL;
        public bool equal(ulong a, ulong b) => a == b;
    }
    readonly struct StrKey : IKey<Str> {
        const ulong M = 0x9E3779B97F4A7C15UL;
        static ulong mix(ulong a, ulong b) { ulong hi = Math.BigMul(a, b, out ulong lo); return hi ^ lo; }
        public ulong hash(Str k) {
            ref byte p = ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(k.bytes), k.from);
            int n = k.length;
            if (n <= 16) {
                ulong a = 0, b = 0;
                if (n >= 8) { a = Unsafe.ReadUnaligned<ulong>(ref p); b = Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref p, n - 8)); }
                else if (n >= 4) { a = Unsafe.ReadUnaligned<uint>(ref p); b = Unsafe.ReadUnaligned<uint>(ref Unsafe.Add(ref p, n - 4)); }
                else if (n > 0) a = (uint)p << 16 | (uint)Unsafe.Add(ref p, n >> 1) << 8 | Unsafe.Add(ref p, n - 1);
                return mix(a ^ M ^ (ulong)n, b ^ 0xE7037ED1A0B428DBUL);
            }
            ulong h = M ^ (ulong)n;
            int i = 0;
            for (; i < n - 16; i += 16) h = mix(Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref p, i)) ^ h, Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref p, i + 8)) ^ 0xE7037ED1A0B428DBUL);
            return mix(Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref p, n - 16)) ^ h, Unsafe.ReadUnaligned<ulong>(ref Unsafe.Add(ref p, n - 8)) ^ M);
        }
        public bool equal(Str a, Str b) => a.span.SequenceEqual(b.span);
    }

    interface Map<K, V> { Opt<V> get(K key); void set(K key, V value); }

    /** Entries in insertion order, chained from buckets. */
    sealed class HashMap<K, V, D> : Map<K, V> where D : struct, IKey<K> {
        struct Entry { public uint hash; public int next; public K key; public V value; }
        int[] buckets; Entry[] entries; int size;
        public HashMap(int capacity) {
            int n = (int)BitOperations.RoundUpToPowerOf2((uint)Math.Max(8, capacity));
            buckets = new int[n]; entries = new Entry[n];
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        ref V find(K key, uint h) {
            var b = buckets; var e = entries; D d = default;
            for (int i = b[h & (uint)(b.Length - 1)] - 1; (uint)i < (uint)e.Length; i = e[i].next)
                if (e[i].hash == h && d.equal(e[i].key, key)) return ref e[i].value;
            return ref Unsafe.NullRef<V>();
        }
        static uint fold(ulong h) => (uint)(h >> 32);
        public Opt<V> get(K key) {
            ref V v = ref find(key, fold(default(D).hash(key)));
            return Unsafe.IsNullRef(ref v) ? default : new Opt<V>(v);
        }
        public void set(K key, V value) {
            uint h = fold(default(D).hash(key));
            ref V v = ref find(key, h);
            if (!Unsafe.IsNullRef(ref v)) { v = value; return; }
            if (size == entries.Length) grow();
            ref int b = ref buckets[h & (uint)(buckets.Length - 1)];
            entries[size] = new Entry { hash = h, next = b - 1, key = key, value = value };
            b = ++size;
        }
        void grow() {
            int n = size * 2;
            Array.Resize(ref entries, n);
            buckets = new int[n];
            for (int i = 0; i < size; i++) { ref int b = ref buckets[entries[i].hash & (uint)(n - 1)]; entries[i].next = b - 1; b = i + 1; }
        }
        public void each(Action<K, V> f) { for (int i = 0; i < size; i++) f(entries[i].key, entries[i].value); }
    }

    static class NotUtf8 { public static void fail() => throw new Raised("invalid UTF-8"); }

    interface Iterator<T> { Opt<T> next(); void close(); }

    sealed class ArrayIterator<T> : Iterator<T> {
        readonly Array<T> a; long i;
        public ArrayIterator(Array<T> a) { this.a = a; }
        public Opt<T> next() { var o = a.get(i); if (o.ok) i++; return o; }
        public void close() { }
    }

    /** fs.lines: one line at a time, each its own bytes, so that a kept word keeps no more than its line. */
    sealed class FileLines : Iterator<Str> {
        readonly FileStream file; readonly byte[] buf = new byte[65536];
        int at, end; bool closed;
        public FileLines(string path) { file = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read, 0); }
        public Opt<Str> next() {
            if (closed) return default;
            int i = buf.AsSpan(at, end - at).IndexOf((byte)10);
            if (i < 0) return slow();
            var s = line(buf.AsSpan(at, i));
            at += i + 1;
            return new Opt<Str>(s);
        }
        static Str line(ReadOnlySpan<byte> s) {
            if (s.Length > 0 && s[^1] == 13) s = s[..^1];
            if (!System.Text.Unicode.Utf8.IsValid(s)) NotUtf8.fail();
            var b = GC.AllocateUninitializedArray<byte>(s.Length);
            s.CopyTo(b);
            return new Str(b, 0, b.Length);
        }
        Opt<Str> slow() {
            byte[] carry = Array.Empty<byte>();
            while (true) {
                var have = buf.AsSpan(at, end - at);
                int i = have.IndexOf((byte)10);
                var part = i < 0 ? have : have[..i];
                var joined = new byte[carry.Length + part.Length];
                carry.CopyTo(joined, 0); part.CopyTo(joined.AsSpan(carry.Length));
                if (i >= 0) { at += i + 1; return new Opt<Str>(line(joined)); }
                carry = joined;
                at = 0; end = file.Read(buf);
                if (end <= 0) { end = 0; close(); return carry.Length == 0 ? default : new Opt<Str>(line(carry)); }
            }
        }
        public void close() { if (!closed) { closed = true; file.Dispose(); } }

        public static Array<Str> all(string path, long limit) {
            var f = new FileLines(path);
            var r = new Array<Str>(16);
            while (r.len() < limit) { var l = f.next(); if (!l.ok) break; r.push(l.value); }
            f.close();
            return r;
        }
    }
}
