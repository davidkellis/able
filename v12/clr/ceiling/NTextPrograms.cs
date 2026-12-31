// k_nucleotide and word_frequency in the .NET shape.
using System;

namespace N {
    static class KNucleotide {
        sealed class CountEntry { public ulong key; public int count; }

        static ulong nucleotide_code(byte b) {
            if (b == 65 || b == 97) return 0;
            if (b == 67 || b == 99) return 1;
            if (b == 71 || b == 103) return 2;
            return 3;
        }
        static byte code_byte(ulong c) => c == 0 ? (byte)65 : c == 1 ? (byte)67 : c == 2 ? (byte)71 : (byte)84;

        static Array<byte> read_target_sequence(string path) {
            var lines = FileLines.all(path, long.MaxValue);
            var bytes = new Array<byte>(0);
            bool in_target = false;
            Str three = Str.of(">THREE"), start = Str.of(">");
            int fuel = 1024;
            for (int i = 0; i < lines.len(); i = checked(i + 1)) {
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                var o = lines.get(i);
                if (!o.ok) Fail.unwrap();
                var line = o.value;
                if (line.starts_with(three)) { in_target = true; continue; }
                if (in_target) {
                    if (line.starts_with(start)) break;
                    // io.string_to_bytes copies: the caller may change the array.
                    if (line.len_bytes() > 0) bytes.push_all(new Array<byte>(line.span.ToArray(), line.length));
                }
            }
            return bytes;
        }
        static ulong encode_window(Array<byte> bytes, long start, long k) {
            ulong v = 0;
            for (int i = 0; i < k; i = checked(i + 1)) v = v << 2 | nucleotide_code(bytes.read_slot(checked(start + i)));
            return v;
        }
        static ulong window_mask(long k) { ulong m = 0; for (int i = 0; i < k; i++) m = m << 2 | 3; return m; }

        static void increment_count(HashMap<ulong, int, U64Key> counts, ulong key) {
            var o = counts.get(key);
            int current = o.ok ? o.value : 0;
            counts.set(key, checked(current + 1));
        }
        static HashMap<ulong, int, U64Key> count_windows(Array<byte> bytes, long k) {
            var counts = new HashMap<ulong, int, U64Key>(1024);
            long total = bytes.len();
            if (total < k) return counts;
            ulong key = encode_window(bytes, 0, k);
            increment_count(counts, key);
            ulong mask = window_mask(k);
            long i = k;
            int fuel = 1024;
            while (i < total) {
                key = key << 2 & mask | nucleotide_code(bytes.read_slot(i));
                increment_count(counts, key);
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return counts;
        }
        static Str decode_key(ulong key, long k) {
            var b = new Array<byte>((int)k);
            for (long i = 0; i < k; i++) b.push(65);
            for (long i = k - 1; i >= 0; i--) { b.write_slot(i, code_byte(key & 3)); key >>= 2; }
            return new Str(b.data, 0, b.size);
        }
        static bool entry_before(CountEntry l, CountEntry r) => l.count > r.count || l.count >= r.count && l.key < r.key;
        static Array<CountEntry> sorted_entries(HashMap<ulong, int, U64Key> counts) {
            var entries = new Array<CountEntry>(0);
            counts.each((k, c) => entries.push(new CountEntry { key = k, count = c }));
            for (long i = 1; i < entries.len(); i++) {
                var current = entries.read_slot(i);
                long j = i;
                while (j > 0) {
                    var prev = entries.read_slot(j - 1);
                    if (entry_before(prev, current)) break;
                    entries.write_slot(j, prev);
                    j--;
                }
                entries.write_slot(j, current);
            }
            return entries;
        }
        static string pad(int v) => v < 10 ? $"00{v}" : v < 100 ? $"0{v}" : $"{v}";
        static void table(Array<byte> bytes, long k) {
            var entries = sorted_entries(count_windows(bytes, k));
            long total = bytes.len() - k + 1;
            for (long i = 0; i < entries.len(); i++) {
                var e = entries.read_slot(i);
                int scaled = checked((int)Math.Round(e.count * 100000.0 / total, MidpointRounding.AwayFromZero));
                Out.line($"{decode_key(e.key, k)} {scaled / 1000}.{pad(scaled % 1000)}");
            }
        }
        static int target_count(Array<byte> bytes, Str target) {
            var t = new Array<byte>(target.span.ToArray(), target.length);
            long total = bytes.len(), k = t.len();
            if (total < k) return 0;
            ulong target_key = encode_window(t, 0, k), key = encode_window(bytes, 0, k), mask = window_mask(k);
            int matches = key == target_key ? 1 : 0, fuel = 1024;
            long i = k;
            while (i < total) {
                key = key << 2 & mask | nucleotide_code(bytes.read_slot(i));
                if (key == target_key) matches = checked(matches + 1);
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return matches;
        }
        public static void main(string[] a) {
            var bytes = read_target_sequence(a[0]);
            table(bytes, 1); Out.line(""); table(bytes, 2); Out.line("");
            foreach (string t in new[] { "GGT", "GGTA", "GGTATT", "GGTATTTTAATT", "GGTATTTTAATTTATAGT" })
                Out.line($"{target_count(bytes, Str.of(t))} {t}");
        }
    }

    static class WordFrequency {
        static int lookup(Map<Str, int> counts, Str word) { var o = counts.get(word); return o.ok ? o.value : 0; }

        public static void main(string[] a) {
            var counts = new HashMap<Str, int, StrKey>(1024);
            long checksum = 0;
            int line_count = 0, fuel = 1024;
            var space = Str.of(" ");
            Iterator<Str> lines = new FileLines(a[0]);
            try {
                while (true) {
                    var line = lines.next();
                    if (!line.ok) break;
                    Iterator<Str> words = new ArrayIterator<Str>(line.value.split(space));
                    try {
                        while (true) {
                            var w = words.next();
                            if (!w.ok) break;
                            var word = w.value;
                            if (word.len_bytes() > 0) {
                                int next = checked(lookup(counts, word) + 1);
                                counts.set(word, next);
                                checksum = checked(checksum + next * (word.len_bytes() + 17));
                            }
                            if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                        }
                    } finally { words.close(); }
                    line_count = checked(line_count + 1);
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
            } finally { lines.close(); }
            Out.line($"{line_count}:{checksum}");
        }
    }
}
