// k_nucleotide, word_frequency and channel_rollup in the shape of the JVM classes: a String is the
// platform's string (UTF-16 here), a map keeps flat words beside an index as HashStorage.Data does,
// channel values are boxed, tasks are threads that block. Simplified from the Java runtime where the
// difference does not touch the hot path (removal, cursors, Eq callbacks, await arms).
using System;
using System.Collections.Generic;
using System.IO;
using System.Text;
using System.Threading;

namespace J {
    sealed class Array_String {
        public string[] data; public int size;
        public Array_String(int cap) { data = new string[cap]; }
        public Array_String(string[] d) { data = d; size = d.Length; }
        public long len() => size;
        public void push(string v) { if (size >= data.Length) Array.Resize(ref data, Math.Max(4, data.Length * 2)); data[size++] = v; }
        public Outcome get_option(long i) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) return new Outcome();
            return new Outcome { ok = true, value = ArrayAccess.at(d, i) };
        }
    }

    /** HashStorage.Data in its flat layout: hash, value and sequence number in words, Strings in keys. */
    sealed class Data {
        int size, mask; readonly int stride; long[] nums; readonly bool text; string[] keys; int[] slots; long nextSeq;
        public Data(int capacity, bool text) {
            this.text = text; stride = 3;
            nums = new long[capacity * stride];
            if (text) keys = new string[capacity];
            index(Math.Max(16, capacity * 2));
        }
        void index(int cap) {
            slots = new int[cap * 2]; mask = cap - 1;
            for (int i = 0; i < size; i++) insert(i);
        }
        static int code(long h) { h *= unchecked((long)0x9e3779b97f4a7c15L); return (int)(h ^ h >>> 32); }
        void insert(int i) {
            int c = code(nums[stride * i]);
            int s = c & mask;
            while (slots[2 * s + 1] != 0) s = s + 1 & mask;
            slots[2 * s] = c; slots[2 * s + 1] = i + 1;
        }
        static long hashOf(object key, bool text) => text ? (long)((string)key).Length << 32 ^ (uint)((string)key).GetHashCode() : (long)key;
        int find(object key, long h) {
            int[] t = slots; long[] n = nums; int c = code(h);
            for (int s = c & mask; ; s = s + 1 & mask) {
                int r = t[2 * s + 1];
                if (r == 0) return -1;
                if (t[2 * s] == c && n[stride * (r - 1)] == h && (!text || keys[r - 1].Equals((string)key))) return r - 1;
            }
        }
        public Outcome get(object key) {
            int i = find(key, hashOf(key, text));
            return i < 0 ? new Outcome() : new Outcome { ok = true, value = nums[stride * i + 1] };
        }
        public void set(object key, long value) {
            long h = hashOf(key, text);
            int i = find(key, h);
            if (i < 0) {
                if ((size + 1) * stride > nums.Length) { Array.Resize(ref nums, nums.Length * 2); if (text) Array.Resize(ref keys, keys.Length * 2); }
                i = size++;
                nums[stride * i] = h; nums[stride * i + 2] = nextSeq++;
                if (text) keys[i] = (string)key;
                if (4 * size > 3 * (mask + 1)) index((mask + 1) * 2); else insert(i);
            }
            nums[stride * i + 1] = value;
        }
        public void each(Action<object, long> f) { for (int i = 0; i < size; i++) f(text ? keys[i] : nums[stride * i], nums[stride * i + 1]); }
    }

    static class KNucleotide {
        sealed class S_CountEntry { public long key, count; }
        static long nucleotide_code(long b) => b == 65 || b == 97 ? 0 : b == 67 || b == 99 ? 1 : b == 71 || b == 103 ? 2 : 3;
        static Array_u8 read_target_sequence(string path) {
            var lines = new Array_String(File.ReadAllLines(path));
            var bytes = new Array_u8(0);
            bool on = false;
            for (long i = 0; i < lines.len(); i = Numerics.add32(i, 1)) {
                var o = lines.get_option(i);
                if (!o.ok) throw new Raised(new UnwrapError());
                var line = (string)o.value;
                if (line.StartsWith(">THREE", StringComparison.Ordinal)) { on = true; continue; }
                if (on) {
                    if (line.StartsWith('>')) break;
                    if (Encoding.UTF8.GetByteCount(line) > 0) bytes.push_all(new Array_u8(Encoding.UTF8.GetBytes(line)));
                }
            }
            return bytes;
        }
        static long encode_window(Array_u8 b, long start, long k) {
            long v = 0;
            for (long i = 0; i < k; i = Numerics.add32(i, 1)) v = v << 2 | nucleotide_code(b.read_slot(checked(start + i)));
            return v;
        }
        static long window_mask(long k) { long m = 0; for (long i = 0; i < k; i++) m = m << 2 | 3; return m; }
        static void increment_count(Data counts, long key) {
            var o = counts.get(key);
            long current = !o.ok ? 0 : (long)o.value;
            counts.set(key, Numerics.add32(current, 1));
        }
        static Data count_windows(Array_u8 bytes, long k) {
            var counts = new Data(1024, false);
            long total = bytes.len(), key = encode_window(bytes, 0, k), mask = window_mask(k);
            increment_count(counts, key);
            int fuel = 1024;
            for (long i = k; i < total; i = checked(i + 1)) {
                key = key << 2 & mask | nucleotide_code(bytes.read_slot(i));
                increment_count(counts, key);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return counts;
        }
        static void table(Array_u8 bytes, long k) {
            var entries = new List<S_CountEntry>();
            count_windows(bytes, k).each((key, c) => entries.Add(new S_CountEntry { key = (long)key, count = c }));
            entries.Sort((l, r) => l.count != r.count ? r.count.CompareTo(l.count) : l.key.CompareTo(r.key));
            long total = bytes.len() - k + 1;
            foreach (var e in entries) {
                var t = new StringBuilder();
                for (long i = k - 1; i >= 0; i--) t.Append("ACGT"[(int)(e.key >> (int)(2 * i) & 3)]);
                long scaled = (long)Math.Round(e.count * 100000.0 / total, MidpointRounding.AwayFromZero);
                Out.line($"{t} {scaled / 1000}.{scaled % 1000:000}");
            }
        }
        static long target_count(Array_u8 bytes, string target) {
            var t = new Array_u8(Encoding.UTF8.GetBytes(target));
            long total = bytes.len(), k = t.len();
            long target_key = encode_window(t, 0, k), key = encode_window(bytes, 0, k), mask = window_mask(k);
            long matches = key == target_key ? 1 : 0;
            int fuel = 1024;
            for (long i = k; i < total; i = checked(i + 1)) {
                key = key << 2 & mask | nucleotide_code(bytes.read_slot(i));
                if (key == target_key) matches = Numerics.add32(matches, 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return matches;
        }
        public static void main(string[] a) {
            var bytes = read_target_sequence(a[0]);
            table(bytes, 1); Out.line(""); table(bytes, 2); Out.line("");
            foreach (string t in new[] { "GGT", "GGTA", "GGTATT", "GGTATTTTAATT", "GGTATTTTAATTTATAGT" }) Out.line($"{target_count(bytes, t)} {t}");
        }
    }

    static class WordFrequency {
        interface I_Map { Outcome get(string k); }
        sealed class View : I_Map { readonly Data d; public View(Data d) { this.d = d; } public Outcome get(string k) => d.get(k); }
        interface I_Iterator { Ui next(); void close(); }
        sealed class Ui { public int tag; public object value; }
        sealed class IteratorEnd { }
        sealed class ArrayIterator : I_Iterator {
            readonly Array_String a; long i;
            public ArrayIterator(Array_String a) { this.a = a; }
            public Ui next() {
                var o = a.get_option(i);
                if (!o.ok) return new Ui { tag = 1, value = new IteratorEnd() };
                i++;
                return new Ui { value = o.value };
            }
            public void close() { }
        }
        sealed class FileLines : I_Iterator {
            readonly StreamReader r;
            public FileLines(string p) { r = new StreamReader(p, new UTF8Encoding(false, true), false, 65536); }
            public Ui next() { var s = r.ReadLine(); return s == null ? new Ui { tag = 1, value = new IteratorEnd() } : new Ui { value = s }; }
            public void close() => r.Dispose();
        }
        static long lookup(I_Map m, string w) { var o = m.get(w); return o.ok ? (long)o.value : 0; }

        public static void main(string[] a) {
            var counts = new Data(1024, true);
            long checksum = 0, line_count = 0;
            int fuel = 1024;
            I_Iterator lines = new FileLines(a[0]);
            try {
                while (true) {
                    var l = lines.next();
                    if (l.tag == 1) break;
                    I_Iterator words = new ArrayIterator(new Array_String(((string)l.value).Split(" ")));
                    try {
                        while (true) {
                            var w = words.next();
                            if (w.tag == 1) break;
                            var word = (string)w.value;
                            if (Encoding.UTF8.GetByteCount(word) > 0) {
                                long next = Numerics.add32(lookup(new View(counts), word), 1);
                                counts.set(word, next);
                                checksum = checked(checksum + next * (Encoding.UTF8.GetByteCount(word) + 17L));
                            }
                            if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                        }
                    } finally { words.close(); }
                    line_count = Numerics.add32(line_count, 1);
                }
            } finally { lines.close(); }
            Out.line($"{line_count}:{checksum}");
        }
    }

    /** The channel of the .NET shape with boxed values; a waiting task blocks its thread. */
    static class ChannelRollup {
        sealed class Received { public object value; }
        static void send(N.Chan<object> c, object v) { if (!c.offer(v)) c.sendWaiting(v).GetAwaiter().GetResult(); }
        static Received receive(N.Chan<object> c) {
            var g = c.poll(out object v);
            if (g == N.Got.empty) { var o = c.receiveWaiting().GetAwaiter().GetResult(); return o.ok ? new Received { value = o.value } : null; }
            return g == N.Got.end ? null : new Received { value = v };
        }
        static bool selected(string w) {
            long size = Encoding.UTF8.GetByteCount(w);
            return size >= 6 && size <= 10 && w.Contains("e", StringComparison.Ordinal) && (w.Contains("r", StringComparison.Ordinal) || w.Contains("t", StringComparison.Ordinal));
        }
        static long score(string w) => checked(Encoding.UTF8.GetByteCount(w) * 11L + (w.Contains("a", StringComparison.Ordinal) ? 13 : w.Contains("i", StringComparison.Ordinal) ? 7 : 3));
        public static void main(string[] a) {
            var words = new Array_String(16);
            using (var r = new StreamReader(a[0], new UTF8Encoding(false, true), false, 65536))
                for (int n = int.Parse(a[1]); words.size < n;) { var s = r.ReadLine(); if (s == null) break; words.push(s); }
            N.Chan<object> source = new(16384), scores = new(16384);
            Poll.on = true;
            Host.thread(() => {
                int fuel = 1024;
                for (long i = 0; i < words.len(); i = Numerics.add32(i, 1)) {
                    send(source, (string)words.get_option(i).value);
                    if (--fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                source.close();
            });
            Host.thread(() => {
                int fuel = 1024;
                while (true) {
                    var r = receive(source);
                    if (r == null) break;
                    if (selected((string)r.value)) send(scores, score((string)r.value));
                    if (--fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                scores.close();
            });
            long count = 0, total = 0;
            while (true) {
                var r = receive(scores);
                if (r == null) break;
                count = Numerics.add32(count, 1); total = checked(total + (long)r.value);
            }
            Out.line($"{words.len()}:{count}:{total}");
        }
    }
}
